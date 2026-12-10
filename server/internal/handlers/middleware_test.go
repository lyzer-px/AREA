package handlers

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/config"
	"github.com/lyzer-px/AREA/server/internal/handlers/middleware"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/usecases"
)

const webURL = "http://web.test"

// tokenSignIn knows two sessions: one of a user, one of an admin.
type tokenSignIn struct{ stubSignIn }

var (
	userSession  = uuid.New()
	adminSession = uuid.New()
)

func (*tokenSignIn) Lookup(_ context.Context, token string) (*models.User, uuid.UUID, error) {
	switch token {
	case "user-token":
		return &models.User{Username: "jmk", Role: models.RoleUser}, userSession, nil
	case "admin-token":
		return &models.User{Username: "root", Role: models.RoleAdmin}, adminSession, nil
	}
	return nil, uuid.Nil, usecases.Unauthenticated("not_signed_in")
}

type meOutput struct {
	Body struct {
		Username string    `json:"username"`
		Session  uuid.UUID `json:"session"`
	}
}

// middlewareRouter is the real router, with test-only routes: a signed-in GET and POST, and an admin GET.
func middlewareRouter() http.Handler {
	deps := Deps{Config: &config.Config{Version: testVersion, PublicURL: webURL}, Log: slog.New(slog.DiscardHandler), SignIn: &tokenSignIn{},
		Ping: func(context.Context) error { return nil }}
	router, api := newAPI(deps)
	me := func(ctx context.Context, _ *struct{}) (*meOutput, error) {
		out := &meOutput{}
		out.Body.Username, out.Body.Session = middleware.User(ctx).Username, middleware.SessionID(ctx)
		return out, nil
	}
	huma.Register(api, huma.Operation{OperationID: "test-me", Method: http.MethodGet, Path: "/test/me", Security: SignedIn}, me)
	huma.Register(api, huma.Operation{OperationID: "test-me-post", Method: http.MethodPost, Path: "/test/me", Security: SignedIn}, me)
	huma.Register(api, huma.Operation{OperationID: "test-admin", Method: http.MethodGet, Path: "/test/admin", Security: AdminOnly}, me)
	RegisterAll(api, deps)
	return router
}

func TestSessionMiddleware(t *testing.T) {
	cookie := map[string]string{"Cookie": "area_session=user-token"}
	with := func(base map[string]string, k, v string) map[string]string {
		h := map[string]string{k: v}
		for bk, bv := range base {
			h[bk] = bv
		}
		return h
	}
	tests := []struct {
		name         string
		method, path string
		headers      map[string]string
		status       int
		code         string // problem code; empty: the handler ran
		username     string
	}{
		{name: "1. public route, no token", method: http.MethodGet, path: "/health", status: http.StatusOK},
		{name: "2. signed-in route, no token", method: http.MethodGet, path: "/test/me", status: http.StatusUnauthorized, code: "not_signed_in"},
		{name: "2. unknown token", method: http.MethodGet, path: "/test/me", headers: map[string]string{"Authorization": "Bearer nope"},
			status: http.StatusUnauthorized, code: "not_signed_in"},
		{name: "3. valid bearer", method: http.MethodGet, path: "/test/me", headers: map[string]string{"Authorization": "Bearer user-token"},
			status: http.StatusOK, username: "jmk"},
		{name: "4. cookie on GET, no Origin", method: http.MethodGet, path: "/test/me", headers: cookie, status: http.StatusOK, username: "jmk"},
		{name: "5. cookie on POST from the web client", method: http.MethodPost, path: "/test/me", headers: with(cookie, "Origin", webURL),
			status: http.StatusOK, username: "jmk"},
		{name: "5. cookie on POST from another site", method: http.MethodPost, path: "/test/me", headers: with(cookie, "Origin", "https://evil.example"),
			status: http.StatusForbidden, code: "cross_site_request"},
		{name: "5. cookie on POST with no Origin", method: http.MethodPost, path: "/test/me", headers: cookie,
			status: http.StatusForbidden, code: "cross_site_request"},
		{name: "6. bearer on POST from another site", method: http.MethodPost, path: "/test/me",
			headers: map[string]string{"Authorization": "Bearer user-token", "Origin": "https://evil.example"}, status: http.StatusOK, username: "jmk"},
		{name: "7. bearer and cookie: the bearer wins", method: http.MethodGet, path: "/test/me",
			headers: map[string]string{"Authorization": "Bearer admin-token", "Cookie": "area_session=user-token"}, status: http.StatusOK, username: "root"},
		{name: "10. admin route as a user", method: http.MethodGet, path: "/test/admin", headers: map[string]string{"Authorization": "Bearer user-token"},
			status: http.StatusForbidden, code: "admin_only"},
		{name: "10. admin route as an admin", method: http.MethodGet, path: "/test/admin", headers: map[string]string{"Authorization": "Bearer admin-token"},
			status: http.StatusOK, username: "root"},
	}
	h := middlewareRouter()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			for k, v := range tc.headers {
				req.Header.Set(k, v)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			var body struct{ Code, Username string }
			_ = json.Unmarshal(rec.Body.Bytes(), &body)
			if rec.Code != tc.status || body.Code != tc.code || body.Username != tc.username {
				t.Fatalf("status %d, body %s; want %d, code %q, username %q", rec.Code, rec.Body, tc.status, tc.code, tc.username)
			}
			if tc.code != "" && rec.Header().Get("Content-Type") != "application/problem+json" {
				t.Errorf("Content-Type %q", rec.Header().Get("Content-Type"))
			}
		})
	}
}

func TestUserOnAPublicRoutePanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("middleware.User did not panic without a session")
		}
	}()
	middleware.User(context.Background())
}

// Case 13: only the web client's origin is allowed, with credentials.
func TestCORS(t *testing.T) {
	h := middlewareRouter()
	tests := []struct {
		name, method, origin string
		preflight            bool
		status               int
		allowed              bool
	}{
		{name: "preflight from the web client", method: http.MethodOptions, origin: webURL, preflight: true, status: http.StatusNoContent, allowed: true},
		{name: "preflight from another site", method: http.MethodOptions, origin: "https://evil.example", preflight: true, status: http.StatusNoContent},
		{name: "request from the web client", method: http.MethodGet, origin: webURL, status: http.StatusOK, allowed: true},
		{name: "request from another site", method: http.MethodGet, origin: "https://evil.example", status: http.StatusOK},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/health", nil)
			req.Header.Set("Origin", tc.origin)
			if tc.preflight {
				req.Header.Set("Access-Control-Request-Method", http.MethodPost)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			allowOrigin, credentials := rec.Header().Get("Access-Control-Allow-Origin"), rec.Header().Get("Access-Control-Allow-Credentials")
			if rec.Code != tc.status {
				t.Fatalf("status %d, want %d", rec.Code, tc.status)
			}
			if tc.allowed != (allowOrigin == webURL && credentials == "true") || (!tc.allowed && allowOrigin != "") {
				t.Errorf("Allow-Origin %q, Allow-Credentials %q", allowOrigin, credentials)
			}
			if expose := rec.Header().Get("Access-Control-Expose-Headers"); (expose == "Retry-After") != tc.allowed {
				t.Errorf("Expose-Headers %q", expose)
			}
			if tc.preflight && tc.allowed && rec.Header().Get("Access-Control-Allow-Headers") != "Content-Type, Authorization" {
				t.Errorf("Allow-Headers %q", rec.Header().Get("Access-Control-Allow-Headers"))
			}
		})
	}
}
