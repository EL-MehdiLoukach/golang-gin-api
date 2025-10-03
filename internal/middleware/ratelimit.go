package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/EL-MehdiLoukach/golang-gin-api/internal/config"
	"github.com/EL-MehdiLoukach/golang-gin-api/internal/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// RateLimiter holds rate limiting information for each IP
type RateLimiter struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// RateLimitMiddleware creates a rate limiting middleware
func RateLimitMiddleware(cfg *config.Config) gin.HandlerFunc {
	// Map to store rate limiters for each IP
	limiters := make(map[string]*RateLimiter)
	mu := &sync.RWMutex{}

	// Cleanup goroutine to remove old entries
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				mu.Lock()
				for ip, limiter := range limiters {
					if time.Since(limiter.lastSeen) > 3*time.Minute {
						delete(limiters, ip)
					}
				}
				mu.Unlock()
			}
		}
	}()

	return func(c *gin.Context) {
		ip := c.ClientIP()

		mu.Lock()
		limiter, exists := limiters[ip]
		if !exists {
			// Create new rate limiter for this IP
			// Allow cfg.RateLimit.RequestsPerMinute requests per minute with burst of cfg.RateLimit.Burst
			limiter = &RateLimiter{
				limiter: rate.NewLimiter(
					rate.Limit(cfg.RateLimit.RequestsPerMinute)/60, // Convert per minute to per second
					cfg.RateLimit.Burst,
				),
				lastSeen: time.Now(),
			}
			limiters[ip] = limiter
		}
		limiter.lastSeen = time.Now()
		mu.Unlock()

		// Check if request is allowed
		if !limiter.limiter.Allow() {
			c.JSON(http.StatusTooManyRequests, models.NewErrorResponse(
				"RATE_LIMIT_EXCEEDED",
				"Rate limit exceeded",
				"Too many requests from this IP address",
			))
			c.Abort()
			return
		}

		c.Next()
	}
}
