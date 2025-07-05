package util

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/bonjertech/bonjer-gokit/pkg/log"
)

type Util struct {
	log *log.Logger
}

func NewUtil(log *log.Logger) *Util {
	return &Util{
		log: log,
	}
}

// GenerateDateRange generates daily, monthly, and yearly ranges based on the input dates.
func (pkg *Util) GenerateDateRange(start, end string) (daily []string, monthly []string, yearly []string, err error) {
	const layout = "2006-01-02"

	// Parse the input dates
	startDate, err := time.Parse(layout, start)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("invalid start date: %w", err)
	}

	endDate, err := time.Parse(layout, end)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("invalid end date: %w", err)
	}

	if endDate.Before(startDate) {
		return nil, nil, nil, fmt.Errorf("end date must not be before start date")
	}

	// Generate daily dates
	daily = []string{}
	current := startDate
	for !current.After(endDate) {
		daily = append(daily, current.Format(layout))
		current = current.AddDate(0, 0, 1) // Add 1 day
	}

	// Generate monthly dates
	monthlyMap := make(map[string]struct{})
	current = startDate
	for !current.After(endDate) {
		monthYear := current.Format("Jan")
		if _, exists := monthlyMap[monthYear]; !exists {
			monthlyMap[monthYear] = struct{}{}
		}
		current = current.AddDate(0, 0, 1) // Add 1 day
	}
	monthly = make([]string, 0, len(monthlyMap))
	for key := range monthlyMap {
		monthly = append(monthly, key)
	}

	// Generate yearly dates
	yearlyMap := make(map[string]struct{})
	current = startDate
	for !current.After(endDate) {
		year := current.Format("2006")
		if _, exists := yearlyMap[year]; !exists {
			yearlyMap[year] = struct{}{}
		}
		current = current.AddDate(0, 0, 1) // Add 1 day
	}
	yearly = make([]string, 0, len(yearlyMap))
	for key := range yearlyMap {
		yearly = append(yearly, key)
	}

	return daily, monthly, yearly, nil
}

func (pkg *Util) CopyFile(source, dest string) error {
	srcFile, err := os.Open(source)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer func() {
		if closeErr := srcFile.Close(); closeErr != nil {
			pkg.log.Logrus.Error("warning: failed to close source file", closeErr)
		}
	}()

	srcInfo, err := os.Stat(source)
	if err != nil {
		return fmt.Errorf("failed to get source file info: %w", err)
	}

	destFile, err := os.OpenFile(dest, os.O_RDWR|os.O_CREATE|os.O_TRUNC, srcInfo.Mode())
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer func() {
		if closeErr := destFile.Close(); closeErr != nil {
			pkg.log.Logrus.Error("warning: failed to close destination file", closeErr)
		}
	}()

	if _, err = io.Copy(destFile, srcFile); err != nil {
		_ = os.Remove(dest)
		return fmt.Errorf("copy failed: %w", err)
	}

	if err := destFile.Sync(); err != nil {
		return fmt.Errorf("failed to sync destination file: %w", err)
	}

	return nil
}
