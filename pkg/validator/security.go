package validator

import (
	"html"
	"regexp"
	"strings"
)

func (pkg *Validator) SanitizeSQLInput(input string) string {
	var sqlCommentRegex = regexp.MustCompile(`(--[^\r\n]*)|(/\*[^*]*\*/)`)

	input = sqlCommentRegex.ReplaceAllString(input, "")

	input = strings.ReplaceAll(input, "'", "''")
	input = strings.ReplaceAll(input, ";", "")

	input = strings.Join(strings.Fields(input), " ")
	return input
}

func (pkg *Validator) EscapeHTML(input string) string {
	return html.EscapeString(input)
}

func (pkg *Validator) RemoveScriptTags(input string) string {
	re := regexp.MustCompile(`(?i)<script[^>]*?>.*?</script>`)
	return re.ReplaceAllString(input, "")
}

func (pkg *Validator) IsValidEmail(email string) bool {
	trimmedEmail := strings.TrimSpace(email)

	basicEmailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !basicEmailRegex.MatchString(trimmedEmail) {
		return false
	}

	parts := strings.Split(trimmedEmail, "@")
	if len(parts) != 2 {
		return false
	}
	localPart := parts[0]
	domainPart := parts[1]

	if strings.Contains(localPart, "..") {
		return false
	}

	if strings.HasPrefix(localPart, ".") || strings.HasSuffix(localPart, ".") {
		return false
	}

	if strings.Contains(domainPart, "..") {
		return false
	}

	if strings.HasPrefix(domainPart, ".") || strings.HasSuffix(domainPart, ".") {
		return false
	}

	return true
}

func (pkg *Validator) IsStrongPassword(password string) bool {
	if len(password) < 8 {
		return false
	}
	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
	hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
	hasDigit := regexp.MustCompile(`[0-9]`).MatchString(password)
	hasSymbol := regexp.MustCompile(`[!@#$%^&*()_+{}\[\]:;<>,.?~\\-]`).MatchString(password)

	return hasUpper && hasLower && hasDigit && hasSymbol
}

func (pkg *Validator) IsValidUUID(uuid string) bool {
	uuidRegex := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	return uuidRegex.MatchString(strings.ToLower(uuid))
}
