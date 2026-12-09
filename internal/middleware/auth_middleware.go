package middleware

import (
	"backend/internal/models"
	"backend/internal/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func AuthMiddleware(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{
				"status":  "error",
				"message": "Authorization header is required",
			})
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		// 1. Cek validitas JWT & masa berlaku 20 menit
		claims, err := utils.ValidateJWT(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"status":  "error",
				"message": "Invalid or expired token",
			})
			c.Abort()
			return
		}

		// 2. Cek apakah token masih aktif di database (belum di-logout atau ditimpa login baru)
		var user models.User
		if err := db.First(&user, claims.UserID).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"status":  "error",
				"message": "User not found",
			})
			c.Abort()
			return
		}

		if user.Token == nil || *user.Token != tokenString {
			c.JSON(http.StatusUnauthorized, gin.H{
				"status":  "error",
				"message": "Token has been revoked or logged out",
			})
			c.Abort()
			return
		}

		// Simpan data user ke context Gin agar bisa dipakai di handler berikutnya
		c.Set("user_id", user.ID)
		c.Set("username", user.Username)
		c.Next()
	}
}