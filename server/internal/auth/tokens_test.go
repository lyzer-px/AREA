package auth

import (
	"bytes"
	"regexp"
	"testing"
)

func TestNewToken(t *testing.T) {
	base64url := regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)
	a, hashA := NewToken()
	b, _ := NewToken()
	if !base64url.MatchString(a) {
		t.Errorf("token %q: want 43 base64url characters", a)
	}
	if a == b {
		t.Error("two tokens are equal")
	}
	if !bytes.Equal(HashToken(a), hashA) || len(hashA) != 32 {
		t.Errorf("HashToken(token) = %x, want the returned SHA-256 %x", HashToken(a), hashA)
	}
}
