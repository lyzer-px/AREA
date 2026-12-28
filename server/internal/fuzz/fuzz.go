// Package fuzz sends random and malformed requests to the HTTP API and records
// each request that crashes the server or gets a 5xx answer.
// See docs/development/testing.md#fuzzing.
package fuzz

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Timeout bounds one request, so a streaming route such as GET /runs/{id}/events cannot hang a target.
var Timeout = 10 * time.Second

// Route is one MVP route. A path parameter is written {name}.
type Route struct {
	Method  string
	Pattern string
}

// Request is one fuzz input, stored as JSON so it can be replayed.
type Request struct {
	Method      string `json:"method"`
	Target      string `json:"target"` // path and raw query
	ContentType string `json:"content_type,omitempty"`
	Body        string `json:"body"`
}

// Failure is a request that crashed the server, got a 5xx, or left GET /health not answering 200, with the response.
type Failure struct {
	Route    string  `json:"route"`
	Request  Request `json:"request"`
	Status   int     `json:"status"`
	Panic    string  `json:"panic,omitempty"`
	Response string  `json:"response"`
	Health   int     `json:"health,omitempty"` // status of GET /health sent after the request
}

// Request builds a request for the route. Every path parameter gets param, escaped.
// It returns false when the input cannot be sent over HTTP at all, so it is not a server input.
func (r Route) Request(param, query, contentType string, body []byte) (Request, bool) {
	if !validHeader(contentType) {
		return Request{}, false
	}
	path := r.Pattern
	for strings.Contains(path, "{") {
		start := strings.Index(path, "{")
		end := strings.Index(path[start:], "}")
		if end < 0 {
			break
		}
		path = path[:start] + url.PathEscape(param) + path[start+end+1:]
	}
	if query != "" {
		path += "?" + query
	}
	// The parser Send's http.NewRequest uses: ParseRequestURI ignores a #fragment, so "?#%X0" passed it and became
	// a harness error recorded as a 500.
	if _, err := url.Parse(path); err != nil {
		return Request{}, false
	}
	return Request{Method: r.Method, Target: path, ContentType: contentType, Body: string(body)}, true
}

// validHeader reports whether the HTTP client would send the value: no control character but tab.
func validHeader(v string) bool {
	for _, c := range []byte(v) {
		if (c < 0x20 && c != '\t') || c == 0x7f {
			return false
		}
	}
	return true
}

// Send runs one request against h and recovers a panic, so a crash becomes a result.
func Send(h http.Handler, in Request) (f Failure) {
	f.Request = in
	ctx, cancel := context.WithTimeout(context.Background(), Timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, in.Method, in.Target, strings.NewReader(in.Body))
	if err != nil {
		f.Status, f.Panic = http.StatusInternalServerError, "bad request input: "+err.Error()
		return f
	}
	if in.ContentType != "" {
		req.Header.Set("Content-Type", in.ContentType)
	}
	rec := httptest.NewRecorder()
	defer func() {
		if p := recover(); p != nil {
			f.Status, f.Panic = http.StatusInternalServerError, fmt.Sprint(p)
		}
	}()
	h.ServeHTTP(rec, req)
	f.Status, f.Response = rec.Code, rec.Body.String()
	return f
}

// Failed reports whether the result is a crash, a 5xx, or a server that no longer answers GET /health.
func (f Failure) Failed() bool {
	return f.Panic != "" || f.Status >= 500 || (f.Health != 0 && f.Health != http.StatusOK)
}

// Run sends one request, then GET /health, so a request that kills the server is caught even when it got an answer.
func Run(h http.Handler, in Request) Failure {
	f := Send(h, in)
	if !f.Failed() {
		f.Health = Send(h, Request{Method: http.MethodGet, Target: "/health"}).Status
	}
	return f
}

func (f Failure) Error() string {
	return fmt.Sprintf("%s %s: status %d, health %d %s", f.Request.Method, f.Request.Target, f.Status, f.Health, f.Panic)
}

// Check runs one request. On a failure it saves the input and the response
// in dir/<route name>/<hash>.json and returns an error naming the file.
func Check(h http.Handler, dir, name string, in Request) error {
	f := Run(h, in)
	if !f.Failed() {
		return nil
	}
	f.Route = name
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	sum := sha256.Sum256(data)
	file := filepath.Join(dir, name, hex.EncodeToString(sum[:8])+".json")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(file, data, 0o644); err != nil {
		return err
	}
	return fmt.Errorf("%s, saved to %s", f.Error(), file)
}

// Replay sends a saved failure again and returns an error when it still fails.
func Replay(h http.Handler, file string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	var saved Failure
	if err := json.Unmarshal(data, &saved); err != nil {
		return fmt.Errorf("%s: %w", file, err)
	}
	if f := Run(h, saved.Request); f.Failed() {
		return fmt.Errorf("%s: still fails: %s", file, f.Error())
	}
	return nil
}

// Remote returns a handler that forwards each request to a running server, such as the Compose stack.
// A server that drops the connection answers 502, and one that hangs answers 504, so both count as failures.
func Remote(baseURL string) (http.Handler, error) {
	u, err := url.Parse(baseURL)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("bad server URL %q", baseURL)
	}
	p := httputil.NewSingleHostReverseProxy(u)
	p.ErrorHandler = func(w http.ResponseWriter, _ *http.Request, err error) {
		status := http.StatusBadGateway
		if errors.Is(err, context.DeadlineExceeded) {
			status = http.StatusGatewayTimeout
		}
		http.Error(w, err.Error(), status)
	}
	return p, nil
}
