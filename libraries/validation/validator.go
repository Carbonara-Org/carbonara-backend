package validation

import (
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// PasswordOptions defines options for password validation
type PasswordOptions struct {
	MinLength      int
	RequireUpper   bool
	RequireLower   bool
	RequireNumber  bool
	RequireSpecial bool
}

// DefaultPasswordOptions returns default password validation options
func DefaultPasswordOptions() PasswordOptions {
	return PasswordOptions{
		MinLength:      8,
		RequireUpper:   true,
		RequireLower:   true,
		RequireNumber:  true,
		RequireSpecial: true,
	}
}

// IsValidEmail checks if a string is a valid email address
func IsValidEmail(email string) bool {
	if email == "" {
		return false
	}

	// RFC 5322 compliant email regex (simplified)
	pattern := `^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`
	matched, _ := regexp.MatchString(pattern, email)
	return matched
}

// IsValidPhoneNumber checks if a string is a valid Indonesian phone number
func IsValidPhoneNumber(phone string) bool {
	// Remove all non-digit characters
	digits := regexp.MustCompile(`\D`).ReplaceAllString(phone, "")

	// Indonesian phone numbers:
	// - Start with 08 (10-13 digits) or +628/628 (11-14 digits)
	// - Mobile: 08xx-xxxx-xxxx (10-13 digits)
	if len(digits) < 10 || len(digits) > 14 {
		return false
	}

	// Check if starts with 08 or 628
	return strings.HasPrefix(digits, "08") || strings.HasPrefix(digits, "628")
}

// IsValidURL checks if a string is a valid URL
func IsValidURL(s string) bool {
	if s == "" {
		return false
	}

	u, err := url.Parse(s)
	if err != nil {
		return false
	}

	// Must have a scheme and host
	return u.Scheme != "" && u.Host != ""
}

// IsValidDomain checks if a string is a valid domain name
func IsValidDomain(domain string) bool {
	if domain == "" || len(domain) > 253 {
		return false
	}

	// Domain name regex
	pattern := `^([a-zA-Z0-9]([a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?\.)+[a-zA-Z]{2,}$`
	matched, _ := regexp.MatchString(pattern, domain)
	return matched
}

// IsValidUUID checks if a string is a valid UUID (v4)
func IsValidUUID(s string) bool {
	pattern := `^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`
	matched, _ := regexp.MatchString(pattern, s)
	return matched
}

// IsValidULID checks if a string is a valid ULID
func IsValidULID(s string) bool {
	if len(s) != 26 {
		return false
	}

	// ULID uses Crockford's Base32 alphabet
	pattern := `^[0-7][0-9A-HJKMNP-TV-Z]{25}$`
	matched, _ := regexp.MatchString(pattern, s)
	return matched
}

// IsValidNIK checks if a string is a valid Indonesian NIK (16 digits)
func IsValidNIK(nik string) bool {
	// Remove any non-digit characters
	digits := regexp.MustCompile(`\D`).ReplaceAllString(nik, "")

	// NIK must be exactly 16 digits
	if len(digits) != 16 {
		return false
	}

	// Basic validation: check if province code is valid (01-91)
	provinceCode := digits[:2]
	code, err := strconv.Atoi(provinceCode)
	if err != nil || code < 1 || code > 91 {
		return false
	}

	return true
}

// IsValidNPWP checks if a string is a valid Indonesian NPWP
func IsValidNPWP(npwp string) bool {
	// Remove any non-digit characters
	digits := regexp.MustCompile(`\D`).ReplaceAllString(npwp, "")

	// NPWP must be exactly 15 digits
	return len(digits) == 15
}

// IsValidKTP is an alias for IsValidNIK (KTP and NIK are the same in Indonesia)
func IsValidKTP(ktp string) bool {
	return IsValidNIK(ktp)
}

// IsValidCreditCard validates a credit card number using the Luhn algorithm
func IsValidCreditCard(card string) bool {
	// Remove any non-digit characters
	digits := regexp.MustCompile(`\D`).ReplaceAllString(card, "")

	// Credit card must be 13-19 digits
	if len(digits) < 13 || len(digits) > 19 {
		return false
	}

	return luhnCheck(digits)
}

// luhnCheck implements the Luhn algorithm for credit card validation
func luhnCheck(number string) bool {
	var sum int
	var alternate bool

	// Process digits from right to left
	for i := len(number) - 1; i >= 0; i-- {
		digit := int(number[i] - '0')

		if alternate {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}

		sum += digit
		alternate = !alternate
	}

	return sum%10 == 0
}

// IsValidBankAccount checks if a string is a valid bank account number
// (Basic validation: 10-16 digits)
func IsValidBankAccount(account string) bool {
	// Remove any non-digit characters
	digits := regexp.MustCompile(`\D`).ReplaceAllString(account, "")

	// Bank account typically 10-16 digits
	return len(digits) >= 10 && len(digits) <= 16
}

// IsValidIBAN validates an IBAN using the mod97 algorithm
func IsValidIBAN(iban string) bool {
	// Remove spaces and convert to uppercase
	iban = strings.ReplaceAll(strings.ToUpper(iban), " ", "")

	// IBAN must be 15-34 characters
	if len(iban) < 15 || len(iban) > 34 {
		return false
	}

	// Must start with 2 letters (country code) followed by 2 digits (check digits)
	if !unicode.IsLetter(rune(iban[0])) || !unicode.IsLetter(rune(iban[1])) {
		return false
	}
	if !unicode.IsDigit(rune(iban[2])) || !unicode.IsDigit(rune(iban[3])) {
		return false
	}

	// Move first 4 characters to the end
	rearranged := iban[4:] + iban[:4]

	// Replace letters with numbers (A=10, B=11, ..., Z=35)
	var numStr string
	for _, ch := range rearranged {
		if unicode.IsLetter(ch) {
			numStr += strconv.Itoa(int(ch) - 'A' + 10)
		} else {
			numStr += string(ch)
		}
	}

	// Calculate mod 97
	return mod97(numStr) == 1
}

// mod97 calculates the modulo 97 of a large number represented as a string
func mod97(numStr string) int {
	remainder := 0
	for _, ch := range numStr {
		digit := int(ch - '0')
		remainder = (remainder*10 + digit) % 97
	}
	return remainder
}

// ValidatePassword validates a password against the given options
func ValidatePassword(password string, opts PasswordOptions) bool {
	if len(password) < opts.MinLength {
		return false
	}

	hasUpper := false
	hasLower := false
	hasNumber := false
	hasSpecial := false

	for _, ch := range password {
		switch {
		case unicode.IsUpper(ch):
			hasUpper = true
		case unicode.IsLower(ch):
			hasLower = true
		case unicode.IsDigit(ch):
			hasNumber = true
		case unicode.IsPunct(ch) || unicode.IsSymbol(ch):
			hasSpecial = true
		}
	}

	if opts.RequireUpper && !hasUpper {
		return false
	}
	if opts.RequireLower && !hasLower {
		return false
	}
	if opts.RequireNumber && !hasNumber {
		return false
	}
	if opts.RequireSpecial && !hasSpecial {
		return false
	}

	return true
}

// IsValidJSON checks if a string is valid JSON
func IsValidJSON(s string) bool {
	var js interface{}
	return json.Unmarshal([]byte(s), &js) == nil
}

// IsValidXML checks if a string is valid XML
func IsValidXML(s string) bool {
	return xml.Unmarshal([]byte(s), new(interface{})) == nil
}

// IsValidBase64 checks if a string is valid base64
func IsValidBase64(s string) bool {
	_, err := base64.StdEncoding.DecodeString(s)
	return err == nil
}

// IsValidDate checks if a string is a valid date in the given format
func IsValidDate(s string, layout string) bool {
	_, err := time.Parse(layout, s)
	return err == nil
}

// IsValidDateISO checks if a string is a valid ISO 8601 date
func IsValidDateISO(s string) bool {
	layouts := []string{
		time.RFC3339,
		"2006-01-02T15:04:05Z07:00",
		"2006-01-02T15:04:05",
		"2006-01-02",
	}

	for _, layout := range layouts {
		if _, err := time.Parse(layout, s); err == nil {
			return true
		}
	}

	return false
}

// IsFutureDate checks if a date string represents a future date
func IsFutureDate(s string, layout string) bool {
	t, err := time.Parse(layout, s)
	if err != nil {
		return false
	}
	return t.After(time.Now())
}

// IsPastDate checks if a date string represents a past date
func IsPastDate(s string, layout string) bool {
	t, err := time.Parse(layout, s)
	if err != nil {
		return false
	}
	return t.Before(time.Now())
}
