package validator

import "testing"

var validator *Validator

func init() {
	validator = NewValidator()
}

// TestSanitizeSQLInput menguji fungsi SanitizeSQLInput.
func TestSanitizeSQLInput(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Should replace single quote with double single quotes",
			input:    "O'Reilly",
			expected: "O''Reilly",
		},
		{
			name:     "Should remove semicolon",
			input:    "DROP TABLE users;--",
			expected: "DROP TABLE users",
		},
		{
			name:     "Should remove SQL comments",
			input:    "SELECT * FROM users -- comment",
			expected: "SELECT * FROM users",
		},
		{
			name:     "Should remove multi-line comments",
			input:    "SELECT * FROM users /* comment */",
			expected: "SELECT * FROM users",
		},
		{
			name:     "Should handle mixed dangerous characters",
			input:    "id=1'; DROP TABLE users; --",
			expected: "id=1'' DROP TABLE users",
		},
		{
			name:     "Should return same string for safe input",
			input:    "safe_string",
			expected: "safe_string",
		},
		{
			name:     "Should handle empty string",
			input:    "",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := validator.SanitizeSQLInput(tt.input)
			if got != tt.expected {
				t.Errorf("SanitizeSQLInput(%q) = %q; want %q", tt.input, got, tt.expected)
			}
		})
	}
}

// TestEscapeHTML menguji fungsi EscapeHTML.
func TestEscapeHTML(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Should escape basic HTML tags",
			input:    "<script>alert('Hello');</script>",
			expected: "&lt;script&gt;alert(&#39;Hello&#39;);&lt;/script&gt;",
		},
		{
			name:     "Should escape ampersand and quotes",
			input:    "A & B \"C'D\"",
			expected: "A &amp; B &#34;C&#39;D&#34;",
		},
		{
			name:     "Should handle already escaped characters",
			input:    "&lt;p&gt;Hello&lt;/p&gt;",
			expected: "&amp;lt;p&amp;gt;Hello&amp;lt;/p&amp;gt;", // html.EscapeString escapes existing entities
		},
		{
			name:     "Should return same string for plain text",
			input:    "Hello World",
			expected: "Hello World",
		},
		{
			name:     "Should handle empty string",
			input:    "",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := validator.EscapeHTML(tt.input)
			if got != tt.expected {
				t.Errorf("EscapeHTML(%q) = %q; want %q", tt.input, got, tt.expected)
			}
		})
	}
}

// TestRemoveScriptTags menguji fungsi RemoveScriptTags.
func TestRemoveScriptTags(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Should remove basic script tag",
			input:    "Hello <script>alert('XSS');</script> World",
			expected: "Hello  World",
		},
		{
			name:     "Should remove script tag with attributes",
			input:    `Hello <script type="text/javascript">alert('XSS');</script> World`,
			expected: "Hello  World",
		},
		{
			name:     "Should remove multiple script tags",
			input:    "Before<script>1</script>Middle<script>2</script>After",
			expected: "BeforeMiddleAfter",
		},
		{
			name:     "Should handle empty script tags",
			input:    "Empty <script></script> Tag",
			expected: "Empty  Tag",
		},
		{
			name:     "Should be case-insensitive",
			input:    "Case <SCRIPT>alert('test');</script> Sensitive",
			expected: "Case  Sensitive",
		},
		{
			name:     "Should return same string if no script tag",
			input:    "No script here",
			expected: "No script here",
		},
		{
			name:     "Should handle empty string",
			input:    "",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := validator.RemoveScriptTags(tt.input)
			if got != tt.expected {
				t.Errorf("RemoveScriptTags(%q) = %q; want %q", tt.input, got, tt.expected)
			}
		})
	}
}

// TestIsValidEmail menguji fungsi IsValidEmail.
func TestIsValidEmail(t *testing.T) {
	tests := []struct {
		name  string
		email string
		want  bool
	}{
		{"Valid email", "test@example.com", true},
		{"Valid email with subdomain", "user.name@sub.domain.co.uk", true},
		{"Valid email with plus alias", "test+alias@example.com", true},
		{"Invalid email - no at sign", "testexample.com", false},
		{"Invalid email - no domain", "test@", false},
		{"Invalid email - no username", "@example.com", false},
		{"Invalid email - two at signs", "test@example@com", false},
		{"Invalid email - leading dot", ".test@example.com", false},
		{"Invalid email - trailing dot", "test@example.com.", false},
		{"Invalid email - consecutive dots", "test..name@example.com", false},
		{"Invalid email - IP address domain (not supported by simple regex)", "test@[127.0.0.1]", false}, // Simple regex won't cover this
		{"Empty string", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validator.IsValidEmail(tt.email); got != tt.want {
				t.Errorf("IsValidEmail(%q) = %t; want %t", tt.email, got, tt.want)
			}
		})
	}
}

// TestIsStrongPassword menguji fungsi IsStrongPassword.
func TestIsStrongPassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		want     bool
	}{
		{"Strong password", "Password123!", true},
		{"Too short", "Pass1!", false},
		{"No uppercase", "password123!", false},
		{"No lowercase", "PASSWORD123!", false},
		{"No digit", "Password!!", false},
		{"No symbol", "Password123", false},
		{"Empty string", "", false},
		{"Just numbers", "12345678", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validator.IsStrongPassword(tt.password); got != tt.want {
				t.Errorf("IsStrongPassword(%q) = %t; want %t", tt.password, got, tt.want)
			}
		})
	}
}

// TestIsValidUUID menguji fungsi IsValidUUID.
func TestIsValidUUID(t *testing.T) {
	tests := []struct {
		name string
		uuid string
		want bool
	}{
		{"Valid UUID lowercase", "a1b2c3d4-e5f6-7890-1234-567890abcdef", true},
		{"Valid UUID uppercase", "A1B2C3D4-E5F6-7890-1234-567890ABCDEF", true},
		{"Valid UUID mixed case", "a1B2c3D4-e5F6-7890-1234-567890abCDef", true},
		{"Invalid UUID - too short", "a1b2c3d4-e5f6-7890-1234-567890abcde", false},
		{"Invalid UUID - too long", "a1b2c3d4-e5f6-7890-1234-567890abcdefg", false},
		{"Invalid UUID - invalid char", "g1b2c3d4-e5f6-7890-1234-567890abcdef", false},
		{"Invalid UUID - missing dash", "a1b2c3d4e5f6-7890-1234-567890abcdef", false},
		{"Empty string", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validator.IsValidUUID(tt.uuid); got != tt.want {
				t.Errorf("IsValidUUID(%q) = %t; want %t", tt.uuid, got, tt.want)
			}
		})
	}
}
