package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Ip string `gorm:"not null;unique" json:"ip"`
}

func (user *User) Add(db *gorm.DB) error {
	if err := db.Create(user).Error; err != nil {
		return err
	}
	return nil
}

func (user *User) Update(db *gorm.DB) error {
	user.UpdatedAt = time.Now()
	return db.Model(&user).Updates(&user).Error
}

func GetUserByIP(db *gorm.DB, ip string) (*User, error) {
	var user User
	if err := db.Where("ip = ?", ip).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}