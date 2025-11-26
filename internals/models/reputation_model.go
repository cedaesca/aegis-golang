package models

import (
	"gorm.io/gorm"
)

type Reputation struct {
	gorm.Model
	IsPositive bool
	ReceiverId *uint
	Receiver   *User `gorm:"foreignKey:ReceiverId;constraint:OnDelete:SET NULL"`
	GiverId    *uint
	Giver      *User `gorm:"foreignKey:GiverId;constraint:OnDelete:SET NULL"`
}
