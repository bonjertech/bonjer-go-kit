package validator

import (
	"testing"
	"time"
)

func init() {
	validator = NewValidator()
}

// TestIsValidInt menguji fungsi IsValidInt.
func TestIsValidInt(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"Valid integer", "123", true},
		{"Valid negative integer", "-456", true},
		{"Zero", "0", true},
		{"Float string", "123.45", false},
		{"Non-numeric string", "abc", false},
		{"Empty string", "", false},
		{"String with spaces", " 123 ", false}, // strconv.Atoi does not trim spaces
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validator.IsValidInt(tt.input); got != tt.want {
				t.Errorf("IsValidInt(%q) = %t; want %t", tt.input, got, tt.want)
			}
		})
	}
}

// TestIsValidFloat menguji fungsi IsValidFloat.
func TestIsValidFloat(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"Valid float", "123.45", true},
		{"Valid negative float", "-12.3", true},
		{"Valid integer string", "100", true},
		{"Zero", "0.0", true},
		{"Non-numeric string", "xyz", false},
		{"Empty string", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validator.IsValidFloat(tt.input); got != tt.want {
				t.Errorf("IsValidFloat(%q) = %t; want %t", tt.input, got, tt.want)
			}
		})
	}
}

// TestIsValidBool menguji fungsi IsValidBool.
func TestIsValidBool(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"Valid true", "true", true},
		{"Valid TRUE", "TRUE", true},
		{"Valid 1", "1", true},
		{"Valid false", "false", true},
		{"Valid FALSE", "FALSE", true},
		{"Valid 0", "0", true},
		{"Invalid string", "yes", false},
		{"Empty string", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validator.IsValidBool(tt.input); got != tt.want {
				t.Errorf("IsValidBool(%q) = %t; want %t", tt.input, got, tt.want)
			}
		})
	}
}

// TestHasMinLength menguji fungsi HasMinLength.
func TestHasMinLength(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		minLength int
		want      bool
	}{
		{"Meets min length", "hello", 5, true},
		{"Exceeds min length", "hello world", 5, true},
		{"Below min length", "hi", 5, false},
		{"Empty string, min 0", "", 0, true},
		{"Empty string, min 1", "", 1, false},
		{"Unicode chars meet min", "你好世界", 4, true}, // 4 runes
		{"Unicode chars below min", "你好", 3, false}, // 2 runes
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validator.HasMinLength(tt.input, tt.minLength); got != tt.want {
				t.Errorf("HasMinLength(%q, %d) = %t; want %t", tt.input, tt.minLength, got, tt.want)
			}
		})
	}
}

// TestHasMaxLength menguji fungsi HasMaxLength.
func TestHasMaxLength(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		maxLength int
		want      bool
	}{
		{"Meets max length", "hello", 5, true},
		{"Below max length", "hi", 5, true},
		{"Exceeds max length", "hello world", 5, false},
		{"Empty string, max 0", "", 0, true},
		{"Empty string, max 1", "", 1, true},
		{"Unicode chars meet max", "你好世界", 4, true},     // 4 runes
		{"Unicode chars exceed max", "你好世界!", 4, false}, // 5 runes
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validator.HasMaxLength(tt.input, tt.maxLength); got != tt.want {
				t.Errorf("HasMaxLength(%q, %d) = %t; want %t", tt.input, tt.maxLength, got, tt.want)
			}
		})
	}
}

// TestIsWithinRangeInt menguji fungsi IsWithinRangeInt.
func TestIsWithinRangeInt(t *testing.T) {
	tests := []struct {
		name string
		val  int
		min  int
		max  int
		want bool
	}{
		{"Within range", 5, 1, 10, true},
		{"At min boundary", 1, 1, 10, true},
		{"At max boundary", 10, 1, 10, true},
		{"Below range", 0, 1, 10, false},
		{"Above range", 11, 1, 10, false},
		{"Negative range - within", -5, -10, -1, true},
		{"Negative range - outside", 0, -10, -1, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validator.IsWithinRangeInt(tt.val, tt.min, tt.max); got != tt.want {
				t.Errorf("IsWithinRangeInt(%d, %d, %d) = %t; want %t", tt.val, tt.min, tt.max, got, tt.want)
			}
		})
	}
}

