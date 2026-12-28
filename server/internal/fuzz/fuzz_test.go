package fuzz

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRouteRequest(t *testing.T) {
	tests := []struct {
		name        string
		route       Route
		param       string
		query       string
		contentType string
		want        string
		wantOK      bool
	}{
		{name: "no parameter", route: Route{"GET", "/health"}, want: "/health", wantOK: true},
		{name: "one parameter", route: Route{"GET", "/workflows/{id}"}, param: "7", want: "/workflows/7", wantOK: true},
		{name: "two parameters", route: Route{"GET", "/a/{x}/b/{y}"}, param: "z", want: "/a/z/b/z", wantOK: true},
		{name: "escaped parameter", route: Route{"GET", "/runs/{id}/seen"}, param: "a/b c", want: "/runs/a%2Fb%20c/seen", wantOK: true},
		{name: "query kept raw", route: Route{"GET", "/runs"}, query: "a=%zz", want: "/runs?a=%zz", wantOK: true},
		{name: "unclosed brace", route: Route{"GET", "/x/{id"}, want: "/x/{id", wantOK: true},
		{name: "control char in content type", route: Route{"POST", "/login"}, contentType: "a\nb"},
		{name: "control char in query", route: Route{"GET", "/runs"}, query: "a\x7f"},
		{name: "bad escape after #", route: Route{"POST", "/password-reset"}, query: "#%X0"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := tc.route.Request(tc.param, tc.query, tc.contentType, nil)
			if ok != tc.wantOK {
				t.Fatalf("ok = %v, want %v", ok, tc.wantOK)
			}
			if got.Target != tc.want {
				t.Errorf("target = %q, want %q", got.Target, tc.want)
			}
		})
	}
}

// handlers stand in for the server.
var (
	okHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health" {
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	// deadHandler answers the request, then GET /health fails, as if the request killed the server.
	deadHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" {
			w.WriteHeader(http.StatusBadGateway)
		}
	})
	errHandler   = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "boom", http.StatusInternalServerError) })
	panicHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { panic("nil map") })
)

func TestCheck(t *testing.T) {
	tests := []struct {
		name      string
		handler   http.Handler
		request   Request
		wantSaved bool
	}{
		{name: "4xx passes", handler: okHandler, request: Request{Method: "POST", Target: "/login"}},
		{name: "5xx saved", handler: errHandler, request: Request{Method: "POST", Target: "/login", ContentType: "application/json", Body: "{"}, wantSaved: true},
		{name: "panic saved", handler: panicHandler, request: Request{Method: "GET", Target: "/health"}, wantSaved: true},
		{name: "health down saved", handler: deadHandler, request: Request{Method: "POST", Target: "/login"}, wantSaved: true},
		{name: "bad method saved", handler: okHandler, request: Request{Method: "BAD METHOD", Target: "/"}, wantSaved: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			err := Check(tc.handler, dir, "FuzzX", tc.request)
			if (err != nil) != tc.wantSaved {
				t.Fatalf("error = %v, wantSaved %v", err, tc.wantSaved)
			}
			files, _ := filepath.Glob(filepath.Join(dir, "FuzzX", "*.json"))
			if (len(files) == 1) != tc.wantSaved {
				t.Fatalf("saved %d files, wantSaved %v", len(files), tc.wantSaved)
			}
			if !tc.wantSaved {
				return
			}
			// The saved input replays: it still fails against the same handler, and passes once fixed.
			if err := Replay(tc.handler, files[0]); err == nil {
				t.Error("replay against the failing handler passed")
			}
			if err := Replay(okHandler, files[0]); err != nil && tc.request.Method != "BAD METHOD" {
				t.Errorf("replay against the fixed handler: %v", err)
			}
		})
	}
}

func TestCheckUnwritableDir(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Check(errHandler, file, "FuzzX", Request{Method: "GET", Target: "/"}); err == nil {
		t.Fatal("want an error when the folder cannot be created")
	}
}

func TestReplayErrors(t *testing.T) {
	bad := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(bad, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		file string
	}{
		{name: "missing file", file: filepath.Join(t.TempDir(), "none.json")},
		{name: "not JSON", file: bad},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := Replay(okHandler, tc.file); err == nil {
				t.Fatal("want an error")
			}
		})
	}
}

func TestRemote(t *testing.T) {
	var gotType, gotBody string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/slow" {
			time.Sleep(time.Second) // longer than the 100 ms timeout set below
			return
		}
		if r.URL.Path == "/drop" {
			conn, _, _ := w.(http.Hijacker).Hijack()
			_ = conn.Close()
			return
		}
		gotType = r.Header.Get("Content-Type")
		b := new(strings.Builder)
		_, _ = io.Copy(b, r.Body)
		gotBody = b.String()
		w.WriteHeader(http.StatusTeapot)
	}))
	defer server.Close()

	defer func(old time.Duration) { Timeout = old }(Timeout)
	Timeout = 100 * time.Millisecond
	h, err := Remote(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name       string
		target     string
		wantStatus int
	}{
		{name: "forwarded", target: "/login?a=1", wantStatus: http.StatusTeapot},
		{name: "dropped connection", target: "/drop", wantStatus: http.StatusBadGateway},
		{name: "hang", target: "/slow", wantStatus: http.StatusGatewayTimeout},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := Send(h, Request{Method: "POST", Target: tc.target, ContentType: "application/json", Body: "{}"})
			if f.Status != tc.wantStatus {
				t.Fatalf("status = %d, want %d", f.Status, tc.wantStatus)
			}
		})
	}
	if gotType != "application/json" || gotBody != "{}" {
		t.Errorf("forwarded content type %q and body %q", gotType, gotBody)
	}
}

func TestRemoteBadURL(t *testing.T) {
	for _, u := range []string{"", "localhost:8080", "://x"} {
		if _, err := Remote(u); err == nil {
			t.Errorf("Remote(%q): want an error", u)
		}
	}
}
