package usecases

import (
	"context"
	"errors"
	"log/slog"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/lyzer-px/AREA/server/internal/auth"
	"github.com/lyzer-px/AREA/server/internal/mail"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/repositories"
)

// confirmLinkTTL is how long a confirmation link works (RG12).
const confirmLinkTTL = 24 * time.Hour

// mailInterval is the time between two account emails of one kind to one address (3.7 Limits).
const mailInterval = time.Minute

// The kinds of account email, each limited on its own: a reset is never held back by a confirmation (3.7 Limits).
const (
	mailConfirmation = "confirmation" // confirm_email, account_exists
	mailReset        = "reset"        // reset_password, reset_password_google
)

// Transactor opens the use case's transaction (3.2 Transactions).
type Transactor interface {
	InTx(ctx context.Context, fn func(context.Context) error) error
}

// UserRepository is what Accounts needs from USERS (L5).
type UserRepository interface {
	Create(ctx context.Context, u *models.User) error
	ByEmail(ctx context.Context, email string) (*models.User, error)
	ByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	Confirm(ctx context.Context, id uuid.UUID, now time.Time) error
	SetPasswordHash(ctx context.Context, id uuid.UUID, hash string) error
}

// AccountTokenRepository is what Accounts needs from ACCOUNT_TOKENS.
type AccountTokenRepository interface {
	Create(ctx context.Context, userID uuid.UUID, purpose string, hash []byte, expiresAt time.Time) error
	InvalidateFor(ctx context.Context, userID uuid.UUID, purpose string) error
	ByHash(ctx context.Context, purpose string, hash []byte) (*models.AccountToken, error)
	MarkUsed(ctx context.Context, id uuid.UUID, now time.Time) (bool, error)
}

// AccountSessionRepository is what Accounts needs from SESSIONS: a new password ends them all (RG11).
type AccountSessionRepository interface {
	DeleteAllFor(ctx context.Context, userID uuid.UUID) (int, error)
}

// AccountLockRepository is what Accounts needs from SIGN_IN_LOCKS: a password reset clears the lock (RG41).
type AccountLockRepository interface {
	Clear(ctx context.Context, username string) error
}

// Accounts carries out registration, confirmation and password reset (UC-A1, UC-A2, UC-A6).
type Accounts struct {
	tx        Transactor
	users     UserRepository
	tokens    AccountTokenRepository
	sessions  AccountSessionRepository
	locks     AccountLockRepository
	mail      mail.Mailer
	log       *slog.Logger
	publicURL string           // the web client, which the email links open (3.7 Tokens)
	now       func() time.Time // replaced in tests
	mailed    *perAddress
}

// NewAccounts returns the account use cases. publicURL is AREA_PUBLIC_URL.
func NewAccounts(tx Transactor, users UserRepository, tokens AccountTokenRepository, sessions AccountSessionRepository,
	locks AccountLockRepository, mailer mail.Mailer, log *slog.Logger, publicURL string) *Accounts {
	return &Accounts{
		tx: tx, users: users, tokens: tokens, sessions: sessions, locks: locks, mail: mailer, log: log, publicURL: publicURL,
		now:    time.Now,
		mailed: &perAddress{interval: mailInterval, last: map[string]time.Time{}},
	}
}

// emailData fills the account email templates.
type emailData struct {
	Username, Link, SignInLink, ResetLink string
}

// Register carries out UC-A1. A new account is created unconfirmed (RG4) and gets a confirmation link valid 24 hours.
// An email that already has an account gets the same answer and creates nothing (RG2): its owner is told by email,
// unless the account is banned (4d). Only a taken username (Conflict) and invalid fields (Invalid) are errors.
func (u *Accounts) Register(ctx context.Context, username, email, password string) error {
	email = strings.TrimSpace(email)
	var fields []FieldError
	for _, f := range []*FieldError{ValidateUsername(username), ValidateEmail(email), ValidatePassword(password, username, email)} {
		if f != nil {
			fields = append(fields, *f)
		}
	}
	if len(fields) > 0 {
		return Invalid("invalid_input", fields...)
	}

	// Hashed on every path, outside the transaction: an existing email takes as long as a new one (TH2).
	hash, err := auth.HashPassword(ctx, password)
	if err != nil {
		return err
	}
	token, tokenHash := auth.NewToken()
	now := u.now()
	user := &models.User{
		ID: uuid.New(), Username: username, Email: email, PasswordHash: &hash,
		Role: models.RoleUser, State: models.StateActive,
		Language: models.LanguageEN, // shortcut: English only (decided on 2026-12-09, against RG8); read the device's language here to follow it
	}
	var existing *models.User
	err = u.tx.InTx(ctx, func(ctx context.Context) error {
		found, err := u.users.ByEmail(ctx, email)
		if err == nil {
			existing = found
			return nil
		}
		if !errors.Is(err, repositories.ErrNotFound) {
			return err
		}
		if err := u.users.Create(ctx, user); err != nil {
			// shortcut: a unique violation on the email (two registrations of one new email at the same instant)
			// also lands here; telling it apart needs the constraint name from the repository.
			if errors.Is(err, repositories.ErrDuplicate) {
				return Conflict("username_taken")
			}
			return err
		}
		return u.tokens.Create(ctx, user.ID, models.PurposeConfirmEmail, tokenHash, now.Add(confirmLinkTTL))
	})
	if err != nil {
		return err
	}

	// After the commit (3.2 Transactions). shortcut: sent before answering, so a banned email answers faster.
	switch {
	case existing == nil:
		u.sendLimited(ctx, mailConfirmation, user, "confirm_email", emailData{Username: user.Username, Link: u.confirmLink(token)})
	case existing.State == models.StateBanned: // 4d: nothing is sent
	default:
		u.sendLimited(ctx, mailConfirmation, existing, "account_exists", emailData{
			Username: existing.Username, SignInLink: u.publicURL + "/sign-in", ResetLink: u.publicURL + "/forgot-password",
		})
	}
	return nil
}

