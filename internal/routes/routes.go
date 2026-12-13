package routes

import (
	"backend/internal/handler"
	"backend/internal/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func AppRoutes(r *gin.Engine, db *gorm.DB) {
	authHandler := handler.NewAuthHandler(db)

	api := r.Group("/api")
	{
		//search users
		api.GET("/users/search", handler.SearchUsers)
		
		//follow endpoint
		api.GET("/users/followers/:username", handler.GetAllFollowers)
		api.GET("/users/followings/:username", handler.GetAllFollowings)
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/verify-otp", authHandler.VerifyOTP)
			auth.POST("/resend-otp", authHandler.ResendOTP)
			auth.POST("/login", authHandler.Login)
			
			auth.POST("/logout", middleware.AuthMiddleware(db), authHandler.Logout)
		}
		
		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware(db))
		{
			users := protected.Group("/users")
			{
				users.GET("/me", handler.GetUserLoggedIn)
				users.PUT("/me", handler.UpdateProfile)
				users.GET("/:username", handler.GetDetailUser)
			}
		}
	}
}
