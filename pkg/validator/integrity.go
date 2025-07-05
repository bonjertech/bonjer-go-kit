package validator

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// IsValidInt checks if a string can be converted to an integer.
func (pkg *Validator) IsValidInt(s string) bool {
	_, err := strconv.Atoi(s)
	return err == nil
}

// IsValidFloat checks if a string can be converted to a float.
func (pkg *Validator) IsValidFloat(s string) bool {
	_, err := strconv.ParseFloat(s, 64)
	return err == nil
}

// IsValidBool checks if a string can be converted to a boolean.
func (pkg *Validator) IsValidBool(s string) bool {
	_, err := strconv.ParseBool(s)
	return err == nil
}

// HasMinLength checks if the length of a string meets the minimum length.
// Uses utf8.RuneCountInString to support Unicode characters.
func (pkg *Validator) HasMinLength(s string, min int) bool {
	return utf8.RuneCountInString(s) >= min
}

// HasMaxLength checks if the length of a string does not exceed the maximum length.
// Uses utf8.RuneCountInString to support Unicode characters.
func (pkg *Validator) HasMaxLength(s string, max int) bool {
	return utf8.RuneCountInString(s) <= max
}

// IsWithinRangeInt checks if an integer is within the min and max range (inclusive).
func (pkg *Validator) IsWithinRangeInt(val, min, max int) bool {
	return val >= min && val <= max
}

// IsWithinRangeFloat checks if a float is within the min and max range (inclusive).
func (pkg *Validator) IsWithinRangeFloat(val, min, max float64) bool {
	return val >= min && val <= max
}

// IsFutureDate checks if the given date is a date in the future.
// The format of the layout must match the given date string.
// Example layout: "2006-01-02" for "YYYY-MM-DD"
func (pkg *Validator) IsFutureDate(dateStr, layout string) (bool, error) {
	t, err := time.Parse(layout, dateStr)
	if err != nil {
		return false, fmt.Errorf("invalid date format: %w", err)
	}
	return t.After(time.Now()), nil
}

// IsPastDate checks if the given date is a date in the past.
// The format of the layout must match the given date string.
// Example layout: "2006-01-02" for "YYYY-MM-DD"
func (pkg *Validator) IsPastDate(dateStr, layout string) (bool, error) {
	t, err := time.Parse(layout, dateStr)
	if err != nil {
		return false, fmt.Errorf("invalid date format: %w", err)
	}

	tNormalized := t.Truncate(24 * time.Hour).UTC()
	nowNormalized := time.Now().Truncate(24 * time.Hour).UTC()

	return tNormalized.Before(nowNormalized), nil
}

// IsValidChoice checks if the string value is in the list of valid choices.
func (pkg *Validator) IsValidChoice(value string, validChoices []string) bool {
	return slices.Contains(validChoices, value)
}

// IsNotEmpty checks if the string is not empty after being trimmed of spaces.
func (pkg *Validator) IsNotEmpty(s string) bool {
	return strings.TrimSpace(s) != ""
}

// IsPositiveInt checks if an integer is a positive number (greater than 0).
func (pkg *Validator) IsPositiveInt(val int) bool {
	return val > 0
}

// IsNonNegativeInt checks if an integer is a non-negative number (greater than or equal to 0).
func (pkg *Validator) IsNonNegativeInt(val int) bool {
	return val >= 0
}

// IsPositiveFloat checks if a float is a positive number (greater than 0).
func (pkg *Validator) IsPositiveFloat(val float64) bool {
	return val > 0
}

// IsNonNegativeFloat checks if a float is a non-negative number (greater than or equal to 0).
func (pkg *Validator) IsNonNegativeFloat(val float64) bool {
	return val >= 0
}

// ContainsOnlyLetters checks if the string contains only letters of the alphabet (a-z, A-Z).
func (pkg *Validator) ContainsOnlyLetters(s string) bool {
	for _, r := range s {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') {
			return false
		}
	}
	return true
}

// ContainsOnlyDigits checks if the string contains only digits (0-9).
func (pkg *Validator) ContainsOnlyDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// ContainsOnlyAlphanumeric checks if the string contains only letters and digits
func (pkg *Validator) ContainsOnlyAlphanumeric(s string) bool {
	for _, r := range s {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') && (r < '0' || r > '9') {
			return false
		}
	}
	return true
}
