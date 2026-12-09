package usecases

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/auth"
	"github.com/lyzer-px/AREA/server/internal/mail"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/repositories"
)

const testPublicURL = "http://web.test"

// store is an in-memory USERS and ACCOUNT_TOKENS, behind the repository interfaces of Accounts.
type store struct {
	mu     sync.Mutex
	users  []*models.User
	tokens []*models.AccountToken
}

type fakeTx struct{}

func (fakeTx) InTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }

type fakeUsers struct{ *store }

func (s fakeUsers) Create(_ context.Context, u *models.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, o := range s.users {
		if strings.EqualFold(o.Username, u.Username) || strings.EqualFold(o.Email, u.Email) {
			return repositories.ErrDuplicate
		}
	}
	c := *u
	s.users = append(s.users, &c)
	return nil
}

func (s fakeUsers) ByEmail(_ context.Context, email string) (*models.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, u := range s.users {
		if strings.EqualFold(u.Email, email) {
			c := *u
			return &c, nil
		}
	}
	return nil, repositories.ErrNotFound
}

type fakeTokens struct{ *store }

func (s fakeTokens) Create(_ context.Context, userID uuid.UUID, purpose string, hash []byte, expiresAt time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tokens = append(s.tokens, &models.AccountToken{ID: uuid.New(), UserID: userID, Purpose: purpose, TokenHash: hash, ExpiresAt: expiresAt})
	return nil
}

// newTestAccounts returns Accounts on an empty store, a fake mailer, a clock the test moves, and the logs.
func newTestAccounts(t *testing.T, existing ...models.User) (*Accounts, *store, *mail.Fake, *time.Time, *bytes.Buffer) {
	t.Helper()
	s := &store{}
	for _, u := range existing {
		c := u
		s.users = append(s.users, &c)
	}
	fake := &mail.Fake{}
	var logs bytes.Buffer
	a := NewAccounts(fakeTx{}, fakeUsers{s}, fakeTokens{s}, fake, slog.New(slog.NewJSONHandler(&logs, nil)), testPublicURL)
	now := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	a.now = func() time.Time { return now }
	return a, s, fake, &now, &logs
}

func existingUser(username, email, state string) models.User {
	return models.User{ID: uuid.New(), Username: username, Email: email, Role: models.RoleUser, State: state, Language: models.LanguageEN}
}

const goodPassword = "correct horse battery staple"

func TestRegister(t *testing.T) {
	tests := []struct {
		name                      string
		existing                  []models.User
		mailErr                   error
		username, email, password string
		wantCode                  string   // the use case error's code; empty: no error
		wantFields                []string // with invalid_input
		wantUsers                 int
		wantMails                 []string // template of each email sent
	}{
		{name: "new account", username: "jmk", email: " jm@example.com ", password: goodPassword, wantUsers: 1, wantMails: []string{"confirm_email"}},
		{name: "email of an account, other case", existing: []models.User{existingUser("ada", "jm@example.com", models.StateActive)},
			username: "jmk", email: "JM@Example.com", password: goodPassword, wantUsers: 1, wantMails: []string{"account_exists"}},
		{name: "email of a disabled account", existing: []models.User{existingUser("ada", "jm@example.com", models.StateDisabled)},
			username: "jmk", email: "jm@example.com", password: goodPassword, wantUsers: 1, wantMails: []string{"account_exists"}},
		{name: "email of a banned account", existing: []models.User{existingUser("ada", "jm@example.com", models.StateBanned)},
			username: "jmk", email: "jm@example.com", password: goodPassword, wantUsers: 1},
		{name: "username taken, other case", existing: []models.User{existingUser("JMK", "other@example.com", models.StateActive)},
			username: "jmk", email: "jm@example.com", password: goodPassword, wantCode: "username_taken", wantUsers: 1},
		{name: "three bad fields", username: "ab", email: "not-an-email", password: "short",
			wantCode: "invalid_input", wantFields: []string{"body.username", "body.email", "body.password"}},
		{name: "mail server down", mailErr: errors.New("connection refused"), username: "jmk", email: "jm@example.com", password: goodPassword, wantUsers: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			a, s, fake, _, _ := newTestAccounts(t, tc.existing...)
			fake.Err = tc.mailErr
			err := a.Register(context.Background(), tc.username, tc.email, tc.password)

			var ue *Error
			if tc.wantCode == "" && err != nil || tc.wantCode != "" && (!errors.As(err, &ue) || ue.Code != tc.wantCode) {
				t.Fatalf("error = %v, want code %q", err, tc.wantCode)
			}
			if ue != nil && len(tc.wantFields) > 0 {
				var got []string
				for _, f := range ue.Fields {
					got = append(got, f.Location)
				}
				if strings.Join(got, ",") != strings.Join(tc.wantFields, ",") {
					t.Errorf("fields = %v, want %v", got, tc.wantFields)
				}
			}
			if len(s.users) != tc.wantUsers {
				t.Errorf("%d users, want %d", len(s.users), tc.wantUsers)
			}
			var templates []string
			for _, m := range fake.Messages() {
				templates = append(templates, m.Template)
			}
			if strings.Join(templates, ",") != strings.Join(tc.wantMails, ",") {
				t.Errorf("emails %v, want %v", templates, tc.wantMails)
			}
		})
	}
}

