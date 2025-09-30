package middleware

import (
	"errors"

	"github.com/gin-gonic/gin"

)

// AuthContext holds authenticated user information
type AuthContext struct {
	UserID      uint     `json:"user_id"`
	Username    string   `json:"username"`
	Email       string   `json:"email"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
}

// GetAuthContext safely extracts auth context from Gin context
func GetAuthContext(c *gin.Context) (*AuthContext, bool) {
	auth, exists := c.Get("auth")
	if !exists {
		return nil, false
	}
	ctx, ok := auth.(*AuthContext)
	return ctx, ok
}

// GetUserID safely extracts user ID
func GetUserID(c *gin.Context) (uint, bool) {
	if auth, ok := GetAuthContext(c); ok {
		return auth.UserID, true
	}
	return 0, false
}

// ContextError is returned when context extraction fails
var ContextError = errors.New("user context not found")