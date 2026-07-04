package middleware

import (
	"net/http"
	"sync"
	"time"

	"fe/utils"

	"github.com/gin-gonic/gin"
)

type rateLimitEntry struct {
	count   int
	resetAt time.Time
}

var (
	rateLimitData = make(map[string]*rateLimitEntry)
	rateLimitMu   sync.Mutex
)

func RateLimit(maxRequests int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()

		rateLimitMu.Lock()
		entry, exists := rateLimitData[ip]
		if !exists {
			entry = &rateLimitEntry{}
			rateLimitData[ip] = entry
		}

		now := time.Now()
		if now.After(entry.resetAt) {
			entry.count = 0
			entry.resetAt = now.Add(window)
		}

		entry.count++
		exceeded := entry.count > maxRequests
		rateLimitMu.Unlock()

		if exceeded {
			utils.Fail(c, http.StatusTooManyRequests, "Terlalu banyak percobaan. Silakan coba lagi dalam beberapa menit.")
			c.Abort()
			return
		}

		c.Next()
	}
}
