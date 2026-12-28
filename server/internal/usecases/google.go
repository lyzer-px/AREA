package usecases

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/auth"
	"github.com/lyzer-px/AREA/server/internal/mail"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/oauth"
	"github.com/lyzer-px/AREA/server/internal/repositories"
)

// GoogleIdentity is Google's side of the flow (oauth.Google): its sign-in page, then the code exchange and the ID
// token check.
type GoogleIdentity interface {
	AuthURL(state, verifier, nonce string) string
	Identify(ctx context.Context, code, verifier, nonce string) (oauth.Claims, error)
}

// GoogleUserRepository is what Google sign-in needs from USERS.
type GoogleUserRepository interface {
	Create(ctx context.Context, u *models.User) error
	ByEmail(ctx context.Context, email string) (*models.User, error)
	ByUsername(ctx context.Context, username string) (*models.User, error)
	ByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// GoogleIdentityRepository is GOOGLE_IDENTITIES.
type GoogleIdentityRepository interface {
	BySubject(ctx context.Context, subject string) (*models.GoogleIdentity, error)
	Create(ctx context.Context, userID uuid.UUID, subject, email string, now time.Time) error
}

// GoogleSignIn is sign-in with Google (UC-A4).
type GoogleSignIn struct {
	tx         Transactor
	users      GoogleUserRepository
	identities GoogleIdentityRepository
	sessions   SessionRepository
	google     GoogleIdentity
	mail       mail.Mailer
	log        *slog.Logger
	publicURL  string
	now        func() time.Time // replaced in tests
}

// NewGoogleSignIn returns Google sign-in. publicURL is the web client, for the link in the 6b email.
func NewGoogleSignIn(tx Transactor, users GoogleUserRepository, identities GoogleIdentityRepository, sessions SessionRepository,
	google GoogleIdentity, mailer mail.Mailer, log *slog.Logger, publicURL string) *GoogleSignIn {
	return &GoogleSignIn{tx: tx, users: users, identities: identities, sessions: sessions, google: google,
		mail: mailer, log: log, publicURL: publicURL, now: time.Now}
}

// Begin starts a web sign-in (UC-A4 step 2): a new state, PKCE verifier and nonce, kept in the flow's cookie, and
// Google's page to send the visitor to.
func (u *GoogleSignIn) Begin() (authURL string, st oauth.FlowState) {
	st = oauth.FlowState{State: oauth.RandomString(32), Verifier: oauth.NewVerifier(), Nonce: oauth.RandomString(32),
		Flow: oauth.FlowSignIn, Client: "web"}
	return u.google.AuthURL(st.State, st.Verifier, st.Nonce), st
}

// WithGoogle carries out UC-A4 from step 5: the code is exchanged and the ID token checked, then the account is
// found, created or linked, and a session opened, in one transaction (3.5). The 6b email goes after the commit.
// Refusals: Forbidden account_unavailable (6e, 7a) or google_email_unverified (6d). Any other error is a refused
// token, a failed exchange or an outage.
func (u *GoogleSignIn) WithGoogle(ctx context.Context, code, verifier, nonce string) (*Session, string, error) {
	claims, err := u.google.Identify(ctx, code, verifier, nonce)
	if err != nil {
		return nil, "", err
	}
	claims.Email = strings.TrimSpace(claims.Email)
	if ValidateEmail(claims.Email) != nil {
		return nil, "", errors.New("google sign-in: the Google email is not a usable address")
	}
	var session *Session
	var token string
	var linked bool
	open := func(ctx context.Context) error {
		now := u.now()
		user, l, err := u.findOrCreate(ctx, claims, now)
		if err != nil {
			return err
		}
		if user.State != models.StateActive || user.ConfirmedAt == nil {
			return Forbidden("account_unavailable") // 7a
		}
		var tokenHash []byte
		token, tokenHash = auth.NewToken()
		s, err := u.sessions.Create(ctx, user.ID, tokenHash, now)
		if err != nil {
			return err
		}
		session, linked = &Session{Session: *s, User: user}, l
		return nil
	}
	err = u.tx.InTx(ctx, open)
	if errors.Is(err, repositories.ErrDuplicate) {
		// Another sign-in with the same Google account, or for the same username, committed first: once more, it
		// now finds that account.
		err = u.tx.InTx(ctx, open)
	}
	if err != nil {
		return nil, "", err
	}
	if linked { // 6b
		u.send(ctx, session.User)
	}
	return session, token, nil
}

// findOrCreate follows the account-finding flowchart of 3.5 (UC-A4 6a to 6e, RG5 to RG7). linked is true when an
// existing local account was linked (6b).
func (u *GoogleSignIn) findOrCreate(ctx context.Context, c oauth.Claims, now time.Time) (*models.User, bool, error) {
	identity, err := u.identities.BySubject(ctx, c.Subject)
	switch {
	case err == nil:
		user, err := u.users.ByID(ctx, identity.UserID)
		return user, false, err
	case !errors.Is(err, repositories.ErrNotFound):
		return nil, false, err
	}

	existing, err := u.users.ByEmail(ctx, c.Email)
	switch {
	case errors.Is(err, repositories.ErrNotFound):
	case err != nil:
		return nil, false, err
	case existing.State == models.StateBanned:
		return nil, false, Forbidden("account_unavailable") // 6e
	case existing.ConfirmedAt == nil: // 6c: nobody ever signed in to it
		if err := u.users.Delete(ctx, existing.ID); err != nil {
			return nil, false, err
		}
	case !c.EmailVerified:
		return nil, false, Forbidden("google_email_unverified") // 6d
	default: // 6b
		if err := u.identities.Create(ctx, existing.ID, c.Subject, c.Email, now); err != nil {
			return nil, false, err
		}
		return existing, true, nil
	}

	// 6a: a confirmed account with no password.
	username, err := usernameFromEmail(c.Email, func(name string) (bool, error) {
		_, err := u.users.ByUsername(ctx, name)
		if errors.Is(err, repositories.ErrNotFound) {
			return false, nil
		}
		return err == nil, err
	})
	if err != nil {
		return nil, false, err
	}
	user := &models.User{
		ID: uuid.New(), Username: username, Email: c.Email, Role: models.RoleUser, State: models.StateActive,
		ConfirmedAt: &now,
		Language:    models.LanguageEN, // English only (decided on 2026-12-09, AREA-288)
	}
	if err := u.users.Create(ctx, user); err != nil {
		return nil, false, err
	}
	if err := u.identities.Create(ctx, user.ID, c.Subject, c.Email, now); err != nil {
		return nil, false, err
	}
	return user, false, nil
}

// usernameFromEmail makes the username of an account created with Google (UC-A4 6a): the part before the @, cut at
// the first +, without the characters the username rules forbid, cut to 30; "user" is added when that leaves fewer
// than 3 characters; then 2, 3… is added while the name is taken, cutting so the total stays at 30.
func usernameFromEmail(email string, taken func(string) (bool, error)) (string, error) {
	local := email[:max(strings.LastIndex(email, "@"), 0)]
	local, _, _ = strings.Cut(local, "+")
	base := strings.Map(func(r rune) rune {
		if isUsernameChar(r) {
			return r
		}
		return -1
	}, local)
	base = base[:min(len(base), usernameMax)] // ASCII only, so bytes are characters
	if utf8.RuneCountInString(base) < usernameMin {
		base += "user"
	}
	name := base
	for n := 2; ; n++ {
		t, err := taken(name)
		if err != nil || !t {
			return name, err
		}
		suffix := strconv.Itoa(n)
		name = base[:min(len(base), usernameMax-len(suffix))] + suffix
	}
}

// send emails the owner of an account Google sign-in was just linked to (6b). A failure is logged, not returned.
func (u *GoogleSignIn) send(ctx context.Context, to *models.User) {
	data := emailData{Username: to.Username, ResetLink: u.publicURL + "/forgot-password"}
	if err := u.mail.Send(context.WithoutCancel(ctx), to.Email, "google_linked", to.Language, data); err != nil {
		u.log.WarnContext(ctx, "account email not sent", "template", "google_linked", "user_id", to.ID, "error", err)
	}
}
