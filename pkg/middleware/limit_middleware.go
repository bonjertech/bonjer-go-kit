package middleware

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func (m *Middleware) Limiter() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		limiter := m.GetLimiter(ip, 1, 5, time.Minute*10)

		if !limiter.Allow() {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "Too many requests"})
			return
		}

		c.Next()
	}
}
