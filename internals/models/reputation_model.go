package models

import (
	"gorm.io/gorm"
)

type Reputation struct {
	gorm.Model
	IsPositive bool
	ReceiverId *uint `gorm:"uniqueIndex:idx_receiver_giver"`
	Receiver   *User `gorm:"foreignKey:ReceiverId;constraint:OnDelete:SET NULL"`
	GiverId    *uint `gorm:"uniqueIndex:idx_receiver_giver"`
	Giver      *User `gorm:"foreignKey:GiverId;constraint:OnDelete:SET NULL"`
}
