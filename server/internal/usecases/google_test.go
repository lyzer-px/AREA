package usecases

import (
	"strings"
	"testing"
)

// Cases 5 and 13: the username of an account created with Google.
func TestUsernameFromEmail(t *testing.T) {
	long := strings.Repeat("a", 40)
	tests := []struct {
		email string
		taken []string
		want  string
	}{
		{"jmk@x.com", nil, "jmk"},
		{"j m!k@x.com", nil, "jmk"},
		{"jean.marc+area@gmail.com", nil, "jean.marc"},
		{long + "@x.com", nil, long[:30]},
		{long + "@x.com", []string{long[:30]}, long[:29] + "2"},
		{"jmk@x.com", []string{"jmk"}, "jmk2"},
		{"jmk@x.com", []string{"JMK", "jmk2"}, "jmk3"},
		{"a@x.com", nil, "auser"},
		{"+tag@x.com", nil, "user"},
		{"élise@x.com", nil, "lise"},
	}
	for _, tc := range tests {
		t.Run(tc.email, func(t *testing.T) {
			got, err := usernameFromEmail(tc.email, func(name string) (bool, error) {
				for _, n := range tc.taken {
					if strings.EqualFold(n, name) {
						return true, nil
					}
				}
				return false, nil
			})
			if err != nil || got != tc.want {
				t.Fatalf("usernameFromEmail(%q) = %q, %v, want %q", tc.email, got, err, tc.want)
			}
			if ValidateUsername(got) != nil {
				t.Errorf("%q breaks the username rules", got)
			}
		})
	}
}
