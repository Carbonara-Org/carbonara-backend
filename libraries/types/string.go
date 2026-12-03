package types

import (
	"crypto/rand"
	"encoding/base64"
	"html"
	"math/big"
	"regexp"
	"strings"
	"unicode"
)

// Slugify converts a string to a URL-friendly slug
func Slugify(s string) string {
	s = strings.ToLower(s)
	s = regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	return s
}

// ToSnakeCase converts a string to snake_case
func ToSnakeCase(s string) string {
	var result []rune
	lastWasUnderscore := false

	for i, r := range s {
		if unicode.IsUpper(r) {
			if i > 0 && !lastWasUnderscore && (unicode.IsLower(rune(s[i-1])) || (i < len(s)-1 && unicode.IsLower(rune(s[i+1])))) {
				result = append(result, '_')
				lastWasUnderscore = true
			}
			result = append(result, unicode.ToLower(r))
			lastWasUnderscore = false
		} else if r == ' ' || r == '-' {
			if !lastWasUnderscore && len(result) > 0 {
				result = append(result, '_')
				lastWasUnderscore = true
			}
		} else {
			result = append(result, r)
			lastWasUnderscore = r == '_'
		}
	}
	return string(result)
}

// ToCamelCase converts a string to camelCase
func ToCamelCase(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}

	words := regexp.MustCompile(`[_\-\s]+`).Split(s, -1)
	var result []rune

	for i, word := range words {
		if word == "" {
			continue
		}
		runes := []rune(word)
		if i == 0 {
			result = append(result, unicode.ToLower(runes[0]))
		} else {
			result = append(result, unicode.ToUpper(runes[0]))
		}
		if len(runes) > 1 {
			result = append(result, []rune(strings.ToLower(string(runes[1:])))...)
		}
	}
	return string(result)
}

// ToPascalCase converts a string to PascalCase
func ToPascalCase(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}

	words := regexp.MustCompile(`[_\-\s]+`).Split(s, -1)
	var result []rune

	for _, word := range words {
		if word == "" {
			continue
		}
		runes := []rune(word)
		result = append(result, unicode.ToUpper(runes[0]))
		if len(runes) > 1 {
			result = append(result, []rune(strings.ToLower(string(runes[1:])))...)
		}
	}
	return string(result)
}

// ToKebabCase converts a string to kebab-case
func ToKebabCase(s string) string {
	s = ToSnakeCase(s)
	return strings.ReplaceAll(s, "_", "-")
}

// Truncate truncates a string to a specified length and appends suffix if truncated
func Truncate(s string, length int, suffix string) string {
	if length <= 0 {
		return ""
	}

	runes := []rune(s)
	if len(runes) <= length {
		return s
	}

	return string(runes[:length]) + suffix
}

// TruncateWords truncates a string to a specified number of words
func TruncateWords(s string, count int, suffix string) string {
	if count <= 0 {
		return ""
	}

	words := strings.Fields(s)
	if len(words) <= count {
		return s
	}

	return strings.Join(words[:count], " ") + suffix
}

// FirstN returns the first n characters of a string
func FirstN(s string, n int) string {
	if n <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n])
}

// LastN returns the last n characters of a string
func LastN(s string, n int) string {
	if n <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[len(runes)-n:])
}

// MaskEmail masks an email address for privacy
func MaskEmail(email string) string {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return email
	}

	username := parts[0]
	domain := parts[1]
	runes := []rune(username)

	if len(runes) <= 2 {
		return strings.Repeat("*", len(runes)) + "@" + domain
	}

	visible := 2
	masked := strings.Repeat("*", len(runes)-visible)
	return string(runes[:visible]) + masked + "@" + domain
}

// MaskPhone masks a phone number for privacy
func MaskPhone(phone string) string {
	// Remove non-digit characters
	digits := regexp.MustCompile(`\D`).ReplaceAllString(phone, "")

	if len(digits) <= 4 {
		return digits
	}

	// Show last 4 digits
	visible := 4
	masked := strings.Repeat("*", len(digits)-visible)
	return masked + digits[len(digits)-visible:]
}

// MaskCreditCard masks a credit card number for privacy
func MaskCreditCard(card string) string {
	// Remove non-digit characters
	digits := regexp.MustCompile(`\D`).ReplaceAllString(card, "")

	if len(digits) <= 4 {
		return digits
	}

	// Show last 4 digits
	visible := 4
	masked := strings.Repeat("*", len(digits)-visible)
	return masked + digits[len(digits)-visible:]
}

// MaskString masks a string leaving first and last n characters visible
func MaskString(s string, visibleStart, visibleEnd int, maskChar rune) string {
	runes := []rune(s)
	length := len(runes)

	if length <= visibleStart+visibleEnd {
		return s
	}

	result := make([]rune, length)
	copy(result[:visibleStart], runes[:visibleStart])

	for i := visibleStart; i < length-visibleEnd; i++ {
		result[i] = maskChar
	}

	copy(result[length-visibleEnd:], runes[length-visibleEnd:])
	return string(result)
}

// IsEmpty checks if a string is empty or contains only whitespace
func IsEmpty(s string) bool {
	return strings.TrimSpace(s) == ""
}

// ContainsIgnoreCase checks if a string contains a substring (case-insensitive)
func ContainsIgnoreCase(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}

// IsNumeric checks if a string contains only numeric characters
func IsNumeric(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

// IsAlpha checks if a string contains only alphabetic characters
func IsAlpha(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !unicode.IsLetter(r) {
			return false
		}
	}
	return true
}

// IsAlphanumeric checks if a string contains only alphanumeric characters
func IsAlphanumeric(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

// RandomString generates a random string of specified length using crypto/rand
func RandomString(length int) (string, error) {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	return randomStringFromCharset(length, charset)
}

// RandomAlpha generates a random alphabetic string of specified length
func RandomAlpha(length int) (string, error) {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	return randomStringFromCharset(length, charset)
}

// RandomNumeric generates a random numeric string of specified length
func RandomNumeric(length int) (string, error) {
	const charset = "0123456789"
	return randomStringFromCharset(length, charset)
}

// randomStringFromCharset generates a random string from a given charset
func randomStringFromCharset(length int, charset string) (string, error) {
	if length <= 0 {
		return "", nil
	}

	result := make([]byte, length)
	charsetLen := big.NewInt(int64(len(charset)))

	for i := 0; i < length; i++ {
		num, err := rand.Int(rand.Reader, charsetLen)
		if err != nil {
			return "", err
		}
		result[i] = charset[num.Int64()]
	}

	return string(result), nil
}

// RemoveSpaces removes all whitespace from a string
func RemoveSpaces(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, s)
}

// RemoveNonAlphanumeric removes all non-alphanumeric characters from a string
func RemoveNonAlphanumeric(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return -1
	}, s)
}

// EscapeHTML escapes HTML special characters in a string
func EscapeHTML(s string) string {
	return html.EscapeString(s)
}

// StripTags removes HTML/XML tags from a string
func StripTags(s string) string {
	// Remove HTML tags
	re := regexp.MustCompile(`<[^>]*>`)
	return re.ReplaceAllString(s, "")
}

// Base64Encode encodes a string to base64
func Base64Encode(s string) string {
	return base64.StdEncoding.EncodeToString([]byte(s))
}

// Base64Decode decodes a base64 string
func Base64Decode(s string) (string, error) {
	decoded, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return "", err
	}
	return string(decoded), nil
}
