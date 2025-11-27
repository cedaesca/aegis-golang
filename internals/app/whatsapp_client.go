package app

import (
	"context"
	"fmt"
	"os"

	"github.com/cedaesca/aegis-golang/internals/commands"
	_ "github.com/mattn/go-sqlite3"
	"github.com/mdp/qrterminal/v3"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
)

type WhatsAppBot struct {
	Client *whatsmeow.Client
}

func NewWhatsappClient(ch *commands.CommandHandler) (*WhatsAppBot, error) {
	dbLog := waLog.Stdout("Database", "DEBUG", true)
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

	clientLog := waLog.Stdout("Client", "DEBUG", true)
	client := whatsmeow.NewClient(deviceStore, clientLog)

	client.AddEventHandler(func(evt interface{}) {
		switch v := evt.(type) {

		case *events.Message:
			if v.Info.IsFromMe {
				return
			}

			go ch.Handle(client, v)
		}
	})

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

	return &WhatsAppBot{
		Client: client,
	}, nil
}
