package bgin

import (
	"strconv"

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
	theme := ""
	if c.Request != nil {
		theme = c.GetHeader("Theme")
	}
	if theme == "" {
		theme = "light"
	}

	language := ""
	if c.Request != nil {
		language = c.GetHeader("Language")
	}
	if language == "" {
		language = "en"
	}

	dateFormat := ""
	if c.Request != nil {
		dateFormat = c.GetHeader("DateFormat")
	}
	if dateFormat == "" {
		dateFormat = "DD/MM/YYYY HH:mm:ss"
	}

	numberDigit := ""
	if c.Request != nil {
		numberDigit = c.GetHeader("NumberDigit")
	}
	if numberDigit == "" {
		numberDigit = "0"
	}

	currencyFormat := ""
	if c.Request != nil {
		currencyFormat = c.GetHeader("CurrencyFormat")
	}
	if currencyFormat == "" {
		currencyFormat = "IDR"
	}

	timezone := ""
	if c.Request != nil {
		timezone = c.GetHeader("Timezone")
	}
	if timezone == "" {
		timezone = "Asia/Jakarta"
	}

	var company int64
	companyStr := ""
	if c.Request != nil {
		companyStr = c.GetHeader("Company")
	}
	if companyStr != "" {
		company, _ = strconv.ParseInt(companyStr, 10, 64)
	}

	return &Headers{
		Company:        company,
		Theme:          theme,
		Language:       language,
		DateFormat:     dateFormat,
		NumberDigit:    numberDigit,
		CurrencyFormat: currencyFormat,
		Timezone:       timezone,
	}
}
