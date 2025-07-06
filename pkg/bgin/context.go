package bgin

import (
	"github.com/gin-gonic/gin"
)

type Context struct {
	*gin.Context
	Filters  *Filters
	Sessions *Sessions
	Headers  *Headers
}

func NewContext(c *gin.Context) *Context {
	filters := GetFilters(c)
	sessions := GetSessions(c)
	headers := GetHeaders(c)

	return &Context{
		Context:  c,
		Filters:  filters,
		Sessions: sessions,
		Headers:  headers,
	}
}
