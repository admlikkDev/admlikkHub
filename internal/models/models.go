package models

import "time"

type User struct {
	ID         uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Username   string    `gorm:"type:varchar(30);unique;not null" json:"username"`
	Email      string    `gorm:"type:varchar(255);unique;not null" json:"email"`
	Password   string    `gorm:"type:varchar(255);not null" json:"-"`
	FullName   string    `gorm:"type:varchar(100)" json:"full_name"`
	Bio        string    `gorm:"type:text" json:"bio"`
	AvatarURL  string    `gorm:"type:varchar(255)" json:"avatar_url"`
	IsPrivate  bool      `gorm:"default:false" json:"is_private"`
	IsVerified bool      `gorm:"default:false" json:"is_verified"`
	Role       string    `gorm:"type:varchar(20);default:'user';not null" json:"role"`
	Token      *string   `gorm:"type:varchar(255)" json:"-"`
	CreatedAt  time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type OtpCode struct {
	ID        uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID    uint       `gorm:"not null;index" json:"user_id"`
	Code      string     `gorm:"type:varchar(10);not null" json:"code"`
	Type      string     `gorm:"type:varchar(30);not null" json:"type"`
	UsedAt    *time.Time `json:"used_at"`                              
	ExpiresAt time.Time  `gorm:"not null" json:"expires_at"`
	CreatedAt time.Time  `gorm:"autoCreateTime" json:"created_at"`

	User User `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
}