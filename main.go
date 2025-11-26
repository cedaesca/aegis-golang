package main

import (
	"github.com/cedaesca/aegis-golang/internals/app"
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
}
