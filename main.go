package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/cedaesca/aegis-golang/internals/app"
	_ "github.com/mattn/go-sqlite3"
	"github.com/mdp/qrterminal/v3"
	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
)

func eventHandler(evt interface{}) {
	switch v := evt.(type) {
	case *events.Message:
		fmt.Println("Received a message!", v.Message.GetConversation())
		fmt.Printf("Sender User? %v\n", v.Info.Sender)
	}
}

func main() {
	app, err := app.NewApplication()

	if err != nil {
		panic(err)
	}

	dbInterface, err := app.DB.DB()

	if err != nil {
		panic(err)
	}

	defer dbInterface.Close()

	dbLog := waLog.Stdout("Database", "DEBUG", true)
	ctx := context.Background()

	deviceName := "Windows"
	store.DeviceProps.Os = &deviceName

	container, err := sqlstore.New(ctx, "sqlite3", "file:connStore.db?_foreign_keys=on", dbLog)

	if err != nil {
		panic(err)
	}

	deviceStore, err := container.GetFirstDevice(ctx)

	if err != nil {
		panic(err)
	}

	clientLog := waLog.Stdout("Client", "DEBUG", true)
	client := whatsmeow.NewClient(deviceStore, clientLog)
	client.AddEventHandler(eventHandler)

	if client.Store.ID == nil {
		qrChan, _ := client.GetQRChannel(context.Background())

		err = client.Connect()

		if err != nil {
			panic(err)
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
			panic(err)
		}
	}

	app.Logger.Printf("Application started")

	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c

	client.Disconnect()
}