// Confirm carries out UC-A2: the token of a confirmation link confirms its account, once (RG4, RG12, RG13).
func (u *Accounts) Confirm(ctx context.Context, token string) error {
	now := u.now()
	return u.tx.InTx(ctx, func(ctx context.Context) error {
		t, err := u.tokens.ByHash(ctx, models.PurposeConfirmEmail, auth.HashToken(token))
		if errors.Is(err, repositories.ErrNotFound) {
			return Invalid("link_invalid") // 3c, with no detail
		}
		if err != nil {
			return err
		}
		user, err := u.users.ByID(ctx, t.UserID)
		if err != nil {
			return err
		}
		switch {
		case user.ConfirmedAt != nil:
			return Conflict("already_confirmed") // 3b: the client links to sign-in
		case t.UsedAt != nil:
			return Invalid("link_invalid") // a newer link replaced it
		case !now.Before(t.ExpiresAt):
			return Invalid("link_expired") // 3a: the client offers a new link
		}
		used, err := u.tokens.MarkUsed(ctx, t.ID, now)
		if err != nil {
			return err
		}
		if !used {
			return Invalid("link_invalid") // a concurrent request used it first
		}
		return u.users.Confirm(ctx, user.ID, now)
	})
}

// ResendConfirmation carries out UC-A2 3a: a new link for an unconfirmed, active account, which ends the older ones.
// It returns nil for any email, so the answer does not tell which ones have an account (TH2); only an outage is an
// error. Within a minute of the last confirmation email to the address, nothing changes and the current link stays valid.
func (u *Accounts) ResendConfirmation(ctx context.Context, email string) error {
	user, token, err := u.replaceLink(ctx, mailConfirmation, email, models.PurposeConfirmEmail, confirmLinkTTL,
		func(found *models.User) bool { return found.ConfirmedAt == nil && found.State == models.StateActive })
	if err != nil || user == nil {
		return err
	}
	u.send(ctx, user, "confirm_email", emailData{Username: user.Username, Link: u.confirmLink(token)})
	return nil
}

// replaceLink gives the account of email a new link of purpose, valid for ttl, which ends its unused older ones, when
// eligible accepts the account. Nothing happens within a minute of the last email of kind to the address. It returns
// a nil user when no link was made, so the caller sends nothing: the answer stays the same for any email (TH2).
func (u *Accounts) replaceLink(ctx context.Context, kind, email, purpose string, ttl time.Duration,
	eligible func(*models.User) bool) (*models.User, string, error) {
	email = strings.TrimSpace(email)
	if !u.mailed.allow(kind, email, u.now()) {
		return nil, "", nil
	}
	token, tokenHash := auth.NewToken()
	var user *models.User
	err := u.tx.InTx(ctx, func(ctx context.Context) error {
		found, err := u.users.ByEmail(ctx, email)
		if errors.Is(err, repositories.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		if !eligible(found) {
			return nil
		}
		if err := u.tokens.InvalidateFor(ctx, found.ID, purpose); err != nil {
			return err
		}
		user = found
		return u.tokens.Create(ctx, found.ID, purpose, tokenHash, u.now().Add(ttl))
	})
	if err != nil || user == nil {
		return nil, "", err
	}
	return user, token, nil
}

func (u *Accounts) confirmLink(token string) string {
	return u.publicURL + "/confirm?token=" + url.QueryEscape(token)
}

// sendLimited sends the email unless the address had one of this kind in the last minute.
func (u *Accounts) sendLimited(ctx context.Context, kind string, to *models.User, template string, data emailData) {
	if !u.mailed.allow(kind, to.Email, u.now()) {
		u.log.InfoContext(ctx, "account email skipped: one per address per minute", "template", template, "user_id", to.ID)
		return
	}
	u.send(ctx, to, template, data)
}

// send sends an account email. A failure is logged, not returned: the account is saved, and a new link can be
// asked for (UC-A1 5a). The request may end first: the email still goes.
func (u *Accounts) send(ctx context.Context, to *models.User, template string, data emailData) {
	if err := u.mail.Send(context.WithoutCancel(ctx), to.Email, template, to.Language, data); err != nil {
		u.log.WarnContext(ctx, "account email not sent", "template", template, "user_id", to.ID, "error", err)
	}
}

// perAddress lets one email of each kind through per address and per interval, in memory (3.7 Limits): AREA cannot
// be used to flood an inbox. Addresses are compared in lower case.
type perAddress struct {
	mu       sync.Mutex
	interval time.Duration
	last     map[string]time.Time
	pruned   time.Time
}

func (l *perAddress) allow(kind, address string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	// Old entries are dropped once per interval, so a call stays cheap and the map holds two intervals at most.
	if now.Sub(l.pruned) >= l.interval {
		for a, t := range l.last {
			if now.Sub(t) >= l.interval {
				delete(l.last, a)
			}
		}
		l.pruned = now
	}
	key := kind + " " + strings.ToLower(address)
	if t, ok := l.last[key]; ok && now.Sub(t) < l.interval {
		return false
	}
	l.last[key] = now
	return true
}
