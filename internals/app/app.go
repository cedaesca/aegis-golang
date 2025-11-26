package app

import (
	"log"
	"os"

	"github.com/cedaesca/aegis-golang/internals/database"
	"gorm.io/gorm"
)

type Application struct {
	Logger *log.Logger
	DB     *gorm.DB
}

func NewApplication() (*Application, error) {
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)
	pgDB, err := database.Open()

	if err != nil {
		return nil, err
	}

	app := &Application{
		Logger: logger,
		DB:     pgDB,
	}

	return app, nil
}
