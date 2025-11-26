package app

import (
	"log"
	"os"

	"github.com/cedaesca/aegis-golang/internals/repositories"
	"gorm.io/gorm"
)

type Application struct {
	Logger       *log.Logger
	DB           *gorm.DB
	Repositories *repositories.Repositories
}

func NewApplication() (*Application, error) {
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)
	pgDB, err := OpenDbConnection()

	if err != nil {
		return nil, err
	}

	err = RunDbMigrations(pgDB)

	if err != nil {
		return nil, err
	}

	repositories := repositories.NewRepositories(pgDB)

	app := &Application{
		Logger:       logger,
		DB:           pgDB,
		Repositories: repositories,
	}

	return app, nil
}
