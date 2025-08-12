package models

import (
	"gorm.io/gorm"
)

type Avatar struct {
	gorm.Model
	Nickname    string `gorm:"not null;unique" json:"nickname"`
	AvatarURL   string `gorm:"not null;" json:"avatarUrl"`
}

