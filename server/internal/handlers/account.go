package handlers

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/lyzer-px/AREA/server/internal/handlers/middleware"
)

// Accounts is what the account routes need from usecases.Accounts.
type Accounts interface {
	Register(ctx context.Context, username, email, password string) error
	Confirm(ctx context.Context, token string) error
	ResendConfirmation(ctx context.Context, email string) error
	RequestPasswordReset(ctx context.Context, email string) error
	ResetPassword(ctx context.Context, token, newPassword string) (int, error)
}

type registerInput struct {
	Body struct {
		Username string `json:"username" example:"jmk" doc:"3 to 30 characters: letters, digits, _, . and -. Unique without regard to case"`
		Email    string `json:"email" example:"jm@example.com" doc:"A plain address, with no display name. At most 254 characters"`
		Password string `json:"password" example:"correct horse battery staple" doc:"12 to 128 characters. Neither the username nor the email inside, and not a common password"`
	}
}

// confirmationSentOutput is the same answer whatever the email (RG2).
type confirmationSentOutput struct {
	Body struct {
		Status string `json:"status" enum:"confirmation_sent" doc:"Always confirmation_sent: the answer does not tell whether the email has an account"`
	}
}

func confirmationSent() *confirmationSentOutput {
	out := &confirmationSentOutput{}
	out.Body.Status = "confirmation_sent"
	return out
}

// registerAccount adds POST /account (UC-A1).
func registerAccount(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID:   "register-account",
		Method:        http.MethodPost,
		Path:          "/account",
		Summary:       "Register",
		Description:   "Creates an unconfirmed account and emails it a confirmation link, valid 24 hours. An email that already has an account gets the same answer, creates nothing, and its owner is told by email. Each wrong field is listed in `errors`, with its reason as `message`: `too_short`, `too_long`, `bad_characters`, `invalid`, `contains_username`, `contains_email` or `too_common`. Needs no session.",
		Tags:          []string{"Account"},
		DefaultStatus: http.StatusAccepted,
		Errors:        []int{http.StatusConflict, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *registerInput) (*confirmationSentOutput, error) {
		if err := deps.Accounts.Register(ctx, in.Body.Username, in.Body.Email, in.Body.Password); err != nil {
			return nil, middleware.ToHTTPError(ctx, err)
		}
		return confirmationSent(), nil
	})
}

type confirmInput struct {
	Body struct {
		Token string `json:"token" example:"c2f1e8…" doc:"The token of the link in the confirmation email"`
	}
}

// registerConfirmAccount adds POST /account/confirm (UC-A2). The token comes in the body only: no GET acts on a
// token, so a link opened by an email scanner does nothing (3.7 Tokens).
func registerConfirmAccount(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID:   "confirm-account",
		Method:        http.MethodPost,
		Path:          "/account/confirm",
		Summary:       "Confirm an account",
		Description:   "Confirms the account of a confirmation link, which works once, for 24 hours. `link_expired`: ask for a new link. `already_confirmed` (409): sign in. `link_invalid`: the link is unknown, used, or replaced by a newer one. Needs no session.",
		Tags:          []string{"Account"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusConflict, http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *confirmInput) (*struct{}, error) {
		if err := deps.Accounts.Confirm(ctx, in.Body.Token); err != nil {
			return nil, middleware.ToHTTPError(ctx, err)
		}
		return nil, nil
	})
}

type resendInput struct {
	Body struct {
		Email string `json:"email" example:"jm@example.com" doc:"The email of the account to confirm"`
	}
}

// registerResendConfirmation adds POST /account/confirm/resend (UC-A2 3a).
func registerResendConfirmation(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID:   "resend-confirmation",
		Method:        http.MethodPost,
		Path:          "/account/confirm/resend",
		Summary:       "Send a new confirmation link",
		Description:   "Emails a new confirmation link if the email belongs to an unconfirmed account; the older links stop working. The answer is the same for any email. One email per address per minute. Needs no session.",
		Tags:          []string{"Account"},
		DefaultStatus: http.StatusAccepted,
	}, func(ctx context.Context, in *resendInput) (*confirmationSentOutput, error) {
		if err := deps.Accounts.ResendConfirmation(ctx, in.Body.Email); err != nil {
			return nil, middleware.ToHTTPError(ctx, err)
		}
		return confirmationSent(), nil
	})
}

type passwordResetInput struct {
	Body struct {
		Email string `json:"email" example:"jm@example.com" doc:"The email of the account"`
	}
}

// resetEmailSentOutput is the same answer whatever the email (TH2).
type resetEmailSentOutput struct {
	Body struct {
		Status string `json:"status" enum:"reset_email_sent" doc:"Always reset_email_sent: the answer does not tell whether the email has an account"`
	}
}

// registerPasswordReset adds POST /password-reset (UC-A6 1 to 4).
func registerPasswordReset(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID:   "request-password-reset",
		Method:        http.MethodPost,
		Path:          "/password-reset",
		Summary:       "Ask for a password reset link",
		Description:   "Emails a reset link, valid 1 hour, with the username, if the email belongs to a confirmed, active account; the older links stop working. An account that signs in with Google only gets a link that adds a password. The answer is the same for any email. One reset email per address per minute. Needs no session.",
		Tags:          []string{"Account"},
		DefaultStatus: http.StatusAccepted,
	}, func(ctx context.Context, in *passwordResetInput) (*resetEmailSentOutput, error) {
		if err := deps.Accounts.RequestPasswordReset(ctx, in.Body.Email); err != nil {
			return nil, middleware.ToHTTPError(ctx, err)
		}
		out := &resetEmailSentOutput{}
		out.Body.Status = "reset_email_sent"
		return out, nil
	})
}

type passwordResetConfirmInput struct {
	Body struct {
		Token       string `json:"token" example:"7d0b2a…" doc:"The token of the link in the reset email"`
		NewPassword string `json:"new_password" example:"correct horse battery staple" doc:"12 to 128 characters. Neither the username nor the email inside, and not a common password"`
	}
}

// registerPasswordResetConfirm adds POST /password-reset/confirm (UC-A6 5 to 8). Like confirmation, the token comes in
// the body only (3.7 Tokens).
func registerPasswordResetConfirm(api huma.API, deps Deps) {
	huma.Register(api, huma.Operation{
		OperationID:   "reset-password",
		Method:        http.MethodPost,
		Path:          "/password-reset/confirm",
		Summary:       "Set a new password",
		Description:   "Sets the password of a reset link, which works once, for 1 hour. Every session of the account ends, and its sign-in lock is cleared; passkeys and Google sign-in stay. `link_expired`: ask for a new link. `link_invalid`: the link is unknown, used, or replaced by a newer one. A password that breaks a rule is listed in `errors` at `body.new_password`, with its reason as `message`, and the link stays usable. Needs no session.",
		Tags:          []string{"Account"},
		DefaultStatus: http.StatusNoContent,
		Errors:        []int{http.StatusUnprocessableEntity},
	}, func(ctx context.Context, in *passwordResetConfirmInput) (*struct{}, error) {
		if _, err := deps.Accounts.ResetPassword(ctx, in.Body.Token, in.Body.NewPassword); err != nil {
			return nil, middleware.ToHTTPError(ctx, err)
		}
		return nil, nil
	})
}
