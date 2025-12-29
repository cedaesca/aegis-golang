package repositories

import (
	"context"

	"github.com/cedaesca/aegis-golang/internals/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ReputationRepository struct {
	DB *gorm.DB
}

func NewReputationRepository(db *gorm.DB) *ReputationRepository {
	return &ReputationRepository{DB: db}
}

func (r *ReputationRepository) GiveReputation(ctx context.Context, giver *models.User, receiver *models.User, positive bool) (*models.Reputation, error) {
	rep := &models.Reputation{
		GiverId:    &giver.ID,
		ReceiverId: &receiver.ID,
		IsPositive: positive,
	}

	result := r.DB.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "receiver_id"}, {Name: "giver_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"is_positive"}),
	}).Create(rep)

	if result.Error != nil {
		return nil, result.Error
	}

	return rep, nil
}
