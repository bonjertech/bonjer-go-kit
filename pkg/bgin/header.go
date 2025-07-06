package bgin

import (
	"net"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type Headers struct {
	Company        int64
	Theme          string
	Language       string
	DateFormat     string
	NumberDigit    string
	CurrencyFormat string
	Timezone       string
}

func GetHeaders(c *gin.Context) *Headers {
	if c == nil || c.Request == nil {
		return defaultHeaders()
	}

	return &Headers{
		Company:        parseCompanyHeader(c),
		Theme:          getHeaderWithDefault(c, "Theme", "light"),
		Language:       getHeaderWithDefault(c, "Language", "en"),
		DateFormat:     getHeaderWithDefault(c, "DateFormat", "DD/MM/YYYY HH:mm:ss"),
		NumberDigit:    getHeaderWithDefault(c, "NumberDigit", "0"),
		CurrencyFormat: getHeaderWithDefault(c, "CurrencyFormat", "IDR"),
		Timezone:       getHeaderWithDefault(c, "Timezone", "Asia/Jakarta"),
	}
}

// defaultHeaders returns headers with default values
func defaultHeaders() *Headers {
	return &Headers{
		Theme:          "light",
		Language:       "en",
		DateFormat:     "DD/MM/YYYY HH:mm:ss",
		NumberDigit:    "0",
		CurrencyFormat: "IDR",
		Timezone:       "Asia/Jakarta",
	}
}

// getHeaderWithDefault gets header value or returns default if empty
func getHeaderWithDefault(c *gin.Context, key, defaultValue string) string {
	if value := c.GetHeader(key); value != "" {
		return value
	}
	return defaultValue
}

// parseCompanyHeader parses Company header to int64
func parseCompanyHeader(c *gin.Context) int64 {
	companyStr := c.GetHeader("Company")
	if companyStr == "" {
		return 0
	}

	company, err := strconv.ParseInt(companyStr, 10, 64)
	if err != nil {
		return 0
	}
	return company
}

func (c *Context) GetClientIP() string {
	// Check X-Forwarded-For first
	if xForwardedFor := c.GetHeader("X-Forwarded-For"); xForwardedFor != "" {
		ips := strings.Split(xForwardedFor, ",")
		return strings.TrimSpace(ips[0])
	}

	// Fallback to RemoteAddr
	ip, _, err := net.SplitHostPort(c.Context.Request.RemoteAddr)
	if err != nil {
		return c.Context.Request.RemoteAddr
	}

	return ip
}
