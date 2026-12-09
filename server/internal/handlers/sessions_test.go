package handlers

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/config"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/usecases"
)

const testToken = "tok_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

// stubSignIn opens a session for anyone, or answers err.
type stubSignIn struct{ err error }

func (s *stubSignIn) WithPassword(context.Context, string, string) (*usecases.Session, string, error) {
	if s.err != nil {
		return nil, "", s.err
	}
	// pgx gives times in the server's zone: the API must still answer in UTC.
	created := time.Date(2026, 12, 9, 11, 0, 0, 0, time.FixedZone("CET", 3600))
	return &usecases.Session{
		Session: models.Session{ID: uuid.New(), CreatedAt: created, ExpiresAt: created.Add(models.SessionTTL)},
		User:    &models.User{ID: uuid.New(), Username: "jmk", Role: models.RoleUser, Language: models.LanguageEN},
	}, testToken, nil
}

func (s *stubSignIn) Lookup(context.Context, string) (*models.User, uuid.UUID, error) {
	return nil, uuid.Nil, usecases.Unauthenticated("not_signed_in")
}

func (s *stubSignIn) SignOut(context.Context, uuid.UUID) error { return nil }

func signInRouter(s *stubSignIn) http.Handler {
	return NewRouter(Deps{Config: &config.Config{Version: testVersion}, Log: slog.New(slog.DiscardHandler), SignIn: s})
}

// Case 12: the web client gets the cookie and no token in the body; the mobile app gets the token and no cookie.
func TestSignInClients(t *testing.T) {
	const creds = `"username":"jmk","password":"correct horse battery staple"`
	tests := []struct {
		name, body string
		mobile     bool
	}{
		{name: "client omitted", body: `{` + creds + `}`},
		{name: "web", body: `{` + creds + `,"client":"web"}`},
		{name: "mobile", body: `{` + creds + `,"client":"mobile"}`, mobile: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := send(signInRouter(&stubSignIn{}), http.MethodPost, "/sessions", tc.body)
			if rec.Code != http.StatusCreated {
				t.Fatalf("status %d, body %s", rec.Code, rec.Body)
			}
			var out struct {
				Session *struct {
					Token     string    `json:"token"`
					ExpiresAt time.Time `json:"expires_at"`
				} `json:"session"`
				User struct{ Username, Role, Language string }
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
				t.Fatal(err)
			}
			if out.User.Username != "jmk" || out.User.Role != "user" || out.User.Language != "en" {
				t.Errorf("user %+v", out.User)
			}
			if loc := rec.Header().Get("Location"); loc != "/sessions/current" {
				t.Errorf("Location %q, want /sessions/current", loc)
			}
			cookie := rec.Header().Get("Set-Cookie")
			if tc.mobile {
				if cookie != "" || out.Session == nil || out.Session.Token != testToken {
					t.Errorf("Set-Cookie %q, session %+v: want the token in the body only", cookie, out.Session)
				}
				if !strings.Contains(rec.Body.String(), `"expires_at":"2026-12-16T10:00:00Z"`) {
					t.Errorf("body %s: want expires_at in UTC", rec.Body)
				}
				return
			}
			if out.Session != nil || strings.Contains(rec.Body.String(), testToken) {
				t.Errorf("body %s: the web client must not get the token in the body", rec.Body)
			}
			for _, attr := range []string{"area_session=" + testToken, "Path=/", "Expires=Wed, 16 Dec 2026 10:00:00 GMT", "HttpOnly", "Secure", "SameSite=Lax"} {
				if !strings.Contains(cookie, attr) {
					t.Errorf("Set-Cookie %q lacks %s", cookie, attr)
				}
			}
		})
	}
}

func TestSignInErrors(t *testing.T) {
	const body = `{"username":"jmk","password":"correct horse battery staple"}`
	tests := []struct {
		name, body string
		err        error
		status     int
		code       string
		retryAfter string
	}{
		{name: "wrong credentials", body: body, err: usecases.Unauthenticated("wrong_credentials"), status: http.StatusUnauthorized, code: "wrong_credentials"},
		{name: "not confirmed", body: body, err: usecases.Forbidden("account_not_confirmed"), status: http.StatusForbidden, code: "account_not_confirmed"},
		{name: "locked", body: body, err: usecases.Limited("too_many_attempts", 899500*time.Millisecond),
			status: http.StatusTooManyRequests, code: "too_many_attempts", retryAfter: "900"},
		{name: "unknown client", body: `{"username":"jmk","password":"x","client":"desktop"}`, status: http.StatusUnprocessableEntity, code: "invalid_input"},
		{name: "username longer than any account's", body: `{"username":"` + strings.Repeat("a", 31) + `","password":"x"}`,
			status: http.StatusUnprocessableEntity, code: "invalid_input"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := send(signInRouter(&stubSignIn{err: tc.err}), http.MethodPost, "/sessions", tc.body)
			var p struct{ Code string }
			_ = json.Unmarshal(rec.Body.Bytes(), &p)
			if rec.Code != tc.status || p.Code != tc.code {
				t.Fatalf("status %d, body %s; want %d %s", rec.Code, rec.Body, tc.status, tc.code)
			}
			if got := rec.Header().Get("Retry-After"); got != tc.retryAfter {
				t.Errorf("Retry-After %q, want %q", got, tc.retryAfter)
			}
			if rec.Header().Get("Set-Cookie") != "" {
				t.Error("an error must not set a cookie")
			}
		})
	}
}
