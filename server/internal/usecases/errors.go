// Package usecases holds the business logic, with no HTTP.
package usecases

import "time"

// Kind is the category of a use case error. The HTTP layer turns it into a status code (3.2 Errors).
type Kind int

// The error kinds.
const (
	KindNotFound        Kind = iota + 1 // 404: missing, or owned by someone else
	KindInvalid                         // 422: the action breaks a rule
	KindConflict                        // 409: the state changed, or the value is taken
	KindUnauthenticated                 // 401: no valid session, or a wrong signature
	KindForbidden                       // 403: signed in, but not allowed
	KindLimited                         // 429: too many attempts
	KindUnavailable                     // 502: an external service did not answer
	KindNotConfigured                   // 503: the feature's variables are not set on this server
)

// FieldError names one input field at fault.
type FieldError struct {
	Location string // a path into the request, such as body.nodes[2].fields.channel
	Message  string
}

// Error is the error a use case returns when the request cannot be carried out.
type Error struct {
	Kind       Kind
	Code       string        // stable, tested by the clients, such as username_taken
	Detail     string        // a sentence for developers, in English. Never a secret
	Fields     []FieldError  // for KindInvalid
	RetryAfter time.Duration // for KindLimited
}

func (e *Error) Error() string {
	if e.Detail == "" {
		return e.Code
	}
	return e.Code + ": " + e.Detail
}

// NotFound reports a missing object, or one that belongs to someone else.
func NotFound() *Error { return &Error{Kind: KindNotFound, Code: "not_found"} }

// Invalid reports an action that breaks a rule, with the fields at fault.
func Invalid(code string, fields ...FieldError) *Error {
	return &Error{Kind: KindInvalid, Code: code, Fields: fields}
}

// Conflict reports a state that forbids the action, or a value already taken.
func Conflict(code string) *Error { return &Error{Kind: KindConflict, Code: code} }

// Unauthenticated reports a missing session or a wrong credential.
func Unauthenticated(code string) *Error { return &Error{Kind: KindUnauthenticated, Code: code} }

// Forbidden reports a signed-in user who is not allowed.
func Forbidden(code string) *Error { return &Error{Kind: KindForbidden, Code: code} }

// Limited reports too many attempts; the client may retry after retryAfter.
func Limited(code string, retryAfter time.Duration) *Error {
	return &Error{Kind: KindLimited, Code: code, RetryAfter: retryAfter}
}

// Unavailable reports an external service that did not answer.
func Unavailable(code string) *Error { return &Error{Kind: KindUnavailable, Code: code} }

// NotConfigured reports a feature this server runs without, such as Google sign-in with no client ID.
func NotConfigured(code string) *Error { return &Error{Kind: KindNotConfigured, Code: code} }
