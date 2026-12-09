package handler

import (
	"backend/internal/models"
	"backend/internal/utils"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// AuthHandler adalah struct penampung koneksi DB untuk semua endpoint autentikasi
type AuthHandler struct {
	DB *gorm.DB
}

// Constructor opsional agar rapi saat dipanggil di routes
func NewAuthHandler(db *gorm.DB) *AuthHandler {
	return &AuthHandler{DB: db}
}

type RegisterInput struct {
	Username  string `json:"username" binding:"required,min=3,max=30"`
	Email     string `json:"email" binding:"required,email"`
	Password  string `json:"password" binding:"required,min=6"`
	FullName  string `json:"full_name" binding:"required"`
	Bio       string `json:"bio"`
	AvatarUrl string `json:"avatar_url"`
	IsPrivate bool   `json:"is_private"`
}

type VerifyOTPInput struct {
	Email string `json:"email" binding:"required,email"`
	Code  string `json:"code" binding:"required,min=6,max=6"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var input RegisterInput

	if err := c.ShouldBindJSON(&input); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  "error",
				"message": "Validation failed",
				"errors":  utils.GetValidationError(ve),
			})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Invalid JSON format",
		})
		return
	}

	// Cek username atau email duplikat
	var existingUser models.User
	if err := h.DB.Where("username = ? OR email = ?", input.Username, input.Email).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{
			"status":  "error",
			"message": "Username or email already exists",
		})
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to process password",
		})
		return
	}

	// Simpan User + Generate OTP dalam satu transaksi database
	var user models.User
	var otpCode string

	err = h.DB.Transaction(func(tx *gorm.DB) error {
		user = models.User{
			Username:   input.Username,
			Email:      input.Email,
			Password:   string(hashedPassword),
			FullName:   input.FullName,
			Bio:        input.Bio,
			AvatarURL:  input.AvatarUrl,
			IsPrivate:  input.IsPrivate,
			IsVerified: false,
			Role:       "admin",
		}

		if err := tx.Create(&user).Error; err != nil {
			return err
		}

		code, err := generateOTP(6)
		if err != nil {
			return err
		}
		otpCode = code

		otp := models.OtpCode{
			UserID:    user.ID,
			Code:      otpCode,
			Type:      "email_verification",
			ExpiresAt: time.Now().Add(5 * time.Minute),
		}

		if err := tx.Create(&otp).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to register user",
		})
		return
	}

	// Langsung munculkan OTP di response JSON
	c.JSON(http.StatusCreated, gin.H{
		"status":   "success",
		"message":  "Registration successful. Please verify your OTP.",
		"otp_code": otpCode,
		"data":     user,
	})
}

func (h *AuthHandler) VerifyOTP(c *gin.Context) {
	var input VerifyOTPInput

	if err := c.ShouldBindJSON(&input); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  "error",
				"message": "Validation failed",
				"errors":  utils.GetValidationError(ve),
			})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Invalid JSON format",
		})
		return
	}

	var user models.User
	if err := h.DB.Where("email = ?", input.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "User not found",
		})
		return
	}

	var otp models.OtpCode
	err := h.DB.Where(
		"user_id = ? AND code = ? AND type = ? AND used_at IS NULL AND expires_at > ?",
		user.ID, input.Code, "email_verification", time.Now(),
	).First(&otp).Error

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Invalid or expired OTP code",
		})
		return
	}

	now := time.Now()
	err = h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&otp).Update("used_at", &now).Error; err != nil {
			return err
		}
		if err := tx.Model(&user).Update("is_verified", true).Error; err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to verify OTP",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Account verified successfully",
	})
}

func generateOTP(length int) (string, error) {
	otp := ""
	for i := 0; i < length; i++ {
		num, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		otp += fmt.Sprintf("%d", num.Int64())
	}
	return otp, nil
}

type ResendOTPInput struct {
	Email string `json:"email" binding:"required,email"`
}

func (h *AuthHandler) ResendOTP(c *gin.Context) {
	var input ResendOTPInput

	if err := c.ShouldBindJSON(&input); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  "error",
				"message": "Validation failed",
				"errors":  utils.GetValidationError(ve),
			})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Invalid JSON format",
		})
		return
	}

	// 1. Cek apakah user ada
	var user models.User
	if err := h.DB.Where("email = ?", input.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "User not found",
		})
		return
	}

	// 2. Jika akun sudah terverifikasi, tolak permintaan OTP baru
	if user.IsVerified {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Account is already verified",
		})
		return
	}

	// 3. Buat kode OTP 6 digit baru
	otpCode, err := generateOTP(6)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to generate OTP",
		})
		return
	}

	// 4. Hanguskan OTP lama yang belum dipakai & simpan OTP baru
	now := time.Now()
	err = h.DB.Transaction(func(tx *gorm.DB) error {
		tx.Model(&models.OtpCode{}).
			Where("user_id = ? AND type = ? AND used_at IS NULL", user.ID, "email_verification").
			Update("used_at", &now)

		newOtp := models.OtpCode{
			UserID:    user.ID,
			Code:      otpCode,
			Type:      "email_verification",
			ExpiresAt: time.Now().Add(5 * time.Minute),
		}
		return tx.Create(&newOtp).Error
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to save new OTP",
		})
		return
	}

	// Langsung tampilkan OTP baru di response
	c.JSON(http.StatusOK, gin.H{
		"status":   "success",
		"message":  "New OTP generated successfully",
		"otp_code": otpCode,
	})
}

type LoginInput struct {
	Username string `json:"username" binding:"required"` // Bisa diisi username atau email
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var input LoginInput

	if err := c.ShouldBindJSON(&input); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":  "error",
				"message": "Validation failed",
				"errors":  utils.GetValidationError(ve),
			})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Invalid JSON format",
		})
		return
	}

	// 1. Cari user berdasarkan username atau email
	var user models.User
	if err := h.DB.Where("username = ? OR email = ?", input.Username, input.Username).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"status":  "error",
			"message": "Invalid username/email or password",
		})
		return
	}

	// 2. Pastikan akun sudah verifikasi OTP
	if !user.IsVerified {
		c.JSON(http.StatusForbidden, gin.H{
			"status":  "error",
			"message": "Account is not verified. Please verify your OTP first.",
		})
		return
	}

	// 3. Cek password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"status":  "error",
			"message": "Invalid username/email or password",
		})
		return
	}

	// 4. Buat JWT baru (berlaku 20 menit) & simpan/timpa di database
	token, err := utils.GenerateJWT(user.ID, user.Username, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to generate token",
		})
		return
	}

	if err := h.DB.Model(&user).Update("token", token).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to save session token",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":     "success",
		"message":    "Login successful",
		"token":      token,
		"expires_in": "20m",
		"data":       user,
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	// Ambil user_id yang sudah diset oleh AuthMiddleware
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"status":  "error",
			"message": "Unauthorized",
		})
		return
	}

	// Hapus token di database (set menjadi NULL)
	if err := h.DB.Model(&models.User{}).Where("id = ?", userID).Update("token", nil).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Failed to logout",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Logged out successfully",
	})
}