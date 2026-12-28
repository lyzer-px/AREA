package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/gin-gonic/gin"

	"github.com/lyzer-px/AREA/server/internal/usecases"
)

// Problem is the body of every error answer: Huma's problem details (RFC 9457) with AREA's code (3.6 Errors).
type Problem struct {
	huma.ErrorModel
	Code string `json:"code" doc:"AREA's error code, stable across versions"`

	headers http.Header
}

// GetHeaders makes Huma add headers such as Retry-After to the answer (huma.HeadersError).
func (p *Problem) GetHeaders() http.Header { return p.headers }

func init() {
	// Huma's own errors (bad JSON, schema failures, 413) get a code too.
	humaDefault := huma.NewError // keeps Huma's 422 details
	huma.NewError = func(status int, msg string, errs ...error) huma.StatusError {
		base := humaDefault(status, msg, errs...).(*huma.ErrorModel)
		return &Problem{ErrorModel: *base, Code: defaultCode(status)}
	}
}

var defaultCodes = map[int]string{
	http.StatusBadRequest:            "malformed_request",
	http.StatusUnauthorized:          "not_signed_in",
	http.StatusForbidden:             "forbidden",
	http.StatusNotFound:              "not_found",
	http.StatusRequestEntityTooLarge: "request_too_large",
	http.StatusUnprocessableEntity:   "invalid_input",
	http.StatusTooManyRequests:       "too_many_attempts",
	http.StatusBadGateway:            "service_unavailable",
}

// defaultCode is the code of an error the use cases did not choose, such as Huma's own.
func defaultCode(status int) string {
	if code, ok := defaultCodes[status]; ok {
		return code
	}
	return "internal_error"
}

var kindStatus = map[usecases.Kind]int{
	usecases.KindNotFound:        http.StatusNotFound,
	usecases.KindInvalid:         http.StatusUnprocessableEntity,
	usecases.KindConflict:        http.StatusConflict,
	usecases.KindUnauthenticated: http.StatusUnauthorized,
	usecases.KindForbidden:       http.StatusForbidden,
	usecases.KindLimited:         http.StatusTooManyRequests,
	usecases.KindUnavailable:     http.StatusBadGateway,
	usecases.KindNotConfigured:   http.StatusServiceUnavailable,
}

// ToHTTPError turns a use case error into a problem answer, with the status of its kind (3.2 Errors).
// Any other error is a bug or an outage: it is logged with the request id, and the client gets a generic 500.
func ToHTTPError(ctx context.Context, err error) huma.StatusError {
	var ue *usecases.Error
	status, ok := 0, false
	if errors.As(err, &ue) {
		status, ok = kindStatus[ue.Kind]
	}
	if !ok {
		slog.ErrorContext(ctx, "unexpected error", "request_id", RequestIDFrom(ctx), "error", err)
		return internalError()
	}

	detail := ue.Detail
	if detail == "" {
		detail = http.StatusText(status)
	}
	p := newProblem(status, ue.Code, detail)
	for _, f := range ue.Fields {
		p.Errors = append(p.Errors, &huma.ErrorDetail{Location: f.Location, Message: f.Message})
	}
	if ue.RetryAfter > 0 {
		seconds := (ue.RetryAfter + time.Second - 1) / time.Second // rounded up
		p.headers = http.Header{"Retry-After": {strconv.FormatInt(int64(seconds), 10)}}
	}
	return p
}

// NoRoute answers 404 with a problem body, for a path no route matches.
func NoRoute(c *gin.Context) {
	writeProblem(c, newProblem(http.StatusNotFound, "not_found", "No route matches this method and path"))
}

func newProblem(status int, code, detail string) *Problem {
	return &Problem{ErrorModel: huma.ErrorModel{Status: status, Title: http.StatusText(status), Detail: detail}, Code: code}
}

func internalError() *Problem {
	return newProblem(http.StatusInternalServerError, "internal_error", "An unexpected error occurred. It is logged with the request id")
}

// writeProblem answers with p from Gin middleware, outside Huma.
func writeProblem(c *gin.Context, p *Problem) {
	c.Header("Content-Type", "application/problem+json")
	c.AbortWithStatusJSON(p.Status, p)
}
