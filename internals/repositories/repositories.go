package repositories

import (
	"gorm.io/gorm"
)

type Repositories struct {
	UserRepository *UserRepository
}

func NewRepositories(db *gorm.DB) *Repositories {
	userRepository := NewUserRepository(db)

	return &Repositories{
		UserRepository: userRepository,
	}
}
