package models

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Ip      string `gorm:"not null;unique" json:"ip"`
    Count   int    `gorm:"not null;default:0" json:"count"`
}

func AddUser(db *gorm.DB, ip string) (*User, error) {
	user := &User{Ip: ip}
	if err := db.Create(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

func GetUserByIP(db *gorm.DB, ip string) (*User, error) {
	var user User
	if err := db.Where("ip = ?", ip).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil // User not found
		}
		return nil, err // Other error
	}
	return &user, nil
}

func (u *User) IncrementCount() {
	u.Count++
}

func (u *User) ResetCount() {
	u.Count = 0
}