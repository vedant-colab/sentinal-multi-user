package middleware

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type RateLimiter struct {
	RDB       *redis.Client
	Limit     int
	Window    time.Duration
	KeyPrefix string
}

func NewRateLimiter(rdb *redis.Client, limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		RDB:       rdb,
		Limit:     limit,
		Window:    window,
		KeyPrefix: "rl:",
	}
}

func (rl *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		key := rl.KeyPrefix + ip

		// INCR
		count, err := rl.RDB.Incr(c, key).Result()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "rate limit error"})
			c.Abort()
			return
		}

		// set expiry on first hit
		if count == 1 {
			_ = rl.RDB.Expire(c, key, rl.Window).Err()
		}

		if int(count) > rl.Limit {
			c.Header("Retry-After", strconv.Itoa(int(rl.Window.Seconds())))
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "rate limit exceeded",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
