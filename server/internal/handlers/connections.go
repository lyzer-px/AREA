package handlers

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/handlers/middleware"
	"github.com/lyzer-px/AREA/server/internal/oauth"
	"github.com/lyzer-px/AREA/server/internal/usecases"
)

// Connections is what the connection routes need from usecases.Connections.
type Connections interface {
	Start(ctx context.Context, userID uuid.UUID, serviceID string) (string, oauth.FlowState, error)
	Complete(ctx context.Context, userID uuid.UUID, st oauth.FlowState, code string) error
	Disconnect(ctx context.Context, userID uuid.UUID, serviceID string) (usecases.DisconnectResult, error)
}

type serviceIDInput struct {
	ID string `path:"id" maxLength:"32" example:"discord"`
}

type serviceCallbackInput struct {
	ID      string `path:"id" maxLength:"32" example:"discord"`
	Code    string `query:"code" maxLength:"2048" doc:"The service's one-time code"`
	State   string `query:"state" maxLength:"256" doc:"Must equal the state of the area_oauth cookie"`
	Error   string `query:"error" maxLength:"256" doc:"The service's error, such as access_denied when the user refuses"`
	Cookie  string `cookie:"area_oauth" doc:"The flow's cookie, set by GET /services/{id}/connect"`
	Session string `cookie:"area_session" doc:"The web session: the user who started the flow must finish it"`
}

type disabledWorkflow struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type disconnectOutput struct {
	Body struct {
		Service           string             `json:"service" example:"discord"`
		Disconnected      bool               `json:"disconnected" doc:"Always true: the subscription and its tokens are deleted"`
		DisabledWorkflows []disabledWorkflow `json:"disabled_workflows" doc:"The workflows using the service, now disabled"`
		RevokeFailed      bool               `json:"revoke_failed" doc:"True when the service did not end AREA's access: remove AREA in the service's settings"`
	}
}

// registerConnections adds connecting (UC-S2) and disconnecting (UC-S3) a service.
func registerConnections(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID: "connect-service",
		Method:      http.MethodGet,
		Path:        "/services/{id}/connect",
		Summary:     "Connect a service",
		Description: "Opened as a page by the web client, not called: sends the browser to the service's consent page, with the flow in the `area_oauth` cookie for 10 minutes. " +
			"`service_already_connected` (409), `service_disabled` (422) when an admin disabled it, `service_not_configured` (503) when its OAuth client is not set on this server.",
		Tags:          []string{"Services"},
		Security:      SignedIn,
		DefaultStatus: http.StatusFound,
		Errors:        []int{http.StatusNotFound, http.StatusConflict, http.StatusUnprocessableEntity, http.StatusServiceUnavailable},
	}, func(ctx context.Context, in *serviceIDInput) (*redirectOutput, error) {
		authURL, st, err := deps.Connections.Start(ctx, middleware.User(ctx).ID, in.ID)
		if err != nil {
			return nil, middleware.ToHTTPError(ctx, err)
		}
		c, err := oauth.Seal(deps.CookieKey, st, time.Now())
		if err != nil {
			return nil, middleware.ToHTTPError(ctx, err)
		}
		return &redirectOutput{Status: http.StatusFound, Location: authURL, SetCookie: []string{c.String()}}, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "connect-service-callback",
		Method:      http.MethodGet,
		Path:        "/services/{id}/callback",
		Summary:     "A service's return",
		Description: "Where the service sends the browser back. Stores the connection, then redirects to the web client's `/services?connected=<id>`. " +
			"On any refusal, redirects to `/services?error=<code>`, with `connect_cancelled`, `connect_failed`, `not_signed_in`, `service_already_connected`, " +
			"`service_disabled` or `service_not_configured`. Always expires `area_oauth`. Reads the `area_session` cookie itself.",
		Tags:          []string{"Services"},
		DefaultStatus: http.StatusFound,
	}, func(ctx context.Context, in *serviceCallbackInput) (*redirectOutput, error) {
		out := &redirectOutput{Status: http.StatusFound, SetCookie: []string{oauth.Cleared().String()}}
		q := url.Values{}
		if code := serviceCallback(ctx, deps, in); code != "" {
			q.Set("error", code)
		} else {
			q.Set("connected", in.ID)
		}
		out.Location = deps.Config.PublicURL + "/services?" + q.Encode()
		return out, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "disconnect-service",
		Method:      http.MethodDelete,
		Path:        "/services/{id}/connection",
		Summary:     "Disconnect a service",
		Description: "Revokes AREA's access at the service, then deletes the connection and its tokens, even when the service refused to revoke (`revoke_failed`). " +
			"The workflows using the service are disabled.",
		Tags:     []string{"Services"},
		Security: SignedIn,
		Errors:   []int{http.StatusNotFound},
	}, func(ctx context.Context, in *serviceIDInput) (*disconnectOutput, error) {
		r, err := deps.Connections.Disconnect(ctx, middleware.User(ctx).ID, in.ID)
		if err != nil {
			return nil, middleware.ToHTTPError(ctx, err)
		}
		out := &disconnectOutput{}
		out.Body.Service, out.Body.Disconnected, out.Body.RevokeFailed = r.Service, true, r.RevokeFailed
		out.Body.DisabledWorkflows = make([]disabledWorkflow, 0, len(r.DisabledWorkflows))
		for _, w := range r.DisabledWorkflows {
			out.Body.DisabledWorkflows = append(out.Body.DisabledWorkflows, disabledWorkflow{ID: w.ID, Name: w.Name})
		}
		return out, nil
	})
}

// serviceCallback checks the callback in the order of 3.7 (C1 to C4), then stores the connection. It returns the
// error code for the services page, or "".
func serviceCallback(ctx context.Context, deps Deps, in *serviceCallbackInput) string {
	st, err := oauth.Open(deps.CookieKey, in.Cookie, time.Now())
	switch {
	case err != nil, st.Flow != oauth.FlowConnect, st.Service != in.ID: // C1
		return "connect_failed"
	case subtle.ConstantTimeCompare([]byte(in.State), []byte(st.State)) != 1: // C2
		return "connect_failed"
	case in.Error == "access_denied": // C3, UC-S2 3a
		return "connect_cancelled"
	case in.Error != "", in.Code == "":
		return "connect_failed"
	}
	user, _, err := deps.SignIn.Lookup(ctx, in.Session)
	switch {
	case in.Session == "", err != nil:
		return "not_signed_in"
	case user.ID != st.UserID: // C4
		return "connect_failed"
	}
	err = deps.Connections.Complete(ctx, user.ID, st, in.Code)
	if err == nil {
		return ""
	}
	var ue *usecases.Error
	if errors.As(err, &ue) && (ue.Kind == usecases.KindConflict || ue.Kind == usecases.KindInvalid || ue.Kind == usecases.KindNotConfigured) {
		return ue.Code
	}
	deps.Log.WarnContext(ctx, "connecting a service failed", "request_id", middleware.RequestIDFrom(ctx), "service", in.ID, "error", err)
	return "connect_failed"
}
