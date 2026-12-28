package usecases

import (
	"bytes"
	"context"
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/lyzer-px/AREA/server/internal/auth"
	"github.com/lyzer-px/AREA/server/internal/mail"
	"github.com/lyzer-px/AREA/server/internal/models"
)

const newPassword = "a brand new long passphrase"

// confirmedUser is jmk, confirmed and active, with goodPassword unless google is set (no password, RG5).
func confirmedUser(t *testing.T, google bool) models.User {
	t.Helper()
	u := existingUser("jmk", "jm@example.com", models.StateActive)
	confirmed := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	u.ConfirmedAt = &confirmed
	if !google {
		hash, err := auth.HashPassword(context.Background(), goodPassword)
		if err != nil {
			t.Fatal(err)
		}
		u.PasswordHash = &hash
	}
	return u
}

// resetLink is the link of the last email, checked to open the web client's reset page.
func resetLink(t *testing.T, fake *mail.Fake) (template, token string) {
	t.Helper()
	msgs := fake.Messages()
	if len(msgs) == 0 {
		t.Fatal("no email sent")
	}
	last := msgs[len(msgs)-1]
	link, err := url.Parse(last.Data.(emailData).Link)
	if err != nil || link.Scheme+"://"+link.Host+link.Path != testPublicURL+"/reset-password" {
		t.Fatalf("link %v: want %s/reset-password?token=…", link, testPublicURL)
	}
	return last.Template, link.Query().Get("token")
}

// Cases 1 to 3: which accounts get an email, and which one.
func TestRequestPasswordReset(t *testing.T) {
	tests := []struct {
		name         string
		email        string
		google       bool
		state        string
		unconfirmed  bool
		wantTemplate string // empty: no email
	}{
		{name: "confirmed account", email: "jm@example.com", state: models.StateActive, wantTemplate: "reset_password"},
		{name: "other case, spaces", email: " JM@Example.com ", state: models.StateActive, wantTemplate: "reset_password"},
		{name: "Google only: the link adds a password (3b)", email: "jm@example.com", google: true, state: models.StateActive, wantTemplate: "reset_password_google"},
		{name: "unknown email (3a)", email: "nobody@example.com", state: models.StateActive},
		{name: "unconfirmed account", email: "jm@example.com", state: models.StateActive, unconfirmed: true},
		{name: "disabled account", email: "jm@example.com", state: models.StateDisabled},
		{name: "banned account", email: "jm@example.com", state: models.StateBanned},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u := confirmedUser(t, tc.google)
			u.State = tc.state
			if tc.unconfirmed {
				u.ConfirmedAt = nil
			}
			a, s, fake, now, logs := newTestAccounts(t, u)

			if err := a.RequestPasswordReset(context.Background(), tc.email); err != nil {
				t.Fatalf("error = %v, want nil for any email", err)
			}
			if tc.wantTemplate == "" {
				if len(fake.Messages()) != 0 || len(s.tokens) != 0 {
					t.Fatalf("emails %+v, tokens %d: want none", fake.Messages(), len(s.tokens))
				}
				return
			}
			msgs := fake.Messages()
			if len(msgs) != 1 || msgs[0].To != "jm@example.com" || msgs[0].Data.(emailData).Username != "jmk" {
				t.Fatalf("emails %+v: want one to jm@example.com, with the username", msgs)
			}
			template, token := resetLink(t, fake)
			if template != tc.wantTemplate {
				t.Errorf("template %s, want %s", template, tc.wantTemplate)
			}
			if len(s.tokens) != 1 || s.tokens[0].Purpose != models.PurposeResetPassword || !s.tokens[0].ExpiresAt.Equal(now.Add(time.Hour)) ||
				!bytes.Equal(s.tokens[0].TokenHash, auth.HashToken(token)) {
				t.Fatalf("tokens %+v: want one reset_password token for 1 hour, whose hash is the link's", s.tokens)
			}
			if strings.Contains(logs.String(), token) {
				t.Error("the token reached the log")
			}
		})
	}
}

// Case 4: one reset email per address per minute; a newer link ends the older one. The limit is per kind: a reset
// email goes out right after another account email.
func TestRequestPasswordResetOncePerMinute(t *testing.T) {
	ctx := context.Background()
	a, s, fake, now, _ := newTestAccounts(t, confirmedUser(t, false))

	// The "account exists" email (a confirmation-kind email) does not hold the reset email back.
	if err := a.Register(ctx, "other", "jm@example.com", goodPassword); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := a.RequestPasswordReset(ctx, "jm@example.com"); err != nil {
			t.Fatal(err)
		}
		*now = now.Add(30 * time.Second)
	}
	if msgs := fake.Messages(); len(msgs) != 2 || msgs[0].Template != "account_exists" || msgs[1].Template != "reset_password" || len(s.tokens) != 1 {
		t.Fatalf("emails %+v, tokens %d: want account_exists then one reset_password, one token", msgs, len(s.tokens))
	}
	_, first := resetLink(t, fake)

	*now = now.Add(time.Second) // 61 s after the first request
	if err := a.RequestPasswordReset(ctx, "jm@example.com"); err != nil {
		t.Fatal(err)
	}
	_, second := resetLink(t, fake)
	if len(fake.Messages()) != 3 || second == first {
		t.Fatalf("want a second reset email with a new link, got %d emails", len(fake.Messages()))
	}
	if _, err := a.ResetPassword(ctx, first, newPassword); !hasCode(err, "link_invalid") {
		t.Errorf("the first link: error = %v, want link_invalid", err)
	}
	if _, err := a.ResetPassword(ctx, second, newPassword); err != nil {
		t.Errorf("the second link: error = %v", err)
	}
}

