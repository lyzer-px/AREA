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

// SessionCookie carries the web client's session token (3.6 Authentication, 3.7 Sessions in the browser).
const SessionCookie = "area_session"

// SignIn is what the session routes need from usecases.SignIn.
type SignIn interface {
	WithPassword(ctx context.Context, username, password string) (*usecases.Session, string, error)
}

type signInInput struct {
	Body struct {
		Username string `json:"username" minLength:"1" maxLength:"30" example:"jmk" doc:"Without regard to case"`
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
		Description:   "Opens a session for 7 days, never extended. A web client gets the token in the `area_session` cookie, a mobile client in the body. `wrong_credentials` (401) does not tell a wrong username from a wrong password. 5 failures in 15 minutes lock the username for 15 minutes: `too_many_attempts` (429), with `Retry-After`, even with the right password. After the right password only: `account_not_confirmed` or `account_unavailable` (403). Needs no session.",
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
			c := http.Cookie{Name: SessionCookie, Value: token, Path: "/", Expires: s.ExpiresAt,
				HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode}
			out.SetCookie = c.String()
		}
		return out, nil
	})
}
