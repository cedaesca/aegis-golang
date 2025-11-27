package repositories

import (
	"github.com/cedaesca/aegis-golang/internals/models"
	"gorm.io/gorm"
)

type UserRepository struct {
	DB *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{DB: db}
}

func (r *UserRepository) FindByJID(jid string) (*models.User, error) {
	var user models.User
	result := r.DB.Where("jid = ?", jid).First(&user)

	if result.Error == gorm.ErrRecordNotFound {
		return nil, nil
	}

	if result.Error != nil {
		return nil, result.Error
	}

	return &user, nil
}

func (r *UserRepository) FindByPhoneNumber(phoneNumber string) (*models.User, error) {
	var user models.User

	result := r.DB.Where("phone_number = ?", phoneNumber).First(&user)

	if result.Error == gorm.ErrRecordNotFound {
		return nil, nil
	}

	if result.Error != nil {
		return nil, result.Error
	}

	return &user, nil
}

func (r *UserRepository) FindByLID(lid string) (*models.User, error) {
	var user models.User
	result := r.DB.Where("lid = ?", lid).First(&user)

	if result.Error == gorm.ErrRecordNotFound {
		return nil, nil
	}

	if result.Error != nil {
		return nil, result.Error
	}

	return &user, nil
}
