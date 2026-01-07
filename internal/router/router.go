package router

import (
	"SocialGo/internal/handler"

	"github.com/gin-gonic/gin"
)

func Setup(r *gin.Engine, h *handler.Handler) {
	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API v1
	v1 := r.Group("/api/v1")
	{
		// User routes
		users := v1.Group("/users")
		{
			users.POST("/register", h.Register)
			users.POST("/login", h.Login)
			users.GET("/profile", h.AuthMiddleware(), h.GetProfile)
		}

		// Post routes
		posts := v1.Group("/posts")
		posts.Use(h.AuthMiddleware())
		{
			posts.GET("", h.ListPosts)
			posts.POST("", h.CreatePost)
			posts.GET("/:id", h.GetPost)
			posts.PUT("/:id", h.UpdatePost)
			posts.DELETE("/:id", h.DeletePost)
		}
	}
}
