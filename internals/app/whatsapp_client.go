package app

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/cedaesca/aegis-golang/internals/commands"
	"github.com/cedaesca/aegis-golang/internals/models"
	_ "github.com/mattn/go-sqlite3"
	"github.com/mdp/qrterminal/v3"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	"gorm.io/gorm"
)

type WhatsAppBot struct {
	DB       *gorm.DB
	Logger   *log.Logger
	Client   *whatsmeow.Client
	GroupJid types.JID
}

func NewWhatsappBot(db *gorm.DB, l *log.Logger, groupJid string, ch *commands.CommandHandler) (*WhatsAppBot, error) {
	logLvl := os.Getenv("LOG_LEVEL")

	dbLog := waLog.Stdout("Database", logLvl, true)
	ctx := context.Background()

	deviceName := "Windows"
	store.DeviceProps.Os = &deviceName

	container, err := sqlstore.New(ctx, "sqlite3", "file:connStore.db?_foreign_keys=on", dbLog)

	if err != nil {
		return nil, err
	}

	deviceStore, err := container.GetFirstDevice(ctx)

	if err != nil {
		return nil, err
	}

	clientLog := waLog.Stdout("Client", logLvl, true)
	client := whatsmeow.NewClient(deviceStore, clientLog)

	parsedGroupJid, err := types.ParseJID(groupJid)

	if err != nil {
		return nil, err
	}

	bot := &WhatsAppBot{
		DB:       db,
		Logger:   l,
		Client:   client,
		GroupJid: parsedGroupJid,
	}

	client.AddEventHandler(bot.registerEventHandlers(ch))

	if client.Store.ID == nil {
		qrChan, _ := client.GetQRChannel(context.Background())

		err = client.Connect()

		if err != nil {
			return nil, err
		}

		for evt := range qrChan {
			if evt.Event == "code" {
				config := qrterminal.Config{
					HalfBlocks: true,
					Level:      qrterminal.M,
					Writer:     os.Stdout,
				}

				qrterminal.GenerateWithConfig(evt.Code, config)
			} else {
				fmt.Println("Login event:", evt.Event)
			}
		}
	} else {
		err = client.Connect()

		if err != nil {
			return nil, err
		}
	}

	return bot, nil
}

func (wb *WhatsAppBot) SyncParticipants() error {
	ctx := context.Background()

	grInfo, err := wb.Client.GetGroupInfo(ctx, wb.GroupJid)

	if err != nil {
		return err
	}

	currentJIDs := make(map[string]struct{})

	for _, participant := range grInfo.Participants {
		currentJIDs[participant.JID.String()] = struct{}{}

		var user models.User
		result := wb.DB.Where("jid = ?", participant.JID.String()).First(&user)

		if result.Error != nil && result.Error != gorm.ErrRecordNotFound {
			return err
		}

		if result.Error == gorm.ErrRecordNotFound {
			newUser := models.User{
				JID:         participant.JID.String(),
				LID:         participant.LID.String(),
				PhoneNumber: participant.PhoneNumber.String(),
				IsAdmin:     participant.IsAdmin,
			}

			if err := wb.DB.Create(&newUser).Error; err != nil {
				wb.Logger.Printf("Error creando usuario: %v", err)

				return nil
			}
		}
	}

	var storedParticipants []models.User
	result := wb.DB.Find(&storedParticipants)

	if result.Error != nil && result.Error != gorm.ErrRecordNotFound {
		return err
	}

	// Here we mark participants left at field
	// If they're no longer in the group
	for _, user := range storedParticipants {
		if _, exists := currentJIDs[user.JID]; !exists {
			now := time.Now()

			if err := wb.DB.Model(&user).Update("left_at", &now).Error; err != nil {
				wb.Logger.Printf("Error actualizando usuario: %v", err)
			}
		}
	}

	return nil
}

func (wb *WhatsAppBot) registerEventHandlers(ch *commands.CommandHandler) func(evt interface{}) {
	return func(evt interface{}) {
		switch v := evt.(type) {
		case *events.Message:
			if v.Info.IsFromMe {
				return
			}

			go ch.Handle(wb.Client, v)

		case *events.GroupInfo:
			if len(v.Join) > 0 || len(v.Leave) > 0 {
				if err := wb.SyncParticipants(); err != nil {
					wb.Logger.Printf("failed to sync participants: %v", err)
				}
			}
		}
	}
}
