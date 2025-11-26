package app

import (
	"github.com/cedaesca/aegis-golang/internals/user"
	"gorm.io/gorm"
)

type Repositories struct {
	UserRepository *user.UserRepository
}

func NewRepositories(db *gorm.DB) *Repositories {
	userRepository := user.NewUserRepository(db)

	return &Repositories{
		UserRepository: userRepository,
	}
}
