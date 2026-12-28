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
// shortcut: only a running server (AREA_FUZZ_URL), since the handlers need a database and a mailer;
// to fuzz in CI, return handlers.NewRouter wired on the integration test database here.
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

// One target per route of the routes table, docs/architecture/backend/http-api.md#routes.
func FuzzRegister(f *testing.F)             { fuzzRoute(f, http.MethodPost, "/account") }
func FuzzConfirm(f *testing.F)              { fuzzRoute(f, http.MethodPost, "/account/confirm") }
func FuzzResendConfirmation(f *testing.F)   { fuzzRoute(f, http.MethodPost, "/account/confirm/resend") }
func FuzzGetAccount(f *testing.F)           { fuzzRoute(f, http.MethodGet, "/account") }
func FuzzUpdateAccount(f *testing.F)        { fuzzRoute(f, http.MethodPatch, "/account") }
func FuzzDeleteAccount(f *testing.F)        { fuzzRoute(f, http.MethodDelete, "/account") }
func FuzzPasswordReset(f *testing.F)        { fuzzRoute(f, http.MethodPost, "/password-reset") }
func FuzzPasswordResetConfirm(f *testing.F) { fuzzRoute(f, http.MethodPost, "/password-reset/confirm") }
func FuzzSignIn(f *testing.F)               { fuzzRoute(f, http.MethodPost, "/sessions") }
func FuzzSignOut(f *testing.F)              { fuzzRoute(f, http.MethodDelete, "/sessions/current") }

func FuzzAuthGoogle(f *testing.F)         { fuzzRoute(f, http.MethodGet, "/auth/google") }
func FuzzAuthGoogleCallback(f *testing.F) { fuzzRoute(f, http.MethodGet, "/auth/google/callback") }
func FuzzAuthGoogleExchange(f *testing.F) { fuzzRoute(f, http.MethodPost, "/auth/google/exchange") }
func FuzzLinkGoogle(f *testing.F)         { fuzzRoute(f, http.MethodGet, "/account/google/link") }
func FuzzAuthPasskeyBegin(f *testing.F)   { fuzzRoute(f, http.MethodPost, "/auth/passkey/begin") }
func FuzzAuthPasskeyFinish(f *testing.F)  { fuzzRoute(f, http.MethodPost, "/auth/passkey/finish") }
func FuzzListPasskeys(f *testing.F)       { fuzzRoute(f, http.MethodGet, "/account/passkeys") }
func FuzzAddPasskeyBegin(f *testing.F)    { fuzzRoute(f, http.MethodPost, "/account/passkeys/begin") }
func FuzzAddPasskeyFinish(f *testing.F)   { fuzzRoute(f, http.MethodPost, "/account/passkeys/finish") }
func FuzzDeletePasskey(f *testing.F)      { fuzzRoute(f, http.MethodDelete, "/account/passkeys/{id}") }

func FuzzListServices(f *testing.F)    { fuzzRoute(f, http.MethodGet, "/services") }
func FuzzGetService(f *testing.F)      { fuzzRoute(f, http.MethodGet, "/services/{id}") }
func FuzzServiceConnect(f *testing.F)  { fuzzRoute(f, http.MethodGet, "/services/{id}/connect") }
func FuzzServiceCallback(f *testing.F) { fuzzRoute(f, http.MethodGet, "/services/{id}/callback") }
func FuzzServiceDisconnect(f *testing.F) {
	fuzzRoute(f, http.MethodDelete, "/services/{id}/connection")
}

func FuzzListWorkflows(f *testing.F)   { fuzzRoute(f, http.MethodGet, "/workflows") }
func FuzzCreateWorkflow(f *testing.F)  { fuzzRoute(f, http.MethodPost, "/workflows") }
func FuzzGetWorkflow(f *testing.F)     { fuzzRoute(f, http.MethodGet, "/workflows/{id}") }
func FuzzSaveWorkflow(f *testing.F)    { fuzzRoute(f, http.MethodPut, "/workflows/{id}") }
func FuzzDeleteWorkflow(f *testing.F)  { fuzzRoute(f, http.MethodDelete, "/workflows/{id}") }
func FuzzEnableWorkflow(f *testing.F)  { fuzzRoute(f, http.MethodPost, "/workflows/{id}/enable") }
func FuzzDisableWorkflow(f *testing.F) { fuzzRoute(f, http.MethodPost, "/workflows/{id}/disable") }
func FuzzRunWorkflow(f *testing.F)     { fuzzRoute(f, http.MethodPost, "/workflows/{id}/run") }
func FuzzExportWorkflow(f *testing.F)  { fuzzRoute(f, http.MethodGet, "/workflows/{id}/export") }
func FuzzImportWorkflow(f *testing.F)  { fuzzRoute(f, http.MethodPost, "/workflows/import") }
func FuzzListTemplates(f *testing.F)   { fuzzRoute(f, http.MethodGet, "/templates") }
func FuzzGetTemplate(f *testing.F)     { fuzzRoute(f, http.MethodGet, "/templates/{id}") }
func FuzzCreateTemplate(f *testing.F)  { fuzzRoute(f, http.MethodPost, "/templates") }
func FuzzDeleteTemplate(f *testing.F)  { fuzzRoute(f, http.MethodDelete, "/templates/{id}") }

func FuzzListRuns(f *testing.F)    { fuzzRoute(f, http.MethodGet, "/workflows/{id}/runs") }
func FuzzGetRun(f *testing.F)      { fuzzRoute(f, http.MethodGet, "/runs/{id}") }
func FuzzRunEvents(f *testing.F)   { fuzzRoute(f, http.MethodGet, "/runs/{id}/events") }
func FuzzListNotices(f *testing.F) { fuzzRoute(f, http.MethodGet, "/notices") }
func FuzzNoticeSeen(f *testing.F)  { fuzzRoute(f, http.MethodPost, "/notices/{id}/seen") }

func FuzzAdminUsers(f *testing.F)       { fuzzRoute(f, http.MethodGet, "/admin/users") }
func FuzzAdminUser(f *testing.F)        { fuzzRoute(f, http.MethodGet, "/admin/users/{id}") }
func FuzzAdminDisableUser(f *testing.F) { fuzzRoute(f, http.MethodPost, "/admin/users/{id}/disable") }
func FuzzAdminEnableUser(f *testing.F)  { fuzzRoute(f, http.MethodPost, "/admin/users/{id}/enable") }
func FuzzAdminBanUser(f *testing.F)     { fuzzRoute(f, http.MethodPost, "/admin/users/{id}/ban") }
func FuzzAdminLiftBan(f *testing.F)     { fuzzRoute(f, http.MethodPost, "/admin/users/{id}/lift-ban") }
func FuzzAdminSendEmail(f *testing.F)   { fuzzRoute(f, http.MethodPost, "/admin/users/{id}/emails") }
func FuzzAdminServices(f *testing.F)    { fuzzRoute(f, http.MethodGet, "/admin/services") }
func FuzzAdminDisableService(f *testing.F) {
	fuzzRoute(f, http.MethodPost, "/admin/services/{id}/disable")
}
func FuzzAdminEnableService(f *testing.F) {
	fuzzRoute(f, http.MethodPost, "/admin/services/{id}/enable")
}
func FuzzAdminAudit(f *testing.F) { fuzzRoute(f, http.MethodGet, "/admin/audit") }

func FuzzHook(f *testing.F)        { fuzzRoute(f, http.MethodPost, "/hooks/{service}") }
func FuzzHealth(f *testing.F)      { fuzzRoute(f, http.MethodGet, "/health") }
func FuzzAbout(f *testing.F)       { fuzzRoute(f, http.MethodGet, "/about.json") }
func FuzzOpenAPIJSON(f *testing.F) { fuzzRoute(f, http.MethodGet, "/openapi.json") }
func FuzzOpenAPI(f *testing.F)     { fuzzRoute(f, http.MethodGet, "/openapi.yaml") }
func FuzzDocs(f *testing.F)        { fuzzRoute(f, http.MethodGet, "/docs") }
