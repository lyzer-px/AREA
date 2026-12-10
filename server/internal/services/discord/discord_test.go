package discord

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
	"sync/atomic"
	"testing"

	"github.com/lyzer-px/AREA/server/internal/catalog"
)

const (
	hookID    = "1234567890"
	hookToken = "wh-secret-token_ABC"
	cred      = hookID + "/" + hookToken
)

// fakeDiscord answers with status and body, and records the last request.
type fakeDiscord struct {
	status   int
	body     string
	calls    atomic.Int32
	method   string
	path     string
	query    string
	auth     string
	received []byte
}

func (f *fakeDiscord) start(t *testing.T) *Service {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.calls.Add(1)
		f.method, f.path, f.query, f.auth = r.Method, r.URL.Path, r.URL.RawQuery, r.Header.Get("Authorization")
		f.received, _ = io.ReadAll(r.Body)
		w.WriteHeader(f.status)
		_, _ = w.Write([]byte(f.body))
	}))
	t.Cleanup(srv.Close)
	return New("client-id", "client-secret", srv.URL)
}

func sendMessage(s *Service) catalog.ReactionFunc {
	for _, r := range s.Reactions() {
		if r.ID == "send_message" {
			return r.Run
		}
	}
	panic("no send_message")
}

// Case 5: the message sent, and the id published.
func TestSendMessage(t *testing.T) {
	f := &fakeDiscord{status: http.StatusOK, body: `{"id":"9988","content":"hi"}`}
	out, err := sendMessage(f.start(t))(context.Background(), cred, catalog.Values{"text": "hi @everyone"})
	if err != nil {
		t.Fatal(err)
	}
	if out["message_id"] != "9988" {
		t.Errorf("message_id = %v, want 9988", out["message_id"])
	}
	if f.method != http.MethodPost || f.path != "/webhooks/"+hookID+"/"+hookToken || f.query != "wait=true" {
		t.Errorf("request = %s %s?%s", f.method, f.path, f.query)
	}
	var body map[string]any
	if err := json.Unmarshal(f.received, &body); err != nil {
		t.Fatal(err)
	}
	if body["content"] != "hi @everyone" {
		t.Errorf("content = %v", body["content"])
	}
	if p, _ := body["allowed_mentions"].(map[string]any); p == nil || len(p["parse"].([]any)) != 0 {
		t.Errorf("allowed_mentions = %v, want no mention parsed", body["allowed_mentions"])
	}
}

// Case 5: a text Discord would refuse fails before any request.
func TestSendMessageRefusesBeforeSending(t *testing.T) {
	tests := []struct {
		name, text, reason string
	}{
		{"2001 characters", strings.Repeat("é", MaxText+1), "too_long"},
		{"empty", "  ", "required"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := &fakeDiscord{status: http.StatusOK, body: `{"id":"1"}`}
			_, err := sendMessage(f.start(t))(context.Background(), cred, catalog.Values{"text": tc.text})
			var fe *catalog.FieldError
			if !errors.As(err, &fe) || fe.Field != "text" || fe.Reason != tc.reason {
				t.Fatalf("error = %v, want text: %s", err, tc.reason)
			}
			if f.calls.Load() != 0 {
				t.Errorf("%d requests sent, want none", f.calls.Load())
			}
		})
	}
	f := &fakeDiscord{status: http.StatusOK, body: `{"id":"1"}`}
	if _, err := sendMessage(f.start(t))(context.Background(), cred, catalog.Values{"text": strings.Repeat("é", MaxText)}); err != nil {
		t.Errorf("2000 characters: %v", err)
	}
}

