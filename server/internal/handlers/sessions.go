package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/handlers/middleware"
	"github.com/lyzer-px/AREA/server/internal/usecases"
)

// SignIn is what the session routes and the session middleware need from usecases.SignIn.
type SignIn interface {
	middleware.SessionLookup
	WithPassword(ctx context.Context, login, password string) (*usecases.Session, string, error)
	SignOut(ctx context.Context, sessionID uuid.UUID) error
}

type signInInput struct {
	Body struct {
		Username string `json:"username" minLength:"1" maxLength:"254" example:"jmk" doc:"The username or the email of the account, without regard to case"`
		Password string `json:"password" example:"correct horse battery staple"`
		Client   string `json:"client,omitempty" enum:"web,mobile" default:"web" doc:"web: the token comes back in the area_session cookie only. mobile: in the body, to send as a bearer token"`
	}
}

// userOutput is what a client may know of the signed-in user (L6).
type userOutput struct {
	ID       uuid.UUID `json:"id"`
	Username string    `json:"username" example:"jmk"`
	Role     string    `json:"role" enum:"user,admin"`
	Language string    `json:"language" enum:"en,fr"`
}

type sessionOutput struct {
	Token     string    `json:"token" doc:"Send it as Authorization: Bearer <token>"`
	ExpiresAt time.Time `json:"expires_at" doc:"7 days after sign-in, never extended"`
}

type signInOutput struct {
	Location  string `header:"Location" doc:"/sessions/current, the session this request opened"`
	SetCookie string `header:"Set-Cookie" doc:"web only: area_session, HttpOnly, Secure, SameSite=Lax, expires with the session"`
	Body      struct {
		Session *sessionOutput `json:"session,omitempty" doc:"mobile only"`
		User    userOutput     `json:"user"`
	}
}

// registerSignIn adds POST /sessions (UC-A3).
func registerSignIn(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID:   "sign-in",
		Method:        http.MethodPost,
		Path:          "/sessions",
		Summary:       "Sign in with a password",
		Description:   "Opens a session for 7 days, never extended. A web client gets the token in the `area_session` cookie, a mobile client in the body. `wrong_credentials` (401) does not tell a wrong username or email from a wrong password. 5 failures in 15 minutes lock the account for 15 minutes, whichever of its username or email was typed: `too_many_attempts` (429), with `Retry-After`, even with the right password. After the right password only: `account_not_confirmed` or `account_unavailable` (403). Needs no session.",
		Tags:          []string{"Sessions"},
		DefaultStatus: http.StatusCreated,
		Errors:        []int{http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity, http.StatusTooManyRequests},
	}, func(ctx context.Context, in *signInInput) (*signInOutput, error) {
		s, token, err := deps.SignIn.WithPassword(ctx, in.Body.Username, in.Body.Password)
		if err != nil {
			return nil, middleware.ToHTTPError(ctx, err)
		}
		out := &signInOutput{Location: "/sessions/current"}
		out.Body.User = userOutput{ID: s.User.ID, Username: s.User.Username, Role: s.User.Role, Language: s.User.Language}
		if in.Body.Client == "mobile" {
			out.Body.Session = &sessionOutput{Token: token, ExpiresAt: s.ExpiresAt.UTC()}
		} else {
			out.SetCookie = sessionCookie(token, s.ExpiresAt)
		}
		return out, nil
	})
}

// sessionCookie carries a web session's token: HttpOnly, so no script reads it (3.7 Sessions in the browser).
func sessionCookie(token string, expires time.Time) string {
	c := http.Cookie{Name: middleware.SessionCookie, Value: token, Path: "/", Expires: expires,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode}
	return c.String()
}

type signOutOutput struct {
	SetCookie string `header:"Set-Cookie" doc:"Expires area_session, for the web client"`
}

// registerSignOut adds DELETE /sessions/current (UC-A5).
func registerSignOut(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID:   "sign-out",
		Method:        http.MethodDelete,
		Path:          "/sessions/current",
		Summary:       "Sign out",
		Description:   "Ends the session of this request, and only it: the user's other devices stay signed in. The `area_session` cookie is expired.",
		Tags:          []string{"Sessions"},
		Security:      SignedIn,
		DefaultStatus: http.StatusNoContent,
	}, func(ctx context.Context, _ *struct{}) (*signOutOutput, error) {
		if err := deps.SignIn.SignOut(ctx, middleware.SessionID(ctx)); err != nil {
			return nil, middleware.ToHTTPError(ctx, err)
		}
		// Always expired: a bearer client (the mobile app) keeps no cookie, so the header is harmless to it.
		c := http.Cookie{Name: middleware.SessionCookie, Path: "/", MaxAge: -1, HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode}
		return &signOutOutput{SetCookie: c.String()}, nil
	})
}
