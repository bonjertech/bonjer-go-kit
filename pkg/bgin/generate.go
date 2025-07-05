package bgin

import "time"

func (pkg *Context) GenerateTimezone(baseTime time.Time) time.Time {
	timezone := pkg.GetHeader("Timezone")
	if timezone == "" {
		timezone = "Asia/Jakarta"
	}
	loc, _ := time.LoadLocation(timezone)
	return baseTime.In(loc)
}
