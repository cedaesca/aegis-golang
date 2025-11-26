package app

import (
	"log"
	"os"

	"github.com/cedaesca/aegis-golang/internals/database"
	"gorm.io/gorm"
)

type Application struct {
	Logger       *log.Logger
	DB           *gorm.DB
	Repositories *Repositories
}

func NewApplication() (*Application, error) {
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)
	pgDB, err := database.Open()

	if err != nil {
		return nil, err
	}

	err = database.RunMigrations(pgDB)

	if err != nil {
		return nil, err
	}

	repositories := NewRepositories(pgDB)

	app := &Application{
		Logger:       logger,
		DB:           pgDB,
		Repositories: repositories,
	}

	return app, nil
}
