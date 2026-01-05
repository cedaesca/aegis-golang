package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	JID                string `gorm:"column:jid;unique"`
	LID                string `gorm:"column:lid;unique"`
	PhoneNumber        string `gorm:"unique"`
	IsAdmin            bool
	BlockedAt          *time.Time
	LeftAt             *time.Time
	InvitedByID        *uint
	InvitedBy          *User `gorm:"foreignKey:InvitedByID"`
	BlockedByID        *uint
	BlockedBy          *User `gorm:"foreignKey:BlockedByID"`
	BannedById         *uint
	BannedBy           *User        `gorm:"foreignKey:BannedById"`
	GivenReputation    []Reputation `gorm:"foreignKey:GiverId"`
	ReceivedReputation []Reputation `gorm:"foreignKey:ReceiverId"`
	VerifiedAt         *time.Time
	VerifiedByID       *uint
	VerifiedBy         *User `gorm:"foreignKey:VerifiedByID"`
}
