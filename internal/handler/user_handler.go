package handler

import (
	"backend/config"
	"backend/internal/models"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func GetUserLoggedIn(c *gin.Context) {
	userId, _ := c.Get("user_id")
	var user models.User

	if err := config.DB.First(&user, userId).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Gagal mendapatkan data user.",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   user,
	})
}

func GetDetailUser(c *gin.Context) {
	username := c.Param("username")
	currentUserID, _ := c.Get("user_id")
	var user models.User

	if err := config.DB.Where("username = ?", username).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "User tidak ditemukan.",
		})
		return
	}

	var postsCount, followersCount, followingCount int64
	config.DB.Model(&models.Post{}).Where("user_id = ?", user.ID).Count(&postsCount)
	config.DB.Model(&models.Follow{}).Where("following_id = ? AND status = ?", user.ID, "accepted").Count(&followingCount)
	config.DB.Model(&models.Follow{}).Where("following_id = ? AND status = ?", user.ID, "accepted").Count(&followersCount)

	var follow models.Follow
	followStatus := "none" // none | pending | accepted
	if err := config.DB.Where("follower_id = ? AND following_id = ?", currentUserID, user.ID).First(&follow).Error; err == nil {
		followStatus = follow.Status
	}

	isOwn := currentUserID.(uint) == user.ID

	data := struct {
		models.User
		PostsCount     int64  `json:"posts_count"`
		FollowersCount int64  `json:"followers_count"`
		FollowingCount int64  `json:"following_count"`
		FollowStatus   string `json:"follow_status"`
		IsOwn          bool   `json:"is_own"`
	}{
		User:           user,
		PostsCount:     postsCount,
		FollowersCount: followersCount,
		FollowingCount: followingCount,
		FollowStatus:   followStatus,
		IsOwn:          isOwn,
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   data,
	})
}

func UpdateProfile(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "User tidak ditemukan.",
		})
		return
	}

	// 1. Ambil input form-data (opsional, hanya update jika dikirim)
	if username := strings.TrimSpace(c.PostForm("username")); username != "" && username != user.Username {
		var existing models.User
		if err := config.DB.Where("username = ? AND id != ?", username, user.ID).First(&existing).Error; err == nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  "error",
				"message": "Username sudah digunakan.",
			})
			return
		}
		user.Username = username
	}

	if fullName, exists := c.GetPostForm("full_name"); exists {
		user.FullName = fullName
	}

	if bio, exists := c.GetPostForm("bio"); exists {
		user.Bio = bio
	}

	if isPrivate, exists := c.GetPostForm("is_private"); exists {
		user.IsPrivate = (isPrivate == "true" || isPrivate == "1")
	}

	// 2. Cek jika ada file avatar baru yang diupload
	file, err := c.FormFile("avatar")
	if err == nil {
		ext := strings.ToLower(filepath.Ext(file.Filename))
		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".webp" {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  "error",
				"message": "Format avatar harus jpg, jpeg, png, atau webp.",
			})
			return
		}

		// Pastikan folder uploads/avatars tersedia
		uploadDir := "uploads/avatars"
		_ = os.MkdirAll(uploadDir, os.ModePerm)

		// Hapus avatar lama jika ada di folder lokal
		if user.AvatarURL != "" {
			oldPath := strings.TrimPrefix(user.AvatarURL, "/")
			_ = os.Remove(oldPath)
		}

		filename := fmt.Sprintf("avatar_%d_%d%s", user.ID, time.Now().Unix(), ext)
		savePath := filepath.Join(uploadDir, filename)

		if err := c.SaveUploadedFile(file, savePath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":  "error",
				"message": "Gagal menyimpan foto profil.",
			})
			return
		}

		user.AvatarURL = "/" + filepath.ToSlash(savePath)
	}

	if err := config.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal memperbarui profil.",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Profil berhasil diperbarui.",
		"data":    user,
	})
}

func SearchUsers(c *gin.Context) {
	query := strings.TrimSpace(c.Query("q"))
	if query == "" {
		c.JSON(http.StatusOK, gin.H{
			"status": "success",
			"data":   []models.User{},
		})
		return
	}

	var users []models.User
	keyword := "%" + query + "%"

	if err := config.DB.Where("username LIKE ? OR full_name LIKE ?", keyword, keyword).
		Limit(20).
		Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal mencari user.",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   users,
	})
}