package models

import "time"

// 1. Users (Sudah ada)
type User struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Username   string    `gorm:"type:varchar(30);unique;not null" json:"username"`
	Email      string    `gorm:"type:varchar(255);unique;not null" json:"email"`
	Password   string    `gorm:"type:varchar(255);not null" json:"-"`
	FullName   string    `gorm:"type:varchar(100)" json:"full_name"`
	Bio        string    `gorm:"type:text" json:"bio"`
	AvatarURL  string    `gorm:"type:varchar(255)" json:"avatar_url"`
	IsPrivate  bool      `gorm:"default:false" json:"is_private"`
	IsVerified bool      `gorm:"default:false" json:"is_verified"`
	Role       string    `gorm:"type:varchar(20);default:'user';not null" json:"role"`
	Token      *string   `gorm:"type:text" json:"-"`
	CreatedAt  time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// 2. OTP Codes (Sudah ada)
type OtpCode struct {
	ID        uint       `gorm:"primaryKey" json:"id"`
	UserID    uint       `gorm:"not null;index" json:"user_id"`
	Code      string     `gorm:"type:varchar(10);not null" json:"code"`
	Type      string     `gorm:"type:varchar(30);not null" json:"type"`
	UsedAt    *time.Time `gorm:"default:null" json:"used_at"`
	ExpiresAt time.Time  `gorm:"not null" json:"expires_at"`
	CreatedAt time.Time  `gorm:"autoCreateTime" json:"created_at"`

	User User `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
}

// 3. Follows (Mendukung Akun Publik & Request Akun Privat)
type Follow struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	FollowerID  uint      `gorm:"not null;uniqueIndex:idx_follower_following" json:"follower_id"`
	FollowingID uint      `gorm:"not null;uniqueIndex:idx_follower_following" json:"following_id"`
	Status      string    `gorm:"type:varchar(20);default:'accepted';not null" json:"status"` // 'pending' atau 'accepted'
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`

	Follower  User `gorm:"foreignKey:FollowerID;constraint:OnDelete:CASCADE" json:"follower,omitempty"`
	Following User `gorm:"foreignKey:FollowingID;constraint:OnDelete:CASCADE" json:"following,omitempty"`
}

// 4. Posts (Postingan Utama)
type Post struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	Caption   string    `gorm:"type:text" json:"caption"`
	Location  string    `gorm:"type:varchar(100)" json:"location"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	User     User        `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
	Media    []PostMedia `gorm:"foreignKey:PostID;constraint:OnDelete:CASCADE" json:"media,omitempty"`
	Likes    []Like      `gorm:"foreignKey:PostID;constraint:OnDelete:CASCADE" json:"-"`
	Comments []Comment   `gorm:"foreignKey:PostID;constraint:OnDelete:CASCADE" json:"comments,omitempty"`
}

// 5. PostMedia (Mendukung 1 Foto maupun Carousel Banyak Foto)
type PostMedia struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	PostID    uint      `gorm:"not null;index" json:"post_id"`
	MediaURL  string    `gorm:"type:varchar(255);not null" json:"media_url"`
	MediaType string    `gorm:"type:varchar(20);default:'image'" json:"media_type"` // 'image' atau 'video'
	Order     int       `gorm:"default:0" json:"order"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// 6. Likes (1 User hanya bisa Like 1x per Post)
type Like struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;uniqueIndex:idx_user_post_like" json:"user_id"`
	PostID    uint      `gorm:"not null;uniqueIndex:idx_user_post_like" json:"post_id"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`

	User User `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
}

// 7. Comments (Mendukung Komentar Biasa & Reply Komentar)
type Comment struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	PostID    uint      `gorm:"not null;index" json:"post_id"`
	ParentID  *uint     `gorm:"index" json:"parent_id"` // Null jika komentar utama, terisi ID jika reply
	Content   string    `gorm:"type:text;not null" json:"content"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`

	User User `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
}

// 8. SavedPosts / Bookmarks (Simpan Postingan)
type SavedPost struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;uniqueIndex:idx_user_post_save" json:"user_id"`
	PostID    uint      `gorm:"not null;uniqueIndex:idx_user_post_save" json:"post_id"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`

	Post Post `gorm:"foreignKey:PostID;constraint:OnDelete:CASCADE" json:"post,omitempty"`
}

// 9. Notifications (Like, Comment, Follow, Follow Request)
type Notification struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`    // Penerima notifikasi
	ActorID   uint      `gorm:"not null" json:"actor_id"`          // Pelaku (yang like/comment/follow)
	Type      string    `gorm:"type:varchar(30);not null" json:"type"` // 'like', 'comment', 'follow', 'follow_request'
	PostID    *uint     `json:"post_id"`                           // Opsional (null jika notif follow)
	IsRead    bool      `gorm:"default:false" json:"is_read"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`

	Actor User  `gorm:"foreignKey:ActorID;constraint:OnDelete:CASCADE" json:"actor,omitempty"`
	Post  *Post `gorm:"foreignKey:PostID;constraint:OnDelete:CASCADE" json:"post,omitempty"`
}