// Case 6: Discord's refusals give its message and status, never the token or the URL, in the error or a log.
func TestErrorsHideTheToken(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		want   string
	}{
		{"unknown webhook", http.StatusNotFound, `{"message":"Unknown Webhook","code":10015}`, "Unknown Webhook"},
		{"rate limited", http.StatusTooManyRequests, `{"message":"You are being rate limited.","retry_after":1.5,"global":false}`, "rate limited"},
		{"no JSON", http.StatusBadGateway, `<html>`, "Bad Gateway"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := &fakeDiscord{status: tc.status, body: tc.body}
			_, err := sendMessage(f.start(t))(context.Background(), cred, catalog.Values{"text": "hi"})
			var se *catalog.ServiceError
			if !errors.As(err, &se) || se.Status != tc.status || !strings.Contains(se.Message, tc.want) {
				t.Fatalf("error = %v, want %d %q", err, tc.status, tc.want)
			}
			assertNoToken(t, err)
		})
	}
	t.Run("connection refused", func(t *testing.T) {
		srv := httptest.NewServer(http.NotFoundHandler())
		srv.Close()
		_, err := sendMessage(New("", "", srv.URL))(context.Background(), cred, catalog.Values{"text": "hi"})
		if err == nil {
			t.Fatal("no error")
		}
		assertNoToken(t, err)
	})
	t.Run("redirect refused", func(t *testing.T) {
		f := &fakeDiscord{status: http.StatusFound}
		_, err := sendMessage(f.start(t))(context.Background(), cred, catalog.Values{"text": "hi"})
		var se *catalog.ServiceError
		if !errors.As(err, &se) || se.Status != http.StatusFound {
			t.Fatalf("error = %v, want a refusal", err)
		}
	})
}

func assertNoToken(t *testing.T, err error) {
	t.Helper()
	var buf bytes.Buffer
	slog.New(slog.NewJSONHandler(&buf, nil)).Error("run failed", "err", err)
	for _, out := range []string{err.Error(), buf.String()} {
		if strings.Contains(out, hookToken) || strings.Contains(out, "/webhooks/") {
			t.Errorf("%q holds the token or the URL", out)
		}
	}
}

// Case 7: the credential is the webhook; neither the access nor the refresh token is kept.
func TestAccount(t *testing.T) {
	f := &fakeDiscord{status: http.StatusOK, body: `{"id":"42","username":"jmk"}`}
	s := f.start(t)
	extra := map[string]any{
		"refresh_token": "refresh-secret",
		"webhook":       map[string]any{"id": hookID, "token": hookToken, "channel_id": "777", "url": "https://discord.com/api/webhooks/x"},
	}
	acc, err := s.OAuth().Account(context.Background(), catalog.TokenResponse{AccessToken: "access-secret", Extra: func(k string) any { return extra[k] }})
	if err != nil {
		t.Fatal(err)
	}
	if acc != (catalog.Account{ID: "42", Name: "jmk", Credential: cred}) {
		t.Errorf("account = %+v", acc)
	}
	if f.path != "/users/@me" || f.auth != "Bearer access-secret" {
		t.Errorf("request = %s, auth %q", f.path, f.auth)
	}
	if strings.Contains(acc.Credential, "access-secret") || strings.Contains(acc.Credential, "refresh-secret") {
		t.Errorf("credential %q holds an OAuth token", acc.Credential)
	}

	_, err = s.OAuth().Account(context.Background(), catalog.TokenResponse{AccessToken: "a", Extra: func(string) any { return nil }})
	if err == nil {
		t.Error("no webhook in the response: want an error")
	}
}

func TestRevoke(t *testing.T) {
	for _, tc := range []struct {
		status int
		ok     bool
	}{{http.StatusNoContent, true}, {http.StatusNotFound, true}, {http.StatusInternalServerError, false}} {
		f := &fakeDiscord{status: tc.status}
		err := f.start(t).OAuth().Revoke(context.Background(), cred)
		if (err == nil) != tc.ok {
			t.Errorf("status %d: error = %v", tc.status, err)
		}
		if f.method != http.MethodDelete || f.path != "/webhooks/"+hookID+"/"+hookToken {
			t.Errorf("request = %s %s", f.method, f.path)
		}
	}
	if err := New("", "", BaseURL).OAuth().Revoke(context.Background(), "no-slash"); err == nil || strings.Contains(err.Error(), "no-slash") {
		t.Errorf("malformed credential: error = %v", err)
	}
}

func TestWebhookPathEscapes(t *testing.T) {
	p, err := webhookPath("1/../../users/@me")
	if err != nil {
		t.Fatal(err)
	}
	if p != "/webhooks/1/..%2F..%2Fusers%2F@me" {
		t.Errorf("path = %s", p)
	}
}
