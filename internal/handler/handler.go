package handler

import (
	"SocialGo/internal/config"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type Handler struct {
	Config *config.Config
}

func New(cfg *config.Config) *Handler {
	return &Handler{
		Config: cfg,
	}
}

// AuthMiddleware validates JWT token
func (h *Handler) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte(h.Config.JWT.Secret), nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			c.Set("user_id", claims["user_id"])
		}

		c.Next()
	}
}

// User handlers
func (h *Handler) Register(c *gin.Context) {
	// TODO: Implement user registration
	c.JSON(200, gin.H{"message": "Register endpoint"})
}

func (h *Handler) Login(c *gin.Context) {
	// TODO: Implement user login
	c.JSON(200, gin.H{"message": "Login endpoint"})
}

func (h *Handler) GetProfile(c *gin.Context) {
	userID := c.GetString("user_id")
	c.JSON(200, gin.H{"user_id": userID, "message": "Get profile"})
}

// Post handlers
func (h *Handler) ListPosts(c *gin.Context) {
	// TODO: Implement list posts
	c.JSON(200, gin.H{"message": "List posts"})
}

func (h *Handler) CreatePost(c *gin.Context) {
	// TODO: Implement create post
	c.JSON(200, gin.H{"message": "Create post"})
}

func (h *Handler) GetPost(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"post_id": id, "message": "Get post"})
}

func (h *Handler) UpdatePost(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"post_id": id, "message": "Update post"})
}

func (h *Handler) DeletePost(c *gin.Context) {
	id := c.Param("id")
	c.JSON(200, gin.H{"post_id": id, "message": "Delete post"})
}
