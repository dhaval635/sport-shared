package middleware

import (
    "context"
    "fmt"
    "time"

    "github.com/DhavalSuthar-24/sporttt/shared/pkg/response"
    "github.com/gin-gonic/gin"
    "github.com/redis/go-redis/v9"
)

// RateLimitConfig defines rate limiting behavior
type RateLimitConfig struct {
	Requests     int
	Window       time.Duration
	KeyGenerator func(*gin.Context) string
}

// DefaultKeyGenerator uses client IP
func DefaultKeyGenerator(c *gin.Context) string {
	return c.ClientIP()
}

// UserKeyGenerator uses user ID (requires auth)
func UserKeyGenerator(c *gin.Context) string {
	if userID, ok := GetUserID(c); ok {
		return fmt.Sprintf("user:%d", userID)
	}
	return DefaultKeyGenerator(c)
}

// RateLimiter handles distributed rate limiting via Redis
type RateLimiter struct {
	redis *redis.Client
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(redisClient *redis.Client) *RateLimiter {
	return &RateLimiter{redis: redisClient}
}

// Limit returns a Gin middleware for rate limiting
func (rl *RateLimiter) Limit(cfg RateLimitConfig) gin.HandlerFunc {
	if cfg.KeyGenerator == nil {
		cfg.KeyGenerator = DefaultKeyGenerator
	}

	return func(c *gin.Context) {
		key := fmt.Sprintf("rate_limit:%s", cfg.KeyGenerator(c))
		ctx := context.Background()

		// Use Redis EVAL for atomic rate limiting
		script := `
local count = redis.call('GET', KEYS[1])
if count and tonumber(count) >= tonumber(ARGV[1]) then
    return {tonumber(count), -1}
else
    local new_count = redis.call('INCR', KEYS[1])
    if new_count == 1 then
        redis.call('EXPIRE', KEYS[1], ARGV[2])
    end
    return {new_count, ARGV[2] - redis.call('TTL', KEYS[1])}
end
`

		result, err := rl.redis.Eval(
			ctx,
			script,
			[]string{key},
			cfg.Requests,
			int(cfg.Window.Seconds()),
		).Result()

		if err != nil {
			// Fail open - allow request if Redis fails
			c.Next()
			return
		}

		count, ok := result.([]interface{})
		if !ok || len(count) < 2 {
			c.Next()
			return
		}

		current, _ := count[0].(int64)
        if current > int64(cfg.Requests) {
            response.TooManyRequests(c, "Rate limit exceeded")
			c.Abort()
			return
		}

		c.Next()
	}
}
