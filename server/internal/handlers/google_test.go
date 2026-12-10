package handlers

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/config"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/oauth"
	"github.com/lyzer-px/AREA/server/internal/usecases"
)

var cookieKey = bytes.Repeat([]byte{3}, 32)

// fakeGoogle starts flows with a fixed state, and signs in, or answers err. It records whether WithGoogle ran.
type fakeGoogle struct {
	err    error
	called bool
	got    [3]string // code, verifier, nonce
}

func (f *fakeGoogle) Begin() (string, oauth.FlowState) {
	return "https://accounts.google.com/o/oauth2/v2/auth?state=the-state",
		oauth.FlowState{State: "the-state", Verifier: "the-verifier", Nonce: "the-nonce", Flow: oauth.FlowSignIn, Client: "web"}
}

func (f *fakeGoogle) WithGoogle(_ context.Context, code, verifier, nonce string) (*usecases.Session, string, error) {
	f.called, f.got = true, [3]string{code, verifier, nonce}
	if f.err != nil {
		return nil, "", f.err
	}
	return &usecases.Session{Session: models.Session{ID: uuid.New(), ExpiresAt: time.Now().Add(models.SessionTTL)},
		User: &models.User{Username: "jmk"}}, testToken, nil
}

func googleRouter(g GoogleSignIn) http.Handler {
	return NewRouter(Deps{Config: &config.Config{Version: testVersion, PublicURL: webURL}, Log: slog.New(slog.DiscardHandler),
		SignIn: &stubSignIn{}, Google: g, CookieKey: cookieKey})
}

// flowCookie is the cookie GET /auth/google sets.
func flowCookie(t *testing.T, h http.Handler) *http.Cookie {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/auth/google", nil))
	if rec.Code != http.StatusFound || !strings.HasPrefix(rec.Header().Get("Location"), "https://accounts.google.com/") {
		t.Fatalf("GET /auth/google = %d, Location %q", rec.Code, rec.Header().Get("Location"))
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == oauth.CookieName {
			return c
		}
	}
	t.Fatal("no area_oauth cookie")
	return nil
}

func callback(h http.Handler, query string, c *http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/auth/google/callback?"+query, nil)
	if c != nil {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func cookieNamed(rec *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func TestGoogleSignIn(t *testing.T) {
	g := &fakeGoogle{}
	h := googleRouter(g)
	rec := callback(h, "code=the-code&state=the-state", flowCookie(t, h))
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != webURL+"/" {
		t.Fatalf("callback = %d, Location %q", rec.Code, rec.Header().Get("Location"))
	}
	if g.got != [3]string{"the-code", "the-verifier", "the-nonce"} {
		t.Errorf("WithGoogle got %v, want the code and the cookie's verifier and nonce", g.got)
	}
	if s := cookieNamed(rec, "area_session"); s == nil || s.Value != testToken || !s.HttpOnly || !s.Secure {
		t.Errorf("session cookie = %+v", s)
	}
	if c := cookieNamed(rec, oauth.CookieName); c == nil || c.MaxAge >= 0 {
		t.Errorf("area_oauth = %+v, want it expired", c)
	}
}

// Case 2, and the refusals of the use case: back to the sign-in page with a code, no session.
func TestGoogleCallbackRefusals(t *testing.T) {
	h0 := googleRouter(&fakeGoogle{})
	good := flowCookie(t, h0)
	sealedOther, _ := oauth.Seal(bytes.Repeat([]byte{9}, 32), oauth.FlowState{State: "the-state", Flow: oauth.FlowSignIn, Client: "web"}, time.Now())
	link, _ := oauth.Seal(cookieKey, oauth.FlowState{State: "the-state", Flow: oauth.FlowLink, Client: "web"}, time.Now())

	tests := []struct {
		name, query string
		cookie      *http.Cookie
		useCaseErr  error
		code        string
		reachesUC   bool
	}{
		{"no cookie", "code=c&state=the-state", nil, nil, "google_failed", false},
		{"wrong state", "code=c&state=other", good, nil, "google_failed", false},
		{"cookie of another key", "code=c&state=the-state", sealedOther, nil, "google_failed", false},
		{"a link flow's cookie", "code=c&state=the-state", link, nil, "google_failed", false},
		{"consent refused (3a)", "error=access_denied&state=the-state", good, nil, "google_cancelled", false},
		{"another Google error", "error=server_error&state=the-state", good, nil, "google_failed", false},
		{"no code", "state=the-state", good, nil, "google_failed", false},
		{"6d", "code=c&state=the-state", good, usecases.Forbidden("google_email_unverified"), "google_email_unverified", true},
		{"7a", "code=c&state=the-state", good, usecases.Forbidden("account_unavailable"), "account_unavailable", true},
		{"token refused (5a)", "code=c&state=the-state", good, oauth.ErrBadIDToken, "google_failed", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := &fakeGoogle{err: tc.useCaseErr}
			rec := callback(googleRouter(g), tc.query, tc.cookie)
			want := webURL + "/sign-in?error=" + url.QueryEscape(tc.code)
			if rec.Code != http.StatusFound || rec.Header().Get("Location") != want {
				t.Fatalf("callback = %d, Location %q, want %s", rec.Code, rec.Header().Get("Location"), want)
			}
			if g.called != tc.reachesUC {
				t.Errorf("use case called = %v, want %v", g.called, tc.reachesUC)
			}
			if cookieNamed(rec, "area_session") != nil {
				t.Error("a session cookie was set")
			}
			if c := cookieNamed(rec, oauth.CookieName); c == nil || c.MaxAge >= 0 {
				t.Errorf("area_oauth = %+v, want it expired", c)
			}
		})
	}
}

// Case 12: not configured.
func TestGoogleNotConfigured(t *testing.T) {
	h := googleRouter(nil)
	checkProblem(t, send(h, http.MethodGet, "/auth/google", ""), http.StatusServiceUnavailable, "google_unavailable")
	rec := callback(h, "code=c&state=s", nil)
	if rec.Header().Get("Location") != webURL+"/sign-in?error=google_unavailable" {
		t.Errorf("callback Location = %q", rec.Header().Get("Location"))
	}
}
