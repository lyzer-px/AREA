package oauth

import (
	"bytes"
	"encoding/base64"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

var (
	key   = bytes.Repeat([]byte{1}, 32)
	other = bytes.Repeat([]byte{2}, 32)
	t0    = time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
)

func sealed(t *testing.T) (string, FlowState) {
	t.Helper()
	st := FlowState{State: RandomString(32), Verifier: "verifier-secret", Nonce: "nonce-secret", Flow: FlowSignIn, UserID: uuid.New(), Client: "web"}
	c, err := Seal(key, st, t0)
	if err != nil {
		t.Fatal(err)
	}
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.Path != "/" || c.MaxAge != 600 || c.Name != CookieName {
		t.Errorf("cookie attributes = %+v", c)
	}
	st.ExpiresAt = t0.Add(CookieTTL)
	return c.Value, st
}

// Case 1: round trip, and every refusal.
func TestCookie(t *testing.T) {
	value, want := sealed(t)
	got, err := Open(key, value, t0.Add(9*time.Minute))
	if err != nil || got != want {
		t.Fatalf("Open() = %+v, %v, want %+v", got, err, want)
	}

	raw, _ := base64.RawURLEncoding.DecodeString(value)
	raw[len(raw)/2] ^= 1
	changed := base64.RawURLEncoding.EncodeToString(raw)

	for name, open := range map[string]func() (FlowState, error){
		"a changed byte":   func() (FlowState, error) { return Open(key, changed, t0) },
		"11 minutes later": func() (FlowState, error) { return Open(key, value, t0.Add(11*time.Minute)) },
		"another key":      func() (FlowState, error) { return Open(other, value, t0) },
		"not base64":       func() (FlowState, error) { return Open(key, "%%%", t0) },
		"empty":            func() (FlowState, error) { return Open(key, "", t0) },
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := open(); !errors.Is(err, ErrBadCookie) {
				t.Errorf("error = %v, want ErrBadCookie", err)
			}
		})
	}
}

// The browser cannot read what the cookie carries.
func TestCookieIsUnreadable(t *testing.T) {
	value, st := sealed(t)
	raw, _ := base64.RawURLEncoding.DecodeString(value)
	for _, secret := range []string{st.State, st.Verifier, st.Nonce, "signin"} {
		if strings.Contains(value, secret) || bytes.Contains(raw, []byte(secret)) {
			t.Errorf("the cookie shows %q", secret)
		}
	}
}

func TestCleared(t *testing.T) {
	if c := Cleared(); c.MaxAge != -1 || c.Value != "" || c.Name != CookieName {
		t.Errorf("cleared cookie = %+v", c)
	}
}
