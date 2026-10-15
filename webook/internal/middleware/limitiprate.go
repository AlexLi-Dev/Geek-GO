// Author: Lutong.li
package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

type limiteriprate struct {
	limiters *sync.Map
}

func NewLimiterIPRateLimiter() *limiteriprate {
	return &limiteriprate{}
}

func (l *limiteriprate) getLimiter(ip string) *rate.Limiter {
	limiter, ok := l.limiters.Load(ip)
	if !ok {
		// 5 req/s，最大突发 10
		limiter, _ = l.limiters.LoadOrStore(ip,
			rate.NewLimiter(rate.Every(time.Second), 10))
	}
	return limiter.(*rate.Limiter)
}

func (l *limiteriprate) RateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		limiter := l.getLimiter(ip)

		if !limiter.Allow() {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "too many requests",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}
