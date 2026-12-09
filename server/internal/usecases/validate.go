package usecases

import (
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/lyzer-px/AREA/server/internal/auth"
)

// The input rules of UC-A1 (RG1, RG3). Message is a reason code, which the clients translate.
const (
	usernameMin, usernameMax = 3, 30
	passwordMin, passwordMax = 12, 128 // Unicode characters
	emailMax                 = 254
)

// ValidateUsername checks the username rules: 3 to 30 characters, only A-Z a-z 0-9 _ . and -.
// Reasons: too_short, too_long, bad_characters.
func ValidateUsername(s string) *FieldError {
	reason := ""
	switch n := utf8.RuneCountInString(s); {
	case n < usernameMin:
		reason = "too_short"
	case n > usernameMax:
		reason = "too_long"
	case strings.IndexFunc(s, func(r rune) bool { return !isUsernameChar(r) }) >= 0:
		reason = "bad_characters"
	}
	return fieldError("body.username", reason)
}

func isUsernameChar(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '.' || r == '-'
}

// ValidateEmail checks s is a plain address, with no display name, of at most 254 characters.
// The caller trims it first. Reasons: too_long, invalid.
func ValidateEmail(s string) *FieldError {
	reason := ""
	if len(s) > emailMax {
		reason = "too_long"
	} else if a, err := mail.ParseAddress(s); err != nil || a.Name != "" || a.Address != s {
		reason = "invalid"
	}
	return fieldError("body.email", reason)
}

// ValidatePassword checks the password rules, before any hashing: 12 to 128 Unicode characters, neither the
// username nor the email inside, without regard to case, and not a common password.
// Reasons: too_short, too_long, contains_username, contains_email, too_common.
func ValidatePassword(password, username, email string) *FieldError {
	lower := strings.ToLower(password)
	reason := ""
	switch n := utf8.RuneCountInString(password); {
	case n < passwordMin:
		reason = "too_short"
	case n > passwordMax:
		reason = "too_long"
	case username != "" && strings.Contains(lower, strings.ToLower(username)):
		reason = "contains_username"
	case email != "" && strings.Contains(lower, strings.ToLower(email)):
		reason = "contains_email"
	case auth.IsCommonPassword(password):
		reason = "too_common"
	}
	return fieldError("body.password", reason)
}

func fieldError(location, reason string) *FieldError {
	if reason == "" {
		return nil
	}
	return &FieldError{Location: location, Message: reason}
}
