package app

import (
	"errors"
	"log"
	"os"

	"github.com/cedaesca/aegis-golang/internals/commands"
	"github.com/cedaesca/aegis-golang/internals/repositories"
	"github.com/joho/godotenv"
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
	err := godotenv.Load()

	if err != nil {
		return nil, err
	}

	groupJid := os.Getenv("GROUP_JID")

	if groupJid == "" {
		return nil, errors.New("no GROUP_JID provided. Check the .env file")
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
