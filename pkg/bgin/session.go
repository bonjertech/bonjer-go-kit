package bgin

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

type Sessions struct {
	UserId int64 `json:"user_id"`
}

func GetSessions(c *gin.Context) *Sessions {
	// Initialize with default zero value
	session := &Sessions{}

	// Try to get user ID from different sources
	if userID, exists := c.Get("user_id"); exists {
		switch v := userID.(type) {
		case int64:
			session.UserId = v
		case int:
			session.UserId = int64(v)
		case float64:
			session.UserId = int64(v)
		case string:
			if id, err := strconv.ParseInt(v, 10, 64); err == nil {
				session.UserId = id
			}
		}
	}

	return session
}
