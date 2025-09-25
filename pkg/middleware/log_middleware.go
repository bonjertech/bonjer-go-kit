package middleware

import (
	"fmt"
	"time"

	"github.com/bonjertech/bonjer-go-kit/pkg/bgin"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func (m *Middleware) Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := bgin.NewContext(c)

		start := time.Now()

		logField := logrus.Fields{
			"status":     ctx.Writer.Status(),
			"method":     ctx.Request.Method,
			"path":       ctx.Request.URL.Path,
			"latency":    fmt.Sprintf("%.3fs", time.Since(start).Seconds()),
			"client_ip":  ctx.ClientIP(),
			"user_agent": ctx.Request.UserAgent(),
		}

		ctx.Next()

		m.Options.Log.Logrus.WithFields(logField).Info("Http Request")
	}
}