// A new account is unconfirmed, and its email carries a link whose token is stored as a hash only.
func TestRegisterNewAccount(t *testing.T) {
	a, s, fake, now, logs := newTestAccounts(t)
	if err := a.Register(context.Background(), "JmK", "jm@example.com", goodPassword); err != nil {
		t.Fatal(err)
	}
	u := s.users[0]
	if u.ConfirmedAt != nil || u.Role != models.RoleUser || u.State != models.StateActive || u.Language != models.LanguageEN || u.Username != "JmK" {
		t.Fatalf("user %+v: want an active, unconfirmed user, in English, with the username as typed", u)
	}
	if ok, _, err := auth.VerifyPassword(context.Background(), goodPassword, *u.PasswordHash); !ok || err != nil {
		t.Fatalf("the stored hash does not match the password: %v", err)
	}
	if len(s.tokens) != 1 || s.tokens[0].Purpose != models.PurposeConfirmEmail || s.tokens[0].UserID != u.ID || !s.tokens[0].ExpiresAt.Equal(now.Add(24*time.Hour)) {
		t.Fatalf("tokens %+v: want one confirm_email token of the user, for 24 hours", s.tokens)
	}

	msgs := fake.Messages()
	if len(msgs) != 1 || msgs[0].To != "jm@example.com" || msgs[0].Lang != models.LanguageEN {
		t.Fatalf("emails %+v: want one to jm@example.com, in English", msgs)
	}
	link, err := url.Parse(msgs[0].Data.(emailData).Link)
	if err != nil || link.Scheme+"://"+link.Host+link.Path != testPublicURL+"/confirm" {
		t.Fatalf("link %v: want %s/confirm?token=…", link, testPublicURL)
	}
	token := link.Query().Get("token")
	if !bytes.Equal(auth.HashToken(token), s.tokens[0].TokenHash) {
		t.Error("the link's token is not the one whose hash is stored")
	}
	if strings.Contains(logs.String(), goodPassword) || strings.Contains(logs.String(), token) {
		t.Errorf("logs %s contain the password or the token", logs)
	}
}

// One account email per address per minute: registering a taken email again does not flood its owner.
func TestRegisterSendsOneEmailPerMinute(t *testing.T) {
	a, _, fake, now, _ := newTestAccounts(t, existingUser("ada", "jm@example.com", models.StateActive))
	register := func() {
		t.Helper()
		if err := a.Register(context.Background(), "jmk", "JM@example.com", goodPassword); err != nil {
			t.Fatal(err)
		}
	}
	register()
	*now = now.Add(59 * time.Second)
	register()
	if n := len(fake.Messages()); n != 1 {
		t.Fatalf("%d emails within a minute, want 1", n)
	}
	*now = now.Add(time.Second)
	register()
	if n := len(fake.Messages()); n != 2 {
		t.Fatalf("%d emails after a minute, want 2", n)
	}
}

func TestRegisterWaitsForTheContext(t *testing.T) {
	a, s, _, _, _ := newTestAccounts(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := a.Register(ctx, "jmk", "jm@example.com", goodPassword); !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	if len(s.users) != 0 {
		t.Error("a user was created")
	}
}

func TestPerAddress(t *testing.T) {
	start := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	l := &perAddress{interval: time.Minute, last: map[string]time.Time{}}
	steps := []struct {
		name    string
		address string
		after   time.Duration // since start
		want    bool
	}{
		{"first email", "jm@example.com", 0, true},
		{"same address, other case", "JM@example.com", 30 * time.Second, false},
		{"another address", "ada@example.com", 30 * time.Second, true},
		{"a minute later", "jm@example.com", time.Minute, true},
		{"right after", "jm@example.com", time.Minute + time.Second, false},
	}
	for _, s := range steps { // the rows run in order: each depends on the ones before
		if got := l.allow(s.address, start.Add(s.after)); got != s.want {
			t.Fatalf("%s: allow = %v, want %v", s.name, got, s.want)
		}
	}
	l.allow("other@example.com", start.Add(2*time.Minute)) // the next prune: ada's entry is 90 s old
	if _, ok := l.last["ada@example.com"]; ok {
		t.Error("an entry older than the interval was kept after a prune")
	}
}
