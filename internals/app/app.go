package app

import (
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/cedaesca/aegis-golang/internals/commands"
	"github.com/cedaesca/aegis-golang/internals/repositories"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type Application struct {
	Logger          *log.Logger
	DB              *gorm.DB
	Repositories    *repositories.Repositories
	CommandsHandler *commands.CommandHandler
	WhatsAppBot     *WhatsAppBot
	RedisClient     *redis.Client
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

	rc := InitRedisClient()

	repositories := repositories.NewRepositories(gormDB)

	// Commands
	allCommands := InitCommands(logger, repositories)
	commandHandler := commands.NewCommandHandler(logger, repositories.UserRepository, rc)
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
		RedisClient:     rc,
	}

	return app, nil
}

func InitCommands(l *log.Logger, repos *repositories.Repositories) []commands.Command {
	return []commands.Command{
		commands.NewCreditsCommand(l),
		commands.NewReputationCommand(l, repos.UserRepository, repos.ReputationRepository),
		commands.NewVerificationCommand(l, repos.UserRepository),
	}
}

func InitRedisClient() *redis.Client {
	rHost := os.Getenv("REDIS_HOST")
	rPort := os.Getenv("REDIS_PORT")

	rAddress := fmt.Sprintf("%s:%s", rHost, rPort)

	return redis.NewClient(&redis.Options{
		Addr:     rAddress,
		Password: "",
		DB:       0,
	})
}
