package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// SecurityHeaders attaches baseline HTTP security headers to API responses.
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Next()
	}
}

type rateEntry struct {
	count   int
	resetAt time.Time
}

// LoginRateLimit limits repeated login attempts from the same client IP within a window.
func LoginRateLimit(maxAttempts int, window time.Duration) gin.HandlerFunc {
	var (
		mu      sync.Mutex
		clients = make(map[string]*rateEntry)
	)

	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()

		mu.Lock()
		// Prune expired entries periodically when map grows
		if len(clients) > 512 {
			for k, v := range clients {
				if now.After(v.resetAt) {
					delete(clients, k)
				}
			}
		}

		entry, exists := clients[ip]
		if !exists || now.After(entry.resetAt) {
			clients[ip] = &rateEntry{
				count:   1,
				resetAt: now.Add(window),
			}
			mu.Unlock()
			c.Next()
			return
		}

		if entry.count >= maxAttempts {
			retryAfter := int(entry.resetAt.Sub(now).Seconds())
			if retryAfter < 1 {
				retryAfter = 1
			}
			mu.Unlock()
			c.Header("Retry-After", strconv.Itoa(retryAfter))
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "Terlalu banyak percobaan login. Silakan coba lagi dalam beberapa saat.",
			})
			return
		}

		entry.count++
		mu.Unlock()
		c.Next()
	}
}
