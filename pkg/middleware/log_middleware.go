package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func (m *Middleware) Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		logField := logrus.Fields{
			"status":     c.Writer.Status(),
			"method":     c.Request.Method,
			"path":       c.Request.URL.Path,
			"latency":    fmt.Sprintf("%.3fs", time.Since(start).Seconds()),
			"client_ip":  c.ClientIP(),
			"user_agent": c.Request.UserAgent(),
		}

		c.Next()

		m.Options.Log.Logrus.WithFields(logField).Info("Http Request")
	}
}
