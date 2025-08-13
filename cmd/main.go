package main

import (
	"os"

	"github.com/DanilAiro/s21-avatars-server/internal/handlers"
	"github.com/DanilAiro/s21-avatars-server/internal/initializers"

	"github.com/gin-gonic/gin"
)

func init() {
	initializers.LoadEnvVariables()
	initializers.ConnectToDb(os.Getenv("DB"))
	initializers.SyncDatabase()
}

func main() {
	router := gin.Default()

	router.GET("/api/get-avatars", handlers.GetAvatars)
	router.POST("/api/create-avatar", handlers.CreateAvatar)
	router.PATCH("/api/update-avatar", handlers.UpdateAvatar)

	router.Run(":" + os.Getenv("PORT"))
}