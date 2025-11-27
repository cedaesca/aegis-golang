package app

import (
	"fmt"
	"os"

	"github.com/cedaesca/aegis-golang/internals/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func OpenDbConnection() (*gorm.DB, error) {
	dbHost := os.Getenv("DB_HOST")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	dbPort := os.Getenv("DB_PORT")
	dbSsl := os.Getenv("DB_SSL_MODE")
	dbTz := os.Getenv("DB_TIMEZONE")

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s", dbHost, dbUser, dbPassword, dbName, dbPort, dbSsl, dbTz)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		return nil, err
	}

	return db, nil
}

func RunDbMigrations(db *gorm.DB) error {
	err := db.AutoMigrate(&models.User{}, &models.Reputation{})

	if err != nil {
		return err
	}

	return nil
}
