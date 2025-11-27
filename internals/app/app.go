package app

import (
	"log"
	"os"

	"github.com/cedaesca/aegis-golang/internals/commands"
	"github.com/cedaesca/aegis-golang/internals/repositories"
	"gorm.io/gorm"
)

type Application struct {
	Logger          *log.Logger
	DB              *gorm.DB
	Repositories    *repositories.Repositories
	CommandsHandler *commands.CommandHandler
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

	// Commands
	allCommands := InitCommands(logger)
	commandsHandler := commands.NewCommandHandler()
	commandsHandler.Register(allCommands)

	app := &Application{
		Logger:          logger,
		DB:              pgDB,
		Repositories:    repositories,
		CommandsHandler: commandsHandler,
	}

	return app, nil
}

func InitCommands(l *log.Logger) []commands.Command {
	return []commands.Command{
		commands.NewCreditsCommand(l),
	}
}
