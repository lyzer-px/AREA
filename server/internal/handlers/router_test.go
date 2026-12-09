package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/config"
	"github.com/lyzer-px/AREA/server/internal/handlers/middleware"
	"github.com/lyzer-px/AREA/server/internal/usecases"
)

const panicText = "secret panic text"

// testErrors are the errors the test route /errors/{name} returns.
var testErrors = map[string]error{
	"not_found":       usecases.NotFound(),
	"invalid":         usecases.Invalid("invalid_input", usecases.FieldError{Location: "body.name", Message: "required"}),
	"conflict":        usecases.Conflict("username_taken"),
	"unauthenticated": usecases.Unauthenticated("not_signed_in"),
	"forbidden":       usecases.Forbidden("admin_only"),
	"limited":         usecases.Limited("too_many_attempts", 15*time.Minute),
	"unavailable":     usecases.Unavailable("service_unavailable"),
	"plain":           errors.New("connection reset with secret dsn"),
}

// newTestRouter is the real router, plus test-only routes. logs receives the log lines.
func newTestRouter(t *testing.T) (http.Handler, *bytes.Buffer) {
	t.Helper()
	var logs bytes.Buffer
	engine, api := newAPI(Deps{Config: &config.Config{Version: "test"}, Log: slog.New(slog.NewJSONHandler(&logs, nil))})

	engine.GET("/panic", func(*gin.Context) { panic(panicText) })
	huma.Register(api, huma.Operation{OperationID: "get-thing", Method: http.MethodGet, Path: "/things/{id}"},
		func(context.Context, *struct {
			ID string `path:"id"`
		}) (*struct{}, error) {
			return nil, nil
		})
	huma.Register(api, huma.Operation{OperationID: "create-thing", Method: http.MethodPost, Path: "/things"},
		func(context.Context, *struct {
			Body struct {
				Name string `json:"name"`
			}
		}) (*struct{}, error) {
			return nil, nil
		})
	huma.Register(api, huma.Operation{OperationID: "list-things", Method: http.MethodGet, Path: "/things"},
		func(context.Context, *struct{}) (*struct{ Body struct{ Name string } }, error) {
			out := &struct{ Body struct{ Name string } }{}
			out.Body.Name = "a"
			return out, nil
		})
	huma.Register(api, huma.Operation{OperationID: "fail", Method: http.MethodGet, Path: "/errors/{name}"},
		func(ctx context.Context, in *struct {
			Name string `path:"name"`
		}) (*struct{}, error) {
			return nil, middleware.ToHTTPError(ctx, testErrors[in.Name])
		})
	return engine, &logs
}

