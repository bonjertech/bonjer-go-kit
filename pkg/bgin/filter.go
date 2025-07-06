package bgin

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type Filters struct {
	Limit      int               `json:"limit"`
	Offset     int               `json:"offset"`
	Search     string            `json:"search"`
	Conditions map[string]string `json:"conditions"`
	StatusIds  []int64           `json:"status_ids"`
	SortBy     string            `json:"sort_by"`
}

func GetFilters(c *gin.Context) *Filters {
	const (
		defaultPage    = 1
		defaultPerPage = 10
		defaultSort    = "id desc"
	)

	var (
		page, perPage int
		err           error
	)

	// Handle pagination
	pageStr := c.DefaultQuery("page", "")
	if pageStr != "" {
		page, err = strconv.Atoi(pageStr)
		if err != nil || page < 1 {
			page = defaultPage
		}
	} else {
		page = defaultPage
	}

	perPageStr := c.DefaultQuery("per_page", "")
	if perPageStr != "" {
		perPage, err = strconv.Atoi(perPageStr)
		if err != nil || perPage < 1 {
			perPage = defaultPerPage
		}
	} else {
		perPage = defaultPerPage
	}

	// Handle search
	search := ""
	if searchQuery := c.DefaultQuery("search", ""); searchQuery != "" {
		search = "%" + searchQuery + "%"
	}

	// Handle status IDs
	var statusIds []int64
	if statusIdsStr := c.DefaultQuery("status_ids", ""); statusIdsStr != "" {
		arrStr := strings.Split(statusIdsStr, ",")
		for _, s := range arrStr {
			if s != "" {
				if v, err := strconv.ParseInt(s, 10, 64); err == nil {
					statusIds = append(statusIds, v)
				}
			}
		}
	}

	// Handle sorting
	sortBy := defaultSort
	if sort := c.DefaultQuery("sort", ""); sort != "" {
		sortField := c.DefaultQuery("sort_by", "id")
		switch sort {
		case "ascend":
			sortBy = sortField + " asc"
		case "descend":
			sortBy = sortField + " desc"
		}
	}

	// Handle other conditions
	filtersConditions := make(map[string]string)
	queries := c.Request.URL.Query()

	for key, values := range queries {
		if len(values) == 0 {
			continue
		}

		if key != "page" && key != "per_page" && key != "search" &&
			key != "status_ids" && key != "sort" && key != "sort_by" {
			filtersConditions[key] = values[0]
		}
	}

	return &Filters{
		Limit:      perPage,
		Offset:     (page - 1) * perPage,
		Search:     search,
		Conditions: filtersConditions,
		StatusIds:  statusIds,
		SortBy:     sortBy,
	}
}
