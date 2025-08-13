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
	code, err := allUserChecks(c)
	if err != nil {
		c.JSON(code, gin.H{"error": err.Error()})
		return
	}

	avatars, err := models.GetAllAvatars(initializers.DB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve avatars - " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"avatars": avatars})
}

func CreateAvatar(c *gin.Context) {
	code, err := allUserChecks(c)
	if err != nil {
		c.JSON(code, gin.H{"error": err.Error()})
		return
	}

	avatar := models.Avatar{}
	if err = c.ShouldBindJSON(&avatar); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body - " + err.Error()})
		return
	}

	if avatar.Nickname == "" || avatar.AvatarURL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nickname and AvatarUrl is required"})
		return
	}
	
	err = avatar.Add(initializers.DB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create avatar - " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "avatar created successfully"})
}

func UpdateAvatar(c *gin.Context) {
	code, err := allUserChecks(c)
	if err != nil {
		c.JSON(code, gin.H{"error": err.Error()})
		return
	}

	var avatar models.Avatar
	if err = c.ShouldBindJSON(&avatar); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body - " + err.Error()})
		return
	}

	if avatar.Nickname == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nickname is required"})
		return
	}

	if avatar.AvatarURL == "" {
		err = avatar.Delete(initializers.DB)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete avatar - " + err.Error()})
			return
		}

		c.JSON(http.StatusNoContent, gin.H{"message": "avatar deleted successfully"})
		return
	}

	err = avatar.Update(initializers.DB, avatar.AvatarURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update avatar - " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "avatar updated successfully"})
}

func allUserChecks(c *gin.Context) (int, error) {
	if c.Request.Host != os.Getenv("HOST") {
		return http.StatusBadRequest, fmt.Errorf("invalid host")
	}
	
	ip := c.ClientIP()
	if ip == "" {
		return http.StatusBadRequest, fmt.Errorf("IP address not found")
	}
	
	user, err := models.GetUserByIP(initializers.DB, ip)
	if err != nil {
		return http.StatusInternalServerError, fmt.Errorf("database error - " + err.Error())
	}
	
	if user == nil {
		user = &models.User{Ip: ip}
		err = user.Add(initializers.DB)
		if err != nil {
			return http.StatusInternalServerError, fmt.Errorf("failed to add user - " + err.Error())
		}
	}
	
	if (time.Now().Unix() - user.UpdatedAt.Unix()) < 15 {
		return http.StatusTooManyRequests, fmt.Errorf("too many requests, please wait before trying again")
	}
	
	if err = user.Update(initializers.DB); err != nil {
		return http.StatusInternalServerError, fmt.Errorf("failed to update user - " + err.Error())
	}

	return 0, nil
}