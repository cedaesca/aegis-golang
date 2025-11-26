package user

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	JID         string
	PhoneNumber string `gorm:"unique"`
	IsAdmin     bool
	BlockedAt   time.Time
	LeftAt      time.Time
	InvitedByID *uint
	InvitedBy   *User `gorm:"foreignKey:InvitedByID"`
	BlockedByID *uint
	BlockedBy   *User `gorm:"foreignKey:BlockedByID"`
	BannedById  *uint
	BannedBy    *User `gorm:"foreignKey:BannedById"`
}
