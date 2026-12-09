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
