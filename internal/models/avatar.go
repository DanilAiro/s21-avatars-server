package models

import (
	"gorm.io/gorm"
)

type Avatar struct {
	gorm.Model
	Nickname  string `gorm:"not null;unique" json:"nickname"`
	AvatarURL string `gorm:"not null;" json:"avatarUrl"`
}

func (avatar *Avatar) Add(db *gorm.DB) error {
	if err := db.Create(&avatar).Error; err != nil {
		return err
	}
	return nil
}

func (avatar *Avatar) Update(db *gorm.DB, image string) error {
	avatar.AvatarURL = image
	return db.Model(&avatar).Where("nickname = ?", avatar.Nickname).Updates(&avatar).Error
}

func (avatar *Avatar) Delete(db *gorm.DB) error {
	return db.Model(&avatar).Where("nickname = ?", avatar.Nickname).Delete(&Avatar{}).Error
}

func GetAllAvatars(db *gorm.DB) ([]Avatar, error) {
	var avatars []Avatar
	if err := db.Find(&avatars).Error; err != nil {
		return nil, err
	}
	return avatars, nil
}