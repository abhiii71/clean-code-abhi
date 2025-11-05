package userauth

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type RateLimiterMiddleware interface {
	RateLimiter(limit int, windowSec int64) gin.HandlerFunc
}

type rateLimiterMiddleware struct {
	redisEntity RedisEntity
}

func NewRateLimiterMiddleware(redisEntity RedisEntity) RateLimiterMiddleware {
	return &rateLimiterMiddleware{redisEntity: redisEntity}
}

func (r *rateLimiterMiddleware) RateLimiter(limit int, windowSec int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now().Unix()

		// --- STEP 1: Get current request count ---
		count, err := r.redisEntity.GetInt(ip)
		if err != nil {
			// Redis returns an error if key does not exist → treat as 0
			count = 0
		}

		// --- STEP 2: Block if already over limit ---
		if count >= limit {
			log.Printf("🚫 Rate limit hit for %s (%d/%d)", ip, count, limit)
			response := ErrorsResponsesByCode(
				http.StatusTooManyRequests,
				"Rate limit exceeded. Try again later.",
				TooManyRequests,
				nil,
			)
			c.AbortWithStatusJSON(http.StatusTooManyRequests, response)
			return
		}

		// --- STEP 3: Increment request count ---
		newCount, err := r.redisEntity.IncrBy(ip, 1)
		if err != nil {
			log.Println("Redis IncrBy error:", err)
			c.Next()
			return
		}

		// --- STEP 4: Set expiry window only on first request ---
		if newCount == 1 {
			expireAt := time.Unix(now+windowSec, 0)
			r.redisEntity.ExpireAt(ip, expireAt)
			log.Printf("🕒 First hit for %s, window expires at %v", ip, expireAt)
		}

		log.Printf("✅ Client %s: %d/%d requests used", ip, newCount, limit)

		// --- STEP 5: Continue to next handler ---
		c.Next()
	}
}