func hasCode(err error, code string) bool {
	var ue *Error
	return errors.As(err, &ue) && ue.Code == code
}

// Cases 5, 6, 7, 9, 10 and 12, on the use case: what a reset changes, and which links it refuses.
func TestResetPassword(t *testing.T) {
	tests := []struct {
		name     string
		token    string        // "emailed": the link's token; "confirm": a confirm_email token; else sent as is
		before   int           // resets with the same token before this one
		after    time.Duration // time since the request
		wantCode string
	}{
		{name: "fresh link", token: "emailed"},
		{name: "just before expiry", token: "emailed", after: time.Hour - time.Second},
		{name: "used twice (case 9)", token: "emailed", before: 1, wantCode: "link_invalid"},
		{name: "past 1 hour (case 10)", token: "emailed", after: time.Hour, wantCode: "link_expired"},
		{name: "unknown token", token: strings.Repeat("A", 43), wantCode: "link_invalid"},
		{name: "confirm_email token (case 12)", token: "confirm", wantCode: "link_invalid"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			u := confirmedUser(t, false)
			a, s, fake, now, logs := newTestAccounts(t, u)
			s.sessions[u.ID] = 2
			s.locks["jmk"] = true
			if err := a.RequestPasswordReset(ctx, "jm@example.com"); err != nil {
				t.Fatal(err)
			}
			_, token := resetLink(t, fake)
			switch tc.token {
			case "emailed":
			case "confirm":
				var hash []byte
				token, hash = auth.NewToken()
				_ = fakeTokens{s}.Create(ctx, u.ID, models.PurposeConfirmEmail, hash, now.Add(24*time.Hour))
			default:
				token = tc.token
			}
			for range tc.before {
				if _, err := a.ResetPassword(ctx, token, newPassword); err != nil {
					t.Fatal(err)
				}
				s.sessions[u.ID] = 1 // signed in again since
			}
			*now = now.Add(tc.after)

			closed, err := a.ResetPassword(ctx, token, "yet another long passphrase")
			if tc.wantCode != "" {
				if !hasCode(err, tc.wantCode) {
					t.Fatalf("error = %v, want code %s", err, tc.wantCode)
				}
				if s.sessions[u.ID] == 0 {
					t.Error("a refused reset closed the sessions")
				}
				return
			}
			if err != nil || closed != 2 {
				t.Fatalf("ResetPassword = %d, %v; want 2 sessions closed", closed, err)
			}
			stored := s.users[0].PasswordHash
			if ok, _, _ := auth.VerifyPassword(ctx, "yet another long passphrase", *stored); !ok {
				t.Error("the new password is not stored")
			}
			if ok, _, _ := auth.VerifyPassword(ctx, goodPassword, *stored); ok {
				t.Error("the old password still matches")
			}
			if s.sessions[u.ID] != 0 || s.locks["jmk"] {
				t.Errorf("sessions %d, locked %v: want none and unlocked (RG11, RG41)", s.sessions[u.ID], s.locks["jmk"])
			}
			if s.tokens[0].UsedAt == nil {
				t.Error("the token is not marked used")
			}
			if !strings.Contains(logs.String(), `"sessions_closed":2`) || strings.Contains(logs.String(), "yet another") {
				t.Errorf("log %s: want sessions_closed, never the password", logs)
			}
		})
	}
}

// Case 11 (7b): a password that breaks a rule is reported at body.new_password, and the link stays usable.
func TestResetPasswordBadPasswordKeepsTheLink(t *testing.T) {
	ctx := context.Background()
	a, s, fake, _, _ := newTestAccounts(t, confirmedUser(t, false))
	if err := a.RequestPasswordReset(ctx, "jm@example.com"); err != nil {
		t.Fatal(err)
	}
	_, token := resetLink(t, fake)
	for _, tc := range []struct{ password, reason string }{
		{"8 chars!", "too_short"},
		{"jmk is my long passphrase", "contains_username"},
	} {
		_, err := a.ResetPassword(ctx, token, tc.password)
		var ue *Error
		if !errors.As(err, &ue) || ue.Code != "invalid_input" || len(ue.Fields) != 1 ||
			ue.Fields[0] != (FieldError{Location: "body.new_password", Message: tc.reason}) {
			t.Fatalf("%q: error = %v, want invalid_input at body.new_password: %s", tc.password, err, tc.reason)
		}
	}
	if s.tokens[0].UsedAt != nil {
		t.Fatal("a refused password used the link")
	}
	if _, err := a.ResetPassword(ctx, token, newPassword); err != nil {
		t.Fatalf("the same link with a good password: %v", err)
	}
}
