package usecases

import (
	"context"
	"errors"
	"net/url"
	"time"

	"github.com/lyzer-px/AREA/server/internal/auth"
	"github.com/lyzer-px/AREA/server/internal/models"
	"github.com/lyzer-px/AREA/server/internal/repositories"
)

// resetLinkTTL is how long a reset link works (RG12).
const resetLinkTTL = time.Hour

// RequestPasswordReset carries out UC-A6 steps 1 to 4: a confirmed, active account gets a reset link valid 1 hour,
// which ends its older ones; the email reminds its username. An account with no password (Google only) gets a link
// too, which adds one (3b). It returns nil for any email, so the answer does not tell which ones have an account
// (TH2); only an outage is an error. Within a minute of the last reset email to the address, nothing changes.
func (u *Accounts) RequestPasswordReset(ctx context.Context, email string) error {
	user, token, err := u.replaceLink(ctx, mailReset, email, models.PurposeResetPassword, resetLinkTTL,
		func(found *models.User) bool { return found.ConfirmedAt != nil && found.State == models.StateActive })
	if err != nil || user == nil {
		return err
	}
	template := "reset_password"
	if user.PasswordHash == nil {
		template = "reset_password_google"
	}
	u.send(ctx, user, template, emailData{Username: user.Username, Link: u.publicURL + "/reset-password?token=" + url.QueryEscape(token)})
	return nil
}

// ResetPassword carries out UC-A6 steps 5 to 8: the token of a reset link sets the new password, once (RG12, RG13),
// ends every session of the account (RG11) and clears its sign-in lock (RG41). Passkeys and the Google identity stay.
// A password that breaks the rules leaves the link usable (7b). It returns how many sessions were closed.
func (u *Accounts) ResetPassword(ctx context.Context, token, newPassword string) (int, error) {
	now := u.now()
	t, err := u.tokens.ByHash(ctx, models.PurposeResetPassword, auth.HashToken(token))
	if errors.Is(err, repositories.ErrNotFound) {
		return 0, Invalid("link_invalid")
	}
	if err != nil {
		return 0, err
	}
	switch {
	case t.UsedAt != nil:
		return 0, Invalid("link_invalid") // used, or replaced by a newer link
	case !now.Before(t.ExpiresAt):
		return 0, Invalid("link_expired") // 7a: the client offers to start again
	}
	user, err := u.users.ByID(ctx, t.UserID)
	if err != nil {
		return 0, err
	}
	if f := ValidatePassword(newPassword, user.Username, user.Email); f != nil {
		f.Location = "body.new_password"
		return 0, Invalid("invalid_input", *f) // 7b: the link stays usable
	}
	// Hashed before the transaction, so it holds no connection during Argon2id.
	hash, err := auth.HashPassword(ctx, newPassword)
	if err != nil {
		return 0, err
	}
	var closed int
	err = u.tx.InTx(ctx, func(ctx context.Context) error {
		used, err := u.tokens.MarkUsed(ctx, t.ID, now)
		if err != nil {
			return err
		}
		if !used {
			return Invalid("link_invalid") // a concurrent request used it first
		}
		if err := u.users.SetPasswordHash(ctx, user.ID, hash); err != nil {
			return err
		}
		if closed, err = u.sessions.DeleteAllFor(ctx, user.ID); err != nil {
			return err
		}
		return u.locks.Clear(ctx, user.Username)
	})
	if err != nil {
		return 0, err
	}
	u.log.InfoContext(ctx, "password reset", "user_id", user.ID, "sessions_closed", closed)
	return closed, nil
}
