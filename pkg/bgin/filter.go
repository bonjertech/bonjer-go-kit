package bgin

type Filters struct {
	Limit      int               `json:"limit"`
	Offset     int               `json:"offset"`
	Search     string            `json:"search"`
	Conditions map[string]string `json:"conditions"`
	StatusIds  []int64           `json:"status_ids"`
	SortBy     string            `json:"sort_by"`
}
