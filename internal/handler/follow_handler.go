package handler

import (
	"backend/config"
	"backend/internal/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetAllFollowers(c *gin.Context) {
	username := c.Param("username")

	var user models.User
	if err := config.DB.Where("username = ?", username).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "User tidak ditemukan.",
		})
		return
	}

	var follows []models.Follow
	if err := config.DB.Preload("Follower").
		Where("following_id = ? AND status = ?", user.ID, "accepted").
		Find(&follows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal mengambil data followers.",
		})
		return
	}

	// Ambil data user-nya saja agar responsenya langsung berupa list user
	followers := make([]models.User, 0)
	for _, f := range follows {
		followers = append(followers, f.Follower)
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   followers,
	})
}

func GetAllFollowings(c *gin.Context) {
	username := c.Param("username")

	var user models.User
	if err := config.DB.Where("username = ?", username).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "User tidak ditemukan.",
		})
		return
	}

	var follows []models.Follow
	if err := config.DB.Preload("Following").
		Where("follower_id = ? AND status = ?", user.ID, "accepted").
		Find(&follows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal mengambil data followings.",
		})
		return
	}

	// Ambil data user-nya saja agar responsenya langsung berupa list user
	followings := make([]models.User, 0)
	for _, f := range follows {
		followings = append(followings, f.Following)
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   followings,
	})
}
