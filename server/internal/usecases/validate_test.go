package usecases

import (
	"strings"
	"testing"
)

func TestValidateUsername(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"too short", "ab", "too_short"},
		{"shortest", "abc", ""},
		{"longest", strings.Repeat("a", 30), ""},
		{"too long", strings.Repeat("a", 31), "too_long"},
		{"space", "jm k", "bad_characters"},
		{"symbol", "jmk!", "bad_characters"},
		{"accent", "jérôme", "bad_characters"},
		{"every allowed kind", "j.m-k_1", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkField(t, ValidateUsername(tc.in), "body.username", tc.want)
		})
	}
}

func TestValidateEmail(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"plain", "jm@example.com", ""},
		{"not an address", "not-an-email", "invalid"},
		{"display name", `"JM" <jm@example.com>`, "invalid"},
		{"angle brackets", "<jm@example.com>", "invalid"},
		{"two addresses", "a@example.com, b@example.com", "invalid"},
		{"empty", "", "invalid"},
		{"too long", strings.Repeat("a", 243) + "@example.com", "too_long"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkField(t, ValidateEmail(tc.in), "body.email", tc.want)
		})
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct{ name, password, username, email, want string }{
		{"11 characters", "abcdefghijk", "jmk", "jm@example.com", "too_short"},
		{"12 characters", "zq8Xv2mN4pLt", "jmk", "jm@example.com", ""},
		{"129 characters", strings.Repeat("a", 129), "jmk", "jm@example.com", "too_long"},
		{"128 characters", strings.Repeat("ab", 64), "jmk", "jm@example.com", ""},
		{"12 emoji count as 12", strings.Repeat("🔑", 12), "jmk", "jm@example.com", ""},
		{"11 emoji are too short", strings.Repeat("🔑", 11), "jmk", "jm@example.com", "too_short"},
		{"contains the username", "myjmkpassword1", "JMK", "jm@example.com", "contains_username"},
		{"contains the email", "xJM@Example.com1", "zed", "jm@example.com", "contains_email"},
		{"common", "Password1234", "jmk", "jm@example.com", "too_common"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			checkField(t, ValidatePassword(tc.password, tc.username, tc.email), "body.password", tc.want)
		})
	}
}

// checkField checks got is nil when want is empty, otherwise the reason want at location.
func checkField(t *testing.T, got *FieldError, location, want string) {
	t.Helper()
	if want == "" {
		if got != nil {
			t.Fatalf("got %+v, want no error", got)
		}
		return
	}
	if got == nil || got.Location != location || got.Message != want {
		t.Fatalf("got %+v, want %s at %s", got, want, location)
	}
}
