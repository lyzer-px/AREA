package handlers

import (
	"context"
	"crypto/subtle"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/lyzer-px/AREA/server/internal/handlers/middleware"
	"github.com/lyzer-px/AREA/server/internal/oauth"
	"github.com/lyzer-px/AREA/server/internal/usecases"
)

// GoogleSignIn is what the Google routes need from usecases.GoogleSignIn. Nil in Deps when GOOGLE_CLIENT_ID and
// GOOGLE_CLIENT_SECRET are empty.
type GoogleSignIn interface {
	Begin() (authURL string, st oauth.FlowState)
	WithGoogle(ctx context.Context, code, verifier, nonce string) (*usecases.Session, string, error)
}

// redirectOutput is a 302 with its cookies.
type redirectOutput struct {
	Status    int
	Location  string   `header:"Location"`
	SetCookie []string `header:"Set-Cookie"`
}

type googleCallbackInput struct {
	Code   string `query:"code" maxLength:"2048" doc:"Google's one-time code"`
	State  string `query:"state" maxLength:"256" doc:"Must equal the state of the area_oauth cookie"`
	Error  string `query:"error" maxLength:"256" doc:"Google's error, such as access_denied when the visitor cancels"`
	Cookie string `cookie:"area_oauth" doc:"The flow's cookie, set by GET /auth/google"`
}

// registerGoogle adds GET /auth/google and GET /auth/google/callback (UC-A4), for the web client.
func registerGoogle(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID:   "sign-in-google",
		Method:        http.MethodGet,
		Path:          "/auth/google",
		Summary:       "Sign in with Google",
		Description:   "Opened as a page, not called: sends the browser to Google, with the flow in the `area_oauth` cookie for 10 minutes. `google_unavailable` (503): Google sign-in is not set up on this server. Needs no session.",
		Tags:          []string{"Sessions"},
		DefaultStatus: http.StatusFound,
		Errors:        []int{http.StatusServiceUnavailable},
	}, func(ctx context.Context, _ *struct{}) (*redirectOutput, error) {
		if deps.Google == nil {
			return nil, middleware.ToHTTPError(ctx, usecases.NotConfigured("google_unavailable"))
		}
		authURL, st := deps.Google.Begin()
		c, err := oauth.Seal(deps.CookieKey, st, time.Now())
		if err != nil {
			return nil, middleware.ToHTTPError(ctx, err)
		}
		return &redirectOutput{Status: http.StatusFound, Location: authURL, SetCookie: []string{c.String()}}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "sign-in-google-callback",
		Method:      http.MethodGet,
		Path:        "/auth/google/callback",
		Summary:     "Google's return",
		Description: "Where Google sends the browser back. Signs in, sets the `area_session` cookie, then redirects to the web client. " +
			"On any refusal, redirects to the web client's `/sign-in?error=<code>`, with `google_cancelled`, `google_failed`, " +
			"`google_email_unverified`, `account_unavailable` or `google_unavailable`. Always expires `area_oauth`. Needs no session.",
		Tags:          []string{"Sessions"},
		DefaultStatus: http.StatusFound,
	}, func(ctx context.Context, in *googleCallbackInput) (*redirectOutput, error) {
		out := &redirectOutput{Status: http.StatusFound, SetCookie: []string{oauth.Cleared().String()}}
		code := googleCallback(ctx, deps, in, out)
		out.Location = deps.Config.PublicURL + "/"
		if code != "" {
			out.Location = deps.Config.PublicURL + "/sign-in?error=" + url.QueryEscape(code)
		}
		return out, nil
	})
}

// googleCallback checks the callback in the order of 3.7 (C1 to C3), then signs in. It adds the session cookie to
// out, or returns the error code for the sign-in page.
func googleCallback(ctx context.Context, deps Deps, in *googleCallbackInput, out *redirectOutput) string {
	if deps.Google == nil {
		return "google_unavailable"
	}
	st, err := oauth.Open(deps.CookieKey, in.Cookie, time.Now())
	switch {
	case err != nil, st.Flow != oauth.FlowSignIn, st.Client != "web": // C1
		return "google_failed"
	case subtle.ConstantTimeCompare([]byte(in.State), []byte(st.State)) != 1: // C2
		return "google_failed"
	case in.Error == "access_denied": // C3, 3a
		return "google_cancelled"
	case in.Error != "", in.Code == "":
		return "google_failed"
	}
	s, token, err := deps.Google.WithGoogle(ctx, in.Code, st.Verifier, st.Nonce)
	if err != nil {
		var ue *usecases.Error
		if errors.As(err, &ue) && ue.Kind == usecases.KindForbidden {
			return ue.Code
		}
		slog.WarnContext(ctx, "google sign-in failed", "request_id", middleware.RequestIDFrom(ctx), "error", err)
		return "google_failed"
	}
	out.SetCookie = append(out.SetCookie, sessionCookie(token, s.ExpiresAt))
	return ""
}
