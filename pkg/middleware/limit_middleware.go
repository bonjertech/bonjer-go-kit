package middleware

import (
	"net/http"
	"time"

	"github.com/bonjertech/bonjer-go-kit/pkg/bgin"
	"github.com/gin-gonic/gin"
)

func (m *Middleware) Limiter() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := bgin.NewContext(c)
		ip := ctx.ClientIP()
		limiter := m.GetLimiter(ip, 1, 5, time.Minute*10)

		if !limiter.Allow() {
			ctx.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "Too many requests"})
			return
		}

		ctx.Next()
	}
}
