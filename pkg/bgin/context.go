package bgin

import (
	"net"
	"net/url"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type Context struct {
	*gin.Context
	Filters  *Filters
	Sessions *Sessions
	Headers  *Headers
}

func NewContext(c *gin.Context) *Context {
	return &Context{
		Context:  c,
		Filters:  GetFilters(c),
		Sessions: GetSessions(c),
		Headers:  GetHeaders(c),
	}
}

func GetFilters(c *gin.Context) *Filters {
	var err error

	var page, perPage int
	if c.DefaultQuery("page", "") != "" {
		page, err = strconv.Atoi(c.DefaultQuery("page", ""))
		if err != nil {
			page = 1
		}
	}
	if c.DefaultQuery("per_page", "") != "" {
		perPage, err = strconv.Atoi(c.DefaultQuery("per_page", ""))
		if err != nil {
			perPage = 10
		}
	}

	filtersLimit := perPage
	filtersOffset := (page - 1) * perPage

	var search string
	if c.DefaultQuery("search", "") != "" {
		search = "%" + c.DefaultQuery("search", "") + "%"
	}
	filtersSearch := search

	var statusIds []int64
	if c.DefaultQuery("status_ids", "") != "" {
		arrStr := strings.Split(c.DefaultQuery("status_ids", ""), ",")
		for _, s := range arrStr {
			if s != "" {
				v, _ := strconv.ParseInt(s, 10, 64)
				statusIds = append(statusIds, v)
			}
		}
	}
	filtersStatusIds := statusIds

	var sortBy string
	sort := c.DefaultQuery("sort", "")
	if sort != "" {
		sortBy = c.DefaultQuery("sort_by", "id")
		switch sort {
		case "ascend":
			sortBy += " asc"
		case "descend":
			sortBy += " desc"
		default:
			sortBy += " desc"
		}
	}
	filtersSortBy := sortBy

	filtersConditions := make(map[string]string)

	var queries url.Values
	if c.Request != nil {
		queries = c.Request.URL.Query()
	}

	keys := make([]string, len(queries))
	idx := 0
	for k := range queries {
		if k != "page" &&
			k != "per_page" &&
			k != "search" &&
			k != "status_ids" &&
			k != "sort" &&
			k != "sort_by" {
			keys[idx] = k
			idx++
		}
	}
	for _, key := range keys {
		filtersConditions[key] = c.DefaultQuery(key, "")
	}

	return &Filters{
		Limit:      filtersLimit,
		Offset:     filtersOffset,
		Search:     filtersSearch,
		Conditions: filtersConditions,
		StatusIds:  filtersStatusIds,
		SortBy:     filtersSortBy,
	}

}

func (pkg *Context) SetFilters(query string) {
	pkg.Filters.Conditions[query] = pkg.DefaultQuery(query, "")
}

func (pkg *Context) GetClientIP() string {
	xForwardedFor := pkg.GetHeader("X-Forwarded-For")
	if xForwardedFor != "" {
		ips := strings.Split(xForwardedFor, ",")
		return strings.TrimSpace(ips[0])
	}

	ip, _, err := net.SplitHostPort(pkg.Request.RemoteAddr)
	if err != nil {
		return pkg.Request.RemoteAddr
	}

	return ip
}
