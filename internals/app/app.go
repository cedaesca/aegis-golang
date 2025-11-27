package app

import (
	"errors"
	"flag"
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
	WhatsAppBot     *WhatsAppBot
}

func NewApplication() (*Application, error) {
	// flags
	var groupJid string

	flag.StringVar(&groupJid, "groupJid", "", "group where bot will operate on")
	flag.Parse()

	if groupJid == "" {
		return nil, errors.New("no group JID provided. Provide a --groupJid flag value")
	}

	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)
	gormDB, err := OpenDbConnection()

	if err != nil {
		return nil, err
	}

	err = RunDbMigrations(gormDB)

	if err != nil {
		return nil, err
	}

	repositories := repositories.NewRepositories(gormDB)

	// Commands
	allCommands := InitCommands(logger)
	commandHandler := commands.NewCommandHandler()
	commandHandler.Register(allCommands)

	// WhatsApp
	wab, err := NewWhatsappBot(gormDB, logger, groupJid, commandHandler)

	if err != nil {
		return nil, err
	}

	err = wab.SyncParticipants()

	if err != nil {
		return nil, err
	}

	app := &Application{
		Logger:          logger,
		DB:              gormDB,
		Repositories:    repositories,
		CommandsHandler: commandHandler,
		WhatsAppBot:     wab,
	}

	return app, nil
}

func InitCommands(l *log.Logger) []commands.Command {
	return []commands.Command{
		commands.NewCreditsCommand(l),
	}
}
