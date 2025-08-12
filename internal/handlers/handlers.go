package handlers

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/DanilAiro/s21-avatars-server/internal/initializers"
	"github.com/DanilAiro/s21-avatars-server/internal/models"
	"github.com/gin-gonic/gin"
)

func GetAvatars(c *gin.Context) {
	if c.Request.Host != os.Getenv("HOST") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid host"})
		return
	}

	ip := c.ClientIP()
	if ip == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "IP address not found"})
		return
	}

	user, err := models.GetUserByIP(initializers.DB, ip)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	if user == nil {
		user, err = models.AddUser(initializers.DB, ip)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add user"})
			return
		}
	}

	if time.Now().Sub(user.UpdatedAt) > 15 * time.Second {
		user.ResetCount()
		if err := initializers.DB.Save(user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to reset user count"})
			return
		}
	}

	fmt.Println("GetAvatars called")

	c.JSON(http.StatusOK, gin.H{"message": "all right"})
}

func CreateAvatar(c *gin.Context) {
	if c.Request.Host != os.Getenv("HOST") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid host"})
		return
	}



	fmt.Println("CreateAvatar called")

	c.JSON(http.StatusOK, gin.H{"message": "Avatar created"})
}