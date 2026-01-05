package repositories

import (
	"context"
	"time"

	"github.com/cedaesca/aegis-golang/internals/models"
	"gorm.io/gorm"
)

type UserRepository struct {
	DB *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{DB: db}
}

func (r *UserRepository) FindByJID(ctx context.Context, jid string) (*models.User, error) {
	var user models.User
	result := r.DB.WithContext(ctx).Where("jid = ?", jid).First(&user)

	if result.Error == gorm.ErrRecordNotFound {
		return nil, nil
	}

	if result.Error != nil {
		return nil, result.Error
	}

	return &user, nil
}

func (r *UserRepository) FindByPhoneNumber(ctx context.Context, phoneNumber string) (*models.User, error) {
	var user models.User

	result := r.DB.WithContext(ctx).Where("phone_number = ?", phoneNumber).First(&user)

	if result.Error == gorm.ErrRecordNotFound {
		return nil, nil
	}

	if result.Error != nil {
		return nil, result.Error
	}

	return &user, nil
}

func (r *UserRepository) FindByLID(ctx context.Context, lid string) (*models.User, error) {
	var user models.User
	result := r.DB.WithContext(ctx).Where("lid = ?", lid).First(&user)

	if result.Error == gorm.ErrRecordNotFound {
		return nil, nil
	}

	if result.Error != nil {
		return nil, result.Error
	}

	return &user, nil
}

func (r *UserRepository) ApproveVerification(ctx context.Context, target *models.User, verifier *models.User) error {
	return r.DB.WithContext(ctx).Model(target).Updates(map[string]interface{}{
		"verified_at":    time.Now().UTC(),
		"verified_by_id": verifier.ID,
	}).Error
}

func (r *UserRepository) RemoveVerification(ctx context.Context, target *models.User) error {
	return r.DB.WithContext(ctx).Model(target).Updates(map[string]interface{}{
		"verified_at":    nil,
		"verified_by_id": nil,
	}).Error
}
