package middleware

import (
	"net/http"
	"strings"

	"github.com/DhavalSuthar-24/sporttt/shared/pkg/response"
	"github.com/gin-gonic/gin"

)

// SecurityConfig holds security configuration
type SecurityConfig struct {
	MaxBodySize    int64
	AllowedMethods []string
	BlockedPaths   []string
	CORSAllowed    []string
}

// SecurityMiddleware provides security features
type SecurityMiddleware struct {
	config SecurityConfig
}

// NewSecurityMiddleware creates a new security middleware
func NewSecurityMiddleware(cfg SecurityConfig) *SecurityMiddleware {
	return &SecurityMiddleware{config: cfg}
}

// SecureHeaders adds security headers
func (sm *SecurityMiddleware) SecureHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		c.Header("Content-Security-Policy", "default-src 'self'")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		c.Header("Server", "") // Hide server info

		c.Next()
	}
}

// ValidateRequest validates request structure
func (sm *SecurityMiddleware) ValidateRequest() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Method validation
		if len(sm.config.AllowedMethods) > 0 {
			allowed := false
			for _, method := range sm.config.AllowedMethods {
				if c.Request.Method == method {
					allowed = true
					break
				}
			}
            if !allowed {
                response.Error(c, http.StatusMethodNotAllowed, "Method not allowed")
				c.Abort()
				return
			}
		}

		// Path validation
		for _, blocked := range sm.config.BlockedPaths {
            if strings.Contains(c.Request.URL.Path, blocked) {
                response.Forbidden(c)
				c.Abort()
				return
			}
		}

		// Body size validation
        if sm.config.MaxBodySize > 0 && c.Request.ContentLength > sm.config.MaxBodySize {
            response.Error(c, http.StatusRequestEntityTooLarge, "Request too large")
			c.Abort()
			return
		}

		c.Next()
	}
}

// CORSMiddleware handles CORS
func (sm *SecurityMiddleware) CORSMiddleware() gin.HandlerFunc {
	allowedOrigins := sm.config.CORSAllowed
	if len(allowedOrigins) == 0 {
		allowedOrigins = []string{"*"}
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" {
			for _, allowed := range allowedOrigins {
				if allowed == "*" || allowed == origin {
					c.Header("Access-Control-Allow-Origin", origin)
					break
				}
			}
		}

		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type,Authorization,X-API-Key")
		c.Header("Access-Control-Allow-Credentials", "true")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}