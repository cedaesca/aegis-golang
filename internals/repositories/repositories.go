package repositories

import (
	"gorm.io/gorm"
)

type Repositories struct {
	UserRepository       *UserRepository
	ReputationRepository *ReputationRepository
}

func NewRepositories(db *gorm.DB) *Repositories {
	userRepository := NewUserRepository(db)
	reputationRepository := NewReputationRepository(db)

	return &Repositories{
		UserRepository:       userRepository,
		ReputationRepository: reputationRepository,
	}
}
