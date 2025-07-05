package bgin

import (
	"math"
	"net/http"
	"strconv"
)

type Response struct {
	Status      int              `json:"status"`
	Message     string           `json:"message"`
	Data        *any             `json:"data,omitempty"`
	Total       *int64           `json:"total,omitempty"`
	PerPage     *int64           `json:"per_page,omitempty"`
	CurrentPage *int64           `json:"current_page,omitempty"`
	LastPage    *int64           `json:"last_page,omitempty"`
	Errors      *[]ErrorResponse `json:"errors,omitempty"`
	Error       *string          `json:"error,omitempty"`
}

type ErrorResponse struct {
	Field   any    `json:"field"`
	Message string `json:"message"`
}

func (pkg *Context) ResponseMessage(status int) {
	response := Response{
		Status:  status,
		Message: http.StatusText(status),
	}

	pkg.JSON(status, response)
}

func (pkg *Context) ResponseData(status int, data any) {
	response := Response{
		Status:  status,
		Message: http.StatusText(status),
	}

	if data != nil {
		response.Data = &data
	}

	pkg.JSON(status, response)
}

func (pkg *Context) ResponseDataList(status int, data any, total int64) {
	response := Response{
		Status:  status,
		Message: http.StatusText(status),
	}

	if data != nil {
		response.Data = &data
	}

	if total != 0 {
		page, _ := strconv.ParseInt(pkg.DefaultQuery("page", "1"), 10, 64)
		perPage, _ := strconv.ParseInt(pkg.DefaultQuery("per_page", "10"), 10, 64)
		response.Total = &total
		response.PerPage = &perPage
		response.CurrentPage = &page
		lastPage := int64(math.Ceil(float64(total) / float64(perPage)))
		response.LastPage = &lastPage
	} else {
		zero := int64(0)
		response.Total = &zero
		response.PerPage = &zero
		response.CurrentPage = &zero
		response.LastPage = &zero

	}

	pkg.JSON(status, response)
}

func (pkg *Context) ResponseError(status int, err error) {
	response := Response{
		Status:  status,
		Message: http.StatusText(status),
	}

	if err != nil {
		errMessage := err.Error()
		response.Error = &errMessage
	}
	pkg.JSON(status, response)
	pkg.IsAborted()
}

func (pkg *Context) ResponseErrors(status int, errors []ErrorResponse) {
	response := Response{
		Status:  status,
		Message: http.StatusText(status),
	}

	if errors != nil {
		response.Errors = &errors
	}
	pkg.JSON(status, response)
	pkg.IsAborted()
}
