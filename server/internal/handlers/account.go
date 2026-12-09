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
