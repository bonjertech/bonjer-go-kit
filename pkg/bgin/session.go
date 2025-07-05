package bgin

import "github.com/gin-gonic/gin"

type Sessions struct {
	UserId int64
}

func GetSessions(c *gin.Context) *Sessions {
	var sessionUserId int64
	userId, _ := c.Get("user_id")
	if userId != "" && userId != nil {
		sessionUserId = userId.(int64)
	}

	return &Sessions{
		UserId: sessionUserId,
	}
}
