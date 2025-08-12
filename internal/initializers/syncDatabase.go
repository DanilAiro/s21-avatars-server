package initializers

import (
	"github.com/DanilAiro/s21-avatars-server/internal/models"
)

func SyncDatabase() {
	DB.AutoMigrate(&models.User{})
	DB.AutoMigrate(&models.Avatar{})
}