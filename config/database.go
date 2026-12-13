package config

import (
	"backend/internal/models"
	"fmt"
	// "backend/internal/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() *gorm.DB {
	dsn := "root:@tcp(127.0.0.1:3306)/admlikkHub?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(fmt.Sprintf("Gagal koneksi ke MySQL: %v", err))
	}

	fmt.Println("Berhasil terhubung ke database MySQL!")
	DB = db

	DB.AutoMigrate(
		&models.User{},
		&models.OtpCode{},
		&models.Follow{},
		&models.Post{},
		&models.PostMedia{},
		&models.Like{},
		&models.Comment{},
		&models.SavedPost{},
		&models.Notification{},
	)

	return DB
}