// TestIsWithinRangeFloat menguji fungsi IsWithinRangeFloat.
func TestIsWithinRangeFloat(t *testing.T) {
	tests := []struct {
		name string
		val  float64
		min  float64
		max  float64
		want bool
	}{
		{"Within range", 5.5, 1.0, 10.0, true},
		{"At min boundary", 1.0, 1.0, 10.0, true},
		{"At max boundary", 10.0, 1.0, 10.0, true},
		{"Below range", 0.9, 1.0, 10.0, false},
		{"Above range", 10.1, 1.0, 10.0, false},
		{"Negative range - within", -5.5, -10.0, -1.0, true},
		{"Negative range - outside", 0.0, -10.0, -1.0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validator.IsWithinRangeFloat(tt.val, tt.min, tt.max); got != tt.want {
				t.Errorf("IsWithinRangeFloat(%f, %f, %f) = %t; want %t", tt.val, tt.min, tt.max, got, tt.want)
			}
		})
	}
}

// TestIsFutureDate menguji fungsi IsFutureDate.
func TestIsFutureDate(t *testing.T) {
	now := time.Now()
	yesterday := now.Add(-24 * time.Hour).Format("2006-01-02")
	tomorrow := now.Add(24 * time.Hour).Format("2006-01-02")
	today := now.Format("2006-01-02")
	invalidDate := "2023-13-01" // Invalid month

	tests := []struct {
		name string
		date string
		want bool
		err  bool
	}{
		{"Future date", tomorrow, true, false},
		{"Past date", yesterday, false, false},
		{"Today's date", today, false, false}, // Today is not in the future
		{"Invalid format", "2023/01/01", false, true},
		{"Invalid date value", invalidDate, false, true},
	}

	layout := "2006-01-02"
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := validator.IsFutureDate(tt.date, layout)
			if (err != nil) != tt.err {
				t.Errorf("IsFutureDate() error = %v, wantErr %t", err, tt.err)
				return
			}
			if got != tt.want {
				t.Errorf("IsFutureDate(%q) = %t; want %t", tt.date, got, tt.want)
			}
		})
	}
}

// TestIsPastDate menguji fungsi IsPastDate.
func TestIsPastDate(t *testing.T) {
	now := time.Now()
	yesterday := now.Add(-24 * time.Hour).Format("2006-01-02")
	tomorrow := now.Add(24 * time.Hour).Format("2006-01-02")
	today := now.Format("2006-01-02")
	invalidDate := "2023-13-01" // Invalid month

	tests := []struct {
		name string
		date string
		want bool
		err  bool
	}{
		{"Past date", yesterday, true, false},
		{"Future date", tomorrow, false, false},
		{"Today's date", today, false, false},
		{"Invalid format", "01/01/2023", false, true},
		{"Invalid date value", invalidDate, false, true},
	}

	layout := "2006-01-02"
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := validator.IsPastDate(tt.date, layout)
			if (err != nil) != tt.err {
				t.Errorf("IsPastDate() error = %v, wantErr %t", err, tt.err)
				return
			}
			if got != tt.want {
				t.Errorf("IsPastDate(%q) = %t; want %t", tt.date, got, tt.want)
			}
		})
	}
}

// TestIsValidChoice menguji fungsi IsValidChoice.
func TestIsValidChoice(t *testing.T) {
	validColors := []string{"red", "green", "blue"}
	tests := []struct {
		name    string
		value   string
		choices []string
		want    bool
	}{
		{"Valid choice", "red", validColors, true},
		{"Invalid choice", "yellow", validColors, false},
		{"Empty string in choices", "", []string{"", "a", "b"}, true},
		{"Empty string not in choices", "", []string{"a", "b"}, false},
		{"Empty choices list", "red", []string{}, false},
		{"Case sensitivity", "Red", validColors, false}, // Case-sensitive comparison
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validator.IsValidChoice(tt.value, tt.choices); got != tt.want {
				t.Errorf("IsValidChoice(%q, %v) = %t; want %t", tt.value, tt.choices, got, tt.want)
			}
		})
	}
}

