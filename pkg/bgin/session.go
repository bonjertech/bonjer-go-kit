package bgin

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

type Sessions struct {
	UserID int64 `json:"user_id"`
}

func GetSessions(c *gin.Context) *Sessions {
	// Initialize with default zero value
	session := &Sessions{}

	// Try to get user ID from different sources
	if userID, exists := c.Get("user_id"); exists {
		switch v := userID.(type) {
		case int64:
			session.UserID = v
		case int:
			session.UserID = int64(v)
		case float64:
			session.UserID = int64(v)
		case string:
			if id, err := strconv.ParseInt(v, 10, 64); err == nil {
				session.UserID = id
			}
		}
	}

	return session
}
