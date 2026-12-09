package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/usecases"
)

// SessionCookie carries the web client's session token (3.6 Authentication, 3.7 Sessions in the browser).
const SessionCookie = "area_session"

// AdminRole marks an admin operation: it is listed as a role of the operation's security requirements, which
// OpenAPI 3.1 allows for schemes other than OAuth. /docs shows it, and Session reads the same field (3.6).
const AdminRole = "admin"

// SessionLookup is what Session needs from usecases.SignIn.
type SessionLookup interface {
	Lookup(ctx context.Context, token string) (*models.User, uuid.UUID, error)
}

type ctxKey int

const (
	userKey ctxKey = iota
	sessionKey
)

// Session checks the session of every operation whose Security asks for one, following the flowchart of 3.6
// Authentication: the bearer token first, then the cookie, which must come with Origin = publicURL on a method that
// changes data. It puts the user and the session id in the context, for User and SessionID.
func Session(api huma.API, signIn SessionLookup, publicURL string) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		signedIn, admin := requirement(ctx.Operation().Security)
		if !signedIn { // public, or signed by a service (hooks): the handler decides
			next(ctx)
			return
		}

		token, bearer := strings.CutPrefix(ctx.Header("Authorization"), "Bearer ")
		if !bearer {
			token = ""
			if c, err := huma.ReadCookie(ctx, SessionCookie); err == nil {
				token = c.Value
			}
		}
		if token == "" {
			writeErr(api, ctx, usecases.Unauthenticated("not_signed_in"))
			return
		}
		// A browser sends the cookie on its own, even for another site's page: changes need our own Origin (TH4).
		if origin := ctx.Header("Origin"); !bearer && unsafeMethod(ctx.Method()) && (origin == "" || origin != publicURL) {
			writeErr(api, ctx, usecases.Forbidden("cross_site_request"))
			return
		}
		user, sessionID, err := signIn.Lookup(ctx.Context(), token)
		if err != nil {
			writeErr(api, ctx, err)
			return
		}
		if admin && user.Role != models.RoleAdmin { // read from the database at each request (X11)
			writeErr(api, ctx, usecases.Forbidden("admin_only"))
			return
		}
		ctx = huma.WithValue(ctx, userKey, user)
		next(huma.WithValue(ctx, sessionKey, sessionID))
	}
}

// User is the signed-in user of the request. It panics on an operation without a session: a programming error.
func User(ctx context.Context) *models.User {
	u, ok := ctx.Value(userKey).(*models.User)
	if !ok {
		panic("middleware.User: the operation has no session in its Security")
	}
	return u
}

// SessionID is the id of the request's session. It panics on an operation without a session.
func SessionID(ctx context.Context) uuid.UUID {
	id, ok := ctx.Value(sessionKey).(uuid.UUID)
	if !ok {
		panic("middleware.SessionID: the operation has no session in its Security")
	}
	return id
}

// requirement reads an operation's Security: whether it needs a session, and whether the admin role.
func requirement(security []map[string][]string) (signedIn, admin bool) {
	for _, req := range security {
		for _, scheme := range []string{"session", "bearer"} {
			roles, ok := req[scheme]
			if !ok {
				continue
			}
			signedIn = true
			for _, r := range roles {
				admin = admin || r == AdminRole
			}
		}
	}
	return signedIn, admin
}

func unsafeMethod(m string) bool {
	return m == http.MethodPost || m == http.MethodPut || m == http.MethodPatch || m == http.MethodDelete
}

// writeErr answers err as a problem body with its code, as a handler returning ToHTTPError would.
func writeErr(api huma.API, ctx huma.Context, err error) {
	p := ToHTTPError(ctx.Context(), err)
	ctx.SetHeader("Content-Type", "application/problem+json")
	ctx.SetStatus(p.GetStatus())
	if err := api.Marshal(ctx.BodyWriter(), "application/problem+json", p); err != nil {
		slog.ErrorContext(ctx.Context(), "could not write an error", "request_id", RequestIDFrom(ctx.Context()), "error", err)
	}
}
