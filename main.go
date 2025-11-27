package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/cedaesca/aegis-golang/internals/app"
	_ "github.com/mattn/go-sqlite3"
)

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

	app.Logger.Printf("Application started")
	defer app.Logger.Printf("Application closed")

	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	<-c

	app.WhatsAppBot.Client.Disconnect()
}