// TestIsNotEmpty menguji fungsi IsNotEmpty.
func TestIsNotEmpty(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"Non-empty string", "hello", true},
		{"String with spaces", "  hello  ", true},
		{"Only spaces", "   ", false},
		{"Empty string", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validator.IsNotEmpty(tt.input); got != tt.want {
				t.Errorf("IsNotEmpty(%q) = %t; want %t", tt.input, got, tt.want)
			}
		})
	}
}

// TestIsPositiveInt menguji fungsi IsPositiveInt.
func TestIsPositiveInt(t *testing.T) {
	tests := []struct {
		name string
		val  int
		want bool
	}{
		{"Positive number", 5, true},
		{"Zero", 0, false},
		{"Negative number", -1, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validator.IsPositiveInt(tt.val); got != tt.want {
				t.Errorf("IsPositiveInt(%d) = %t; want %t", tt.val, got, tt.want)
			}
		})
	}
}

// TestIsNonNegativeInt menguji fungsi IsNonNegativeInt.
func TestIsNonNegativeInt(t *testing.T) {
	tests := []struct {
		name string
		val  int
		want bool
	}{
		{"Positive number", 5, true},
		{"Zero", 0, true},
		{"Negative number", -1, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validator.IsNonNegativeInt(tt.val); got != tt.want {
				t.Errorf("IsNonNegativeInt(%d) = %t; want %t", tt.val, got, tt.want)
			}
		})
	}
}

// TestIsPositiveFloat menguji fungsi IsPositiveFloat.
func TestIsPositiveFloat(t *testing.T) {
	tests := []struct {
		name string
		val  float64
		want bool
	}{
		{"Positive number", 5.5, true},
		{"Zero", 0.0, false},
		{"Negative number", -0.1, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validator.IsPositiveFloat(tt.val); got != tt.want {
				t.Errorf("IsPositiveFloat(%f) = %t; want %t", tt.val, got, tt.want)
			}
		})
	}
}

// TestIsNonNegativeFloat menguji fungsi IsNonNegativeFloat.
func TestIsNonNegativeFloat(t *testing.T) {
	tests := []struct {
		name string
		val  float64
		want bool
	}{
		{"Positive number", 5.5, true},
		{"Zero", 0.0, true},
		{"Negative number", -0.1, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validator.IsNonNegativeFloat(tt.val); got != tt.want {
				t.Errorf("IsNonNegativeFloat(%f) = %t; want %t", tt.val, got, tt.want)
			}
		})
	}
}

// TestContainsOnlyLetters menguji fungsi ContainsOnlyLetters.
func TestContainsOnlyLetters(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"Only letters", "HelloWorld", true},
		{"Letters with space", "Hello World", false},
		{"Letters with number", "Hello123", false},
		{"Only numbers", "12345", false},
		{"Empty string", "", true}, // Technically contains no non-letters
		{"Letters with symbol", "Hello!", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validator.ContainsOnlyLetters(tt.input); got != tt.want {
				t.Errorf("ContainsOnlyLetters(%q) = %t; want %t", tt.input, got, tt.want)
			}
		})
	}
}

// TestContainsOnlyDigits menguji fungsi ContainsOnlyDigits.
func TestContainsOnlyDigits(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"Only digits", "12345", true},
		{"Digits with letters", "123abc", false},
		{"Digits with space", "123 45", false},
		{"Empty string", "", true}, // Technically contains no non-digits
		{"Digits with symbol", "123!", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validator.ContainsOnlyDigits(tt.input); got != tt.want {
				t.Errorf("ContainsOnlyDigits(%q) = %t; want %t", tt.input, got, tt.want)
			}
		})
	}
}

// TestContainsOnlyAlphanumeric menguji fungsi ContainsOnlyAlphanumeric.
func TestContainsOnlyAlphanumeric(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"Only alphanumeric", "abcXYZ123", true},
		{"Alphanumeric with space", "abc 123", false},
		{"Alphanumeric with symbol", "abc!123", false},
		{"Empty string", "", true},
		{"Only symbols", "!@#", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validator.ContainsOnlyAlphanumeric(tt.input); got != tt.want {
				t.Errorf("ContainsOnlyAlphanumeric(%q) = %t; want %t", tt.input, got, tt.want)
			}
		})
	}
}
