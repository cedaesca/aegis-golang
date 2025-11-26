package repositories

import (
	"github.com/cedaesca/aegis-golang/internals/models"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) FindByJID(jid string) (*models.User, error) {
	var user models.User
	result := r.db.Where("jid = ?", jid).First(&user)

	if result.Error != nil {
		return nil, result.Error
	}

	return &user, nil
}
