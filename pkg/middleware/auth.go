package middleware

import (
    "context"
    "fmt"
    "strconv"
    "strings"

	"github.com/DhavalSuthar-24/sporttt/shared/pkg/response"
	"github.com/DhavalSuthar-24/sporttt/shared/pkg/token"
	"github.com/redis/go-redis/v9"
	"github.com/gin-gonic/gin"

)

// UserProvider abstracts user data access
type UserProvider interface {
	GetUserWithRoles(ctx context.Context, userID uint) (*AuthContext, error)
}

// AuthConfig holds authentication configuration
type AuthConfig struct {
	JWTSecret   string
	RedisClient *redis.Client
	UserProvider UserProvider
}

// AuthMiddleware handles authentication and authorization
type AuthMiddleware struct {
	config AuthConfig
}

// NewAuthMiddleware creates a new auth middleware
func NewAuthMiddleware(cfg AuthConfig) *AuthMiddleware {
	return &AuthMiddleware{config: cfg}
}

// RequireAuth validates JWT and loads user context
func (am *AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr, err := extractToken(c)
		if err != nil {
			response.Unauthorized(c)
			c.Abort()
			return
		}

		// Validate token
		jwtToken, err := token.ValidateToken(tokenStr, am.config.JWTSecret)
		if err != nil {
			response.Unauthorized(c)
			c.Abort()
			return
		}

		claims, err := token.ExtractClaims(jwtToken)
		if err != nil {
			response.Unauthorized(c)
			c.Abort()
			return
		}

		// Check blacklist
		if am.isTokenBlacklisted(claims.UserID, tokenStr) {
			response.Unauthorized(c)
			c.Abort()
			return
		}

		// Load user with roles/permissions
		authCtx, err := am.config.UserProvider.GetUserWithRoles(c, claims.UserID)
		if err != nil {
			response.Unauthorized(c)
			c.Abort()
			return
		}

        if !authCtx.IsActive() {
            response.Unauthorized(c)
			c.Abort()
			return
		}

		c.Set("auth", authCtx)
		c.Next()
	}
}

// OptionalAuth validates token if present but doesn't require it
func (am *AuthMiddleware) OptionalAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr, err := extractToken(c)
		if err != nil {
			c.Next()
			return
		}

		jwtToken, err := token.ValidateToken(tokenStr, am.config.JWTSecret)
		if err != nil {
			c.Next()
			return
		}

		claims, err := token.ExtractClaims(jwtToken)
		if err != nil {
			c.Next()
			return
		}

		if am.isTokenBlacklisted(claims.UserID, tokenStr) {
			c.Next()
			return
		}

		authCtx, err := am.config.UserProvider.GetUserWithRoles(c, claims.UserID)
		if err != nil || !authCtx.IsActive() {
			c.Next()
			return
		}

		c.Set("auth", authCtx)
		c.Next()
	}
}

// RequireRole ensures user has ALL specified roles
func (am *AuthMiddleware) RequireRole(roles ...string) gin.HandlerFunc {
	roleSet := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		roleSet[strings.ToLower(r)] = struct{}{}
	}

	return func(c *gin.Context) {
		auth, exists := GetAuthContext(c)
		if !exists {
			response.Unauthorized(c)
			c.Abort()
			return
		}

		if auth.HasSuperAdmin() {
			c.Next()
			return
		}

		for _, role := range auth.Roles {
			if _, found := roleSet[strings.ToLower(role)]; found {
				c.Next()
				return
			}
		}

		response.Forbidden(c)
		c.Abort()
	}
}

// RequireAnyRole ensures user has ANY of the specified roles
func (am *AuthMiddleware) RequireAnyRole(roles ...string) gin.HandlerFunc {
	return am.RequireRole(roles...)
}

// RequirePermission ensures user has ALL specified permissions
func (am *AuthMiddleware) RequirePermission(permissions ...string) gin.HandlerFunc {
	permSet := make(map[string]struct{}, len(permissions))
	for _, p := range permissions {
		permSet[strings.ToLower(p)] = struct{}{}
	}

	return func(c *gin.Context) {
		auth, exists := GetAuthContext(c)
		if !exists {
			response.Unauthorized(c)
			c.Abort()
			return
		}

		if auth.HasSuperAdmin() {
			c.Next()
			return
		}

		for _, perm := range auth.Permissions {
			if _, found := permSet[strings.ToLower(perm)]; found {
				c.Next()
				return
			}
		}

		response.Forbidden(c)
		c.Abort()
	}
}

// RequireResourceOwnership ensures user owns the resource
func (am *AuthMiddleware) RequireResourceOwnership(paramName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		auth, exists := GetAuthContext(c)
		if !exists {
			response.Unauthorized(c)
			c.Abort()
			return
		}

		if auth.HasSuperAdmin() {
			c.Next()
			return
		}

		param := c.Param(paramName)
		resourceID, err := strconv.ParseUint(param, 10, 64)
		if err != nil {
			response.BadRequest(c, "Invalid resource ID")
			c.Abort()
			return
		}

		if auth.UserID != uint(resourceID) {
			response.Forbidden(c)
			c.Abort()
			return
		}

		c.Next()
	}
}

// Helper methods

func extractToken(c *gin.Context) (string, error) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return "", fmt.Errorf("missing auth header")
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return "", fmt.Errorf("invalid auth format")
	}

	return parts[1], nil
}

func (am *AuthMiddleware) isTokenBlacklisted(userID uint, tokenStr string) bool {
	key := fmt.Sprintf("blacklist:%d:%s", userID, tokenStr)
	exists, _ := am.config.RedisClient.Exists(context.Background(), key).Result()
	return exists > 0
}

// AuthContext extensions

func (ac *AuthContext) IsActive() bool {
	// This should be handled by UserProvider
	// For now, assume active if roles exist
	return len(ac.Roles) > 0
}

func (ac *AuthContext) HasSuperAdmin() bool {
	const superAdminPerm = "super_admin:*" // Define in shared constants
	for _, perm := range ac.Permissions {
		if perm == superAdminPerm {
			return true
		}
	}
	return false
}