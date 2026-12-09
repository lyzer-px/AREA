package fuzz

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

// failureDir holds the saved failures, one folder per target. Commit them: TestReplay sends them again.
const failureDir = "testdata/failures"

// target returns the server under test.
// shortcut: only a running server (AREA_FUZZ_URL) for now, because server/internal/api has no router yet;
// once it does, return the router here so the targets also run in-process in CI.
func target(tb testing.TB) http.Handler {
	base := os.Getenv("AREA_FUZZ_URL")
	if base == "" {
		tb.Skip("AREA_FUZZ_URL is not set, for example http://localhost:8080")
	}
	h, err := Remote(base)
	if err != nil {
		tb.Fatal(err)
	}
	return h
}

// seeds are valid, empty and malformed inputs: param, query, content type, body.
var seeds = []struct {
	param, query, contentType string
	body                      []byte
}{
	{"1", "", "application/json", []byte("{}")},
	{"", "", "", nil},
	{"00000000-0000-0000-0000-000000000000", "unseen=true", "application/json", []byte(`{"email":"ada@example.com","password":"x"}`)},
	{"../../etc/passwd", "a=%zz&link=true", "application/json", []byte(`{"a":`)},
	{"-1", "state=x&code=y", "application/json", []byte(`{"nodes":[{"type":"trigger"}],"edges":null}`)},
	{"%00", "", "text/plain", []byte("\x00\xff\xfe")},
	{"gmail", "", "application/json", []byte(`[[[[[[[[[[[[[[[[[[[[]]]]]]]]]]]]]]]]]]]]`)},
	{"9223372036854775808", "", "multipart/form-data; boundary=", []byte("--\r\n")},
}

// fuzzRoute is the body of every target: random path parameter, query, content type and body.
func fuzzRoute(f *testing.F, method, pattern string) {
	h := target(f)
	route := Route{Method: method, Pattern: pattern}
	for _, s := range seeds {
		f.Add(s.param, s.query, s.contentType, s.body)
	}
	f.Fuzz(func(t *testing.T, param, query, contentType string, body []byte) {
		in, ok := route.Request(param, query, contentType, body)
		if !ok {
			t.Skip("not a valid HTTP request")
		}
		// A server already down would make every input look like a failure, so stop without saving.
		if s := Send(h, Request{Method: http.MethodGet, Target: "/health"}).Status; s != http.StatusOK {
			t.Fatalf("GET /health answered %d before this input: restart the server, then fuzz again", s)
		}
		if err := Check(h, failureDir, f.Name(), in); err != nil {
			t.Fatal(err)
		}
	})
}

// TestReplay sends every saved failure again. It fails until the bug behind each one is fixed.
func TestReplay(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join(failureDir, "*", "*.json"))
	if len(files) == 0 {
		t.Skip("no saved failures")
	}
	h := target(t)
	for _, file := range files {
		t.Run(file, func(t *testing.T) {
			if err := Replay(h, file); err != nil {
				t.Error(err)
			}
		})
	}
}

// One target per MVP route, from docs/architecture/interfaces.md#http-routes-mvp.

func FuzzHealth(f *testing.F)     { fuzzRoute(f, http.MethodGet, "/health") }
func FuzzSignIn(f *testing.F)     { fuzzRoute(f, http.MethodPost, "/sessions") }
func FuzzSignOut(f *testing.F)    { fuzzRoute(f, http.MethodDelete, "/sessions/current") }
func FuzzAuthGoogle(f *testing.F) { fuzzRoute(f, http.MethodGet, "/auth/google") }
func FuzzAuthGoogleCallback(f *testing.F) {
	fuzzRoute(f, http.MethodGet, "/auth/google/callback")
}
func FuzzAuthPasskeyBegin(f *testing.F)  { fuzzRoute(f, http.MethodPost, "/auth/passkey/begin") }
func FuzzAuthPasskeyFinish(f *testing.F) { fuzzRoute(f, http.MethodPost, "/auth/passkey/finish") }
func FuzzAccountPasskeysBegin(f *testing.F) {
	fuzzRoute(f, http.MethodPost, "/account/passkeys/begin")
}
func FuzzAccountPasskeysFinish(f *testing.F) {
	fuzzRoute(f, http.MethodPost, "/account/passkeys/finish")
}
func FuzzRegister(f *testing.F) { fuzzRoute(f, http.MethodPost, "/account") }
func FuzzConfirm(f *testing.F)  { fuzzRoute(f, http.MethodPost, "/account/confirm") }
func FuzzResendConfirmation(f *testing.F) {
	fuzzRoute(f, http.MethodPost, "/account/confirm/resend")
}
func FuzzPasswordReset(f *testing.F) { fuzzRoute(f, http.MethodPost, "/password-reset") }
func FuzzPasswordResetConfirm(f *testing.F) {
	fuzzRoute(f, http.MethodPost, "/password-reset/confirm")
}
func FuzzAdmin(f *testing.F)          { fuzzRoute(f, http.MethodGet, "/admin") }
func FuzzListWorkflows(f *testing.F)  { fuzzRoute(f, http.MethodGet, "/workflows") }
func FuzzGetWorkflow(f *testing.F)    { fuzzRoute(f, http.MethodGet, "/workflows/{id}") }
func FuzzSaveWorkflow(f *testing.F)   { fuzzRoute(f, http.MethodPost, "/workflows/{id}") }
func FuzzDeleteWorkflow(f *testing.F) { fuzzRoute(f, http.MethodDelete, "/workflows/{id}") }
func FuzzEnableWorkflow(f *testing.F) { fuzzRoute(f, http.MethodPost, "/workflows/{id}/enable") }
func FuzzRunWorkflow(f *testing.F)    { fuzzRoute(f, http.MethodPost, "/workflows/{id}/run") }
func FuzzRunEvents(f *testing.F)      { fuzzRoute(f, http.MethodGet, "/runs/{id}/events") }
func FuzzListRuns(f *testing.F)       { fuzzRoute(f, http.MethodGet, "/runs") }
func FuzzRunSeen(f *testing.F)        { fuzzRoute(f, http.MethodPost, "/runs/{id}/seen") }
func FuzzListSubscriptions(f *testing.F) {
	fuzzRoute(f, http.MethodGet, "/subscriptions")
}
func FuzzServiceConnect(f *testing.F)  { fuzzRoute(f, http.MethodGet, "/services/{name}/connect") }
func FuzzServiceCallback(f *testing.F) { fuzzRoute(f, http.MethodGet, "/services/{name}/callback") }
func FuzzDeleteSubscription(f *testing.F) {
	fuzzRoute(f, http.MethodDelete, "/subscriptions/{name}")
}
func FuzzHook(f *testing.F)    { fuzzRoute(f, http.MethodPost, "/hooks/{service}") }
func FuzzAbout(f *testing.F)   { fuzzRoute(f, http.MethodGet, "/about.json") }
func FuzzOpenAPI(f *testing.F) { fuzzRoute(f, http.MethodGet, "/openapi.yaml") }
