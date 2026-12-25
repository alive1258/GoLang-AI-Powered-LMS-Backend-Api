package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/yourorg/ai-lms/internal/pkg/response"
)

// Sliding window rate limiter using Redis sorted sets.
type RateLimiter struct {
	rdb    *redis.Client
	limit  int
	window time.Duration
	prefix string
}

func NewRateLimiter(rdb *redis.Client, limit int, window time.Duration, prefix string) *RateLimiter {
	return &RateLimiter{rdb: rdb, limit: limit, window: window, prefix: prefix}
}

func (rl *RateLimiter) Allow(ctx context.Context, key string) (bool, error) {
	fullKey := fmt.Sprintf("%s:%s", rl.prefix, key)
	now := time.Now().UnixNano()
	windowStart := now - rl.window.Nanoseconds()

	pipe := rl.rdb.TxPipeline()
	pipe.ZRemRangeByScore(ctx, fullKey, "0", fmt.Sprintf("%d", windowStart))
	countCmd := pipe.ZCard(ctx, fullKey)
	pipe.ZAdd(ctx, fullKey, redis.Z{Score: float64(now), Member: fmt.Sprintf("%d", now)})
	pipe.Expire(ctx, fullKey, rl.window)
	_, err := pipe.Exec(ctx)
	if err != nil {
		return true, err // fail open
	}
	return countCmd.Val() < int64(rl.limit), nil
}

// Gin middleware factory; keyFn extracts the identifier (IP, user, API key).
func (rl *RateLimiter) Middleware(keyFn func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := keyFn(c)
		ok, err := rl.Allow(c.Request.Context(), key)
		if err != nil {
			// log but allow (fail open) — swap to fail-closed if desired
			c.Next()
			return
		}
		if !ok {
			response.Error(c, http.StatusTooManyRequests, "rate_limited", "too many requests")
			c.Abort()
			return
		}
		c.Next()
	}
}

func IPKey(c *gin.Context) string {
	if uid, exists := c.Get("user_id"); exists {
		return "u:" + uid.(interface{ String() string }).String()
	}
	return "ip:" + c.ClientIP()
}