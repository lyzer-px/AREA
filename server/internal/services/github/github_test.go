package github

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lyzer-px/AREA/server/internal/catalog"
)

const token = "gho_secret"

// fakeGitHub answers with status and body, and records the last request.
type fakeGitHub struct {
	status                       int
	body                         string
	calls                        int
	method, path, auth, received string
}

func (f *fakeGitHub) start(t *testing.T) *Service {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.calls++
		f.method, f.path, f.auth = r.Method, r.URL.Path, r.Header.Get("Authorization")
		data, _ := io.ReadAll(r.Body)
		f.received = string(data)
		w.WriteHeader(f.status)
		_, _ = w.Write([]byte(f.body))
	}))
	t.Cleanup(srv.Close)
	return New("client-id", "client-secret", srv.URL)
}

func TestCreateIssue(t *testing.T) {
	f := &fakeGitHub{status: http.StatusCreated, body: `{"number":7,"html_url":"https://github.com/o/r/issues/7"}`}
	out, err := f.start(t).createIssue(context.Background(), token, catalog.Values{"repository": "o/r", "title": "Bug"})
	if err != nil {
		t.Fatal(err)
	}
	if out["issue_number"] != int64(7) || out["issue_url"] != "https://github.com/o/r/issues/7" {
		t.Errorf("out = %v", out)
	}
	if f.method != http.MethodPost || f.path != "/repos/o/r/issues" || f.auth != "Bearer "+token {
		t.Errorf("request = %s %s, auth %q", f.method, f.path, f.auth)
	}
}

func TestAddComment(t *testing.T) {
	f := &fakeGitHub{status: http.StatusCreated, body: `{"html_url":"u"}`}
	in := catalog.Values{"repository": "o/r", "issue_number": int64(7), "body": "hi"}
	out, err := f.start(t).addComment(context.Background(), token, in)
	if err != nil || out["comment_url"] != "u" || f.path != "/repos/o/r/issues/7/comments" {
		t.Errorf("out = %v, err = %v, path = %s", out, err, f.path)
	}
}

func TestRefusesBeforeSending(t *testing.T) {
	for _, tc := range []struct{ repo, title, field string }{
		{"", "t", "repository"},
		{"noslash", "t", "repository"},
		{"o/..", "t", "repository"},
		{"o/r/../../user", "t", "repository"},
		{"o/r?x=1", "t", "repository"},
		{"o/r", " ", "title"},
		{"o/r", strings.Repeat("é", MaxTitle+1), "title"},
	} {
		f := &fakeGitHub{status: http.StatusCreated}
		_, err := f.start(t).createIssue(context.Background(), token, catalog.Values{"repository": tc.repo, "title": tc.title})
		var fe *catalog.FieldError
		if !errors.As(err, &fe) || fe.Field != tc.field || f.calls != 0 {
			t.Errorf("%q: err = %v, %d calls", tc.repo, err, f.calls)
		}
	}
}

func TestRefusalHidesTheToken(t *testing.T) {
	f := &fakeGitHub{status: http.StatusNotFound, body: `{"message":"Not Found"}`}
	_, err := f.start(t).createIssue(context.Background(), token, catalog.Values{"repository": "o/r", "title": "t"})
	var se *catalog.ServiceError
	if !errors.As(err, &se) || se.Status != http.StatusNotFound || strings.Contains(err.Error(), token) {
		t.Errorf("err = %v", err)
	}
}

func TestAccount(t *testing.T) {
	f := &fakeGitHub{status: http.StatusOK, body: `{"id":42,"login":"octocat"}`}
	acc, err := f.start(t).OAuth().Account(context.Background(), catalog.TokenResponse{AccessToken: token})
	if err != nil || acc != (catalog.Account{ID: "42", Name: "octocat", Credential: token}) {
		t.Errorf("account = %+v, err = %v", acc, err)
	}
}

func TestRevoke(t *testing.T) {
	for _, tc := range []struct {
		status int
		ok     bool
	}{{http.StatusNoContent, true}, {http.StatusNotFound, true}, {http.StatusUnprocessableEntity, false}} {
		f := &fakeGitHub{status: tc.status}
		err := f.start(t).OAuth().Revoke(context.Background(), token)
		if (err == nil) != tc.ok {
			t.Errorf("status %d: err = %v", tc.status, err)
		}
		if f.method != http.MethodDelete || f.path != "/applications/client-id/grant" ||
			!strings.HasPrefix(f.auth, "Basic ") || f.received != `{"access_token":"gho_secret"}` {
			t.Errorf("request = %s %s %s", f.method, f.path, f.received)
		}
	}
}

// The registry accepts the service.
func TestRegisters(t *testing.T) {
	if _, err := catalog.NewRegistry(New("", "", BaseURL)); err != nil {
		t.Fatal(err)
	}
}
