package ratelimit

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"vehicle_auction_system/pkg/logger"
)

// Config defines rate limit parameters.
type Config struct {
	Limit  int           // max requests allowed
	Window time.Duration // time window
}

// Limiter provides Redis-based rate limiting.
type Limiter struct {
	client *redis.Client
}

// New creates a new rate limiter. Returns nil if client is nil.
func New(client *redis.Client) *Limiter {
	if client == nil {
		return nil
	}
	return &Limiter{client: client}
}

// Allow checks if the request is within rate limits.
// Returns (allowed, remaining, error).
func (l *Limiter) Allow(ctx context.Context, key string, cfg Config) (bool, int, error) {
	if l == nil || l.client == nil {
		return true, cfg.Limit, nil // fail-open if Redis unavailable
	}

	redisKey := fmt.Sprintf("rate:%s", key)

	count, err := l.client.Incr(ctx, redisKey).Result()
	if err != nil {
		logger.Log.Errorf("Rate limiter INCR error: %v", err)
		return true, cfg.Limit, nil // fail-open
	}

	// Set expiry on first request in window
	if count == 1 {
		l.client.Expire(ctx, redisKey, cfg.Window)
	}

	remaining := cfg.Limit - int(count)
	if remaining < 0 {
		remaining = 0
	}

	return int(count) <= cfg.Limit, remaining, nil
}

// Middleware creates a Gin middleware for rate limiting.
// keyFn extracts the rate limit key from the request (e.g., IP or user ID).
func Middleware(limiter *Limiter, cfg Config, keyFn func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if limiter == nil {
			c.Next()
			return
		}

		key := keyFn(c)
		allowed, remaining, _ := limiter.Allow(c.Request.Context(), key, cfg)

		c.Header("X-RateLimit-Limit", strconv.Itoa(cfg.Limit))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))

		if !allowed {
			retryAfter := int(cfg.Window.Seconds())
			c.Header("Retry-After", strconv.Itoa(retryAfter))
			c.JSON(http.StatusTooManyRequests, gin.H{
				"success": false,
				"error": gin.H{
					"code":    429,
					"message": "Too many requests",
					"detail":  fmt.Sprintf("Rate limit exceeded. Try again in %d seconds.", retryAfter),
				},
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// IPKeyFn returns the client IP as rate limit key.
func IPKeyFn(prefix string) func(*gin.Context) string {
	return func(c *gin.Context) string {
		return fmt.Sprintf("%s:%s", prefix, c.ClientIP())
	}
}

// UserKeyFn returns the authenticated user ID as rate limit key.
func UserKeyFn(prefix string) func(*gin.Context) string {
	return func(c *gin.Context) string {
		userID, _ := c.Get("user_id")
		if userID == nil {
			return fmt.Sprintf("%s:%s", prefix, c.ClientIP())
		}
		return fmt.Sprintf("%s:%s", prefix, userID.(string))
	}
}