func send(h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	var r io.Reader
	if body != "" {
		r = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, target, r)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

type problem struct {
	Status int    `json:"status"`
	Title  string `json:"title"`
	Code   string `json:"code"`
	Detail string `json:"detail"`
	Errors []struct {
		Location string `json:"location"`
	} `json:"errors"`
}

// checkProblem checks the status, the code, and that every error body has status, title, code and detail.
func checkProblem(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) problem {
	t.Helper()
	var p problem
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatalf("body %q is not JSON: %v", rec.Body, err)
	}
	if rec.Code != status || p.Status != status || p.Code != code || p.Title == "" || p.Detail == "" {
		t.Fatalf("got %d %+v, want %d with code %s, a title and a detail", rec.Code, p, status, code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/problem+json") {
		t.Errorf("Content-Type = %q", ct)
	}
	if _, err := uuid.Parse(rec.Header().Get("X-Request-Id")); err != nil {
		t.Errorf("X-Request-Id %q is not a UUID", rec.Header().Get("X-Request-Id"))
	}
	return p
}

func TestRequestID(t *testing.T) {
	h, _ := newTestRouter(t)
	a, b := send(h, http.MethodGet, "/things/1", ""), send(h, http.MethodGet, "/things/2", "")
	idA, idB := a.Header().Get("X-Request-Id"), b.Header().Get("X-Request-Id")
	if _, err := uuid.Parse(idA); err != nil || idA == idB {
		t.Fatalf("ids %q and %q: want two different UUIDs", idA, idB)
	}

	req := httptest.NewRequest(http.MethodGet, "/things/1", nil)
	req.Header.Set("X-Request-Id", "forged")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if got := rec.Header().Get("X-Request-Id"); got == "forged" || got == "" {
		t.Fatalf("X-Request-Id = %q, want a new id", got)
	}
}

func TestPanic(t *testing.T) {
	h, logs := newTestRouter(t)
	rec := send(h, http.MethodGet, "/panic", "")
	checkProblem(t, rec, http.StatusInternalServerError, "internal_error")
	if strings.Contains(rec.Body.String(), panicText) {
		t.Errorf("body %s contains the panic text", rec.Body)
	}
	if !strings.Contains(logs.String(), panicText) || !strings.Contains(logs.String(), rec.Header().Get("X-Request-Id")) {
		t.Errorf("log %s lacks the panic or the request id", logs)
	}
	if rec := send(h, http.MethodGet, "/things/1", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("after a panic: %d, want 204", rec.Code)
	}
}

func TestLoggerLogsTheRouteNotThePath(t *testing.T) {
	h, logs := newTestRouter(t)
	send(h, http.MethodGet, "/things/123?token=abc", "")

	var line map[string]any
	if err := json.Unmarshal(logs.Bytes(), &line); err != nil {
		t.Fatalf("want one JSON line, got %s", logs)
	}
	if line["route"] != "/things/:id" || line["method"] != "GET" || line["status"] != float64(204) || line["request_id"] == "" {
		t.Fatalf("log line %v", line)
	}
	delete(line, "request_id") // random, it may contain 123
	delete(line, "time")
	if out, _ := json.Marshal(line); bytes.Contains(out, []byte("123")) || bytes.Contains(out, []byte("abc")) {
		t.Fatalf("log line %s contains the path id or the query", out)
	}
}

func TestErrorKinds(t *testing.T) {
	h, _ := newTestRouter(t)
	tests := []struct {
		name, code string
		status     int
	}{
		{"not_found", "not_found", http.StatusNotFound},
		{"invalid", "invalid_input", http.StatusUnprocessableEntity},
		{"conflict", "username_taken", http.StatusConflict},
		{"unauthenticated", "not_signed_in", http.StatusUnauthorized},
		{"forbidden", "admin_only", http.StatusForbidden},
		{"limited", "too_many_attempts", http.StatusTooManyRequests},
		{"unavailable", "service_unavailable", http.StatusBadGateway},
		{"plain", "internal_error", http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := send(h, http.MethodGet, "/errors/"+tt.name, "")
			p := checkProblem(t, rec, tt.status, tt.code)
			switch tt.name {
			case "invalid":
				if len(p.Errors) != 1 || p.Errors[0].Location != "body.name" {
					t.Errorf("errors = %+v, want body.name", p.Errors)
				}
			case "limited":
				if got := rec.Header().Get("Retry-After"); got != "900" {
					t.Errorf("Retry-After = %q, want 900", got)
				}
			case "plain":
				if strings.Contains(rec.Body.String(), "secret dsn") {
					t.Errorf("body %s leaks the error", rec.Body)
				}
			}
		})
	}
}

func TestHumaErrors(t *testing.T) {
	h, _ := newTestRouter(t)
	checkProblem(t, send(h, http.MethodPost, "/things", `{"name":`), http.StatusBadRequest, "malformed_request")
	big := `{"name":"` + strings.Repeat("a", 1<<20) + `"}`
	checkProblem(t, send(h, http.MethodPost, "/things", big), http.StatusRequestEntityTooLarge, "request_too_large")
	checkProblem(t, send(h, http.MethodGet, "/nope", ""), http.StatusNotFound, "not_found")
}

func TestOpenAPIServed(t *testing.T) {
	h, _ := newTestRouter(t)
	for _, path := range []string{"/openapi.json", "/openapi.yaml", "/docs"} {
		if rec := send(h, http.MethodGet, path, ""); rec.Code != http.StatusOK {
			t.Errorf("GET %s with no session: %d, want 200", path, rec.Code)
		}
	}

	var doc struct {
		OpenAPI    string `json:"openapi"`
		Components struct {
			SecuritySchemes map[string]any `json:"securitySchemes"`
		} `json:"components"`
	}
	if err := json.Unmarshal(send(h, http.MethodGet, "/openapi.json", "").Body.Bytes(), &doc); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(doc.OpenAPI, "3.1") || doc.Components.SecuritySchemes["session"] == nil || doc.Components.SecuritySchemes["bearer"] == nil {
		t.Fatalf("description %+v: want OpenAPI 3.1 with the session and bearer schemes", doc)
	}
}

func TestNoSchemaField(t *testing.T) {
	h, _ := newTestRouter(t)
	rec := send(h, http.MethodGet, "/things", "")
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("got %d %s", rec.Code, rec.Body)
	}
	if _, ok := body["$schema"]; ok || rec.Header().Get("Link") != "" {
		t.Fatalf("body %v, Link %q: want no $schema and no Link", body, rec.Header().Get("Link"))
	}
}
