package bgin

import (
	"math"
	"net/http"
	"strconv"
)

type Response struct {
	Status      int             `json:"status"`
	Message     string          `json:"message"`
	Data        interface{}     `json:"data,omitempty"`
	Total       int64           `json:"total,omitempty"`
	PerPage     int64           `json:"per_page,omitempty"`
	CurrentPage int64           `json:"current_page,omitempty"`
	LastPage    int64           `json:"last_page,omitempty"`
	Errors      []ErrorResponse `json:"errors,omitempty"`
	Error       string          `json:"error,omitempty"`
}

type ErrorResponse struct {
	Field   interface{} `json:"field"`
	Message string      `json:"message"`
}

func (c *Context) ResponseMessage(status int) {
	c.Context.JSON(status, Response{
		Status:  status,
		Message: http.StatusText(status),
	})
}

func (c *Context) ResponseData(status int, data interface{}) {
	response := Response{
		Status:  status,
		Message: http.StatusText(status),
		Data:    data,
	}
	c.Context.JSON(status, response)
}

func (c *Context) ResponseDataList(status int, data interface{}, total int64) {
	// Default pagination values
	page, _ := strconv.ParseInt(c.Context.DefaultQuery("page", "1"), 10, 64)
	perPage, _ := strconv.ParseInt(c.Context.DefaultQuery("per_page", "10"), 10, 64)

	// Ensure reasonable values
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 10
	}

	lastPage := int64(0)
	if perPage > 0 {
		lastPage = int64(math.Ceil(float64(total) / float64(perPage)))
	}

	response := Response{
		Status:      status,
		Message:     http.StatusText(status),
		Data:        data,
		Total:       total,
		PerPage:     perPage,
		CurrentPage: page,
		LastPage:    lastPage,
	}

	c.Context.JSON(status, response)
}

func (c *Context) ResponseError(status int, err error) {
	response := Response{
		Status:  status,
		Message: http.StatusText(status),
	}

	if err != nil {
		response.Error = err.Error()
	}

	c.Context.AbortWithStatusJSON(status, response)
}

func (c *Context) ResponseErrors(status int, errors []ErrorResponse) {
	response := Response{
		Status:  status,
		Message: http.StatusText(status),
		Errors:  errors,
	}

	c.Context.AbortWithStatusJSON(status, response)
}
