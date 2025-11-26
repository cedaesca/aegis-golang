package app

import (
	"github.com/cedaesca/aegis-golang/internals/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func OpenDbConnection() (*gorm.DB, error) {
	dsn := "host=localhost user=postgres password=postgres dbname=postgres port=5432 sslmode=disable TimeZone=America/Caracas"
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
