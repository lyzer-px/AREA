// Package catalog is the contract every service adapter meets (3.4), and the registry of the services built in
// cmd/serve.go. It knows no HTTP library and no database: a service package fills these types in.
package catalog

import (
	"context"
	"strconv"
	"time"
)

// Service is one service adapter, such as timeblock or discord. Its ID is stored in workflows: never change it.
type Service interface {
	ID() string
	Name() string
	Description() string
	OAuth() *OAuthSettings // nil for a service with no account, such as timeblock
	Actions() []ActionSpec
	Reactions() []ReactionSpec
}

// ActionSpec is an event the service can detect: the fields the user fills in, the keys it publishes, and how
// it is noticed.
type ActionSpec struct {
	ID          string // stored in workflows: never change it
	Name        string
	Description string
	Detection   Detection
	Fields      []FieldSpec
	Publishes   []KeySpec
	// Check refuses fields the types and options cannot, with a *FieldError, when a workflow is saved. Optional.
	Check func(Values) error
}

// ReactionSpec is an operation the service performs, and the function that performs it.
type ReactionSpec struct {
	ID          string // stored in workflows: never change it
	Name        string
	Description string
	Fields      []FieldSpec
	Publishes   []KeySpec
	Run         ReactionFunc
	// Wait replaces Run for a REAction that only lets time pass: the engine waits that long itself, with no deadline.
	// Its *FieldError refuses the fields when a workflow is saved, as an Action's Check does.
	Wait func(Values) (time.Duration, error)
}

// ReactionFunc performs a REAction. token is the user's credential at the service, empty for a service with no
// account; in holds the node's fields, resolved. It answers the values its ReactionSpec publishes. The engine
// gives it a context with a 30-second deadline. Its error must never contain the token.
type ReactionFunc func(ctx context.Context, token string, in Values) (Values, error)

// Values maps a field name or a published key to its value: a string, an int64 or a []string, as its ValueType says.
type Values map[string]any

// FieldSpec is a field the user fills in on a node.
type FieldSpec struct {
	Name     string
	Type     ValueType
	Required bool
	Options  []string // the allowed values, or nil for any value of Type
}

// KeySpec is a value a node publishes for the nodes after it (UC-W2).
type KeySpec struct {
	Key  string
	Type ValueType
}

// ValueType is the type of a field or a published key, as the API shows it.
type ValueType string

// The value types.
const (
	String     ValueType = "string"
	Integer    ValueType = "integer"
	StringList ValueType = "list of strings"
)

// Detection is how an Action is noticed (UC-X1).
type Detection string

// The detections.
const (
	Webhook Detection = "webhook"
	Push    Detection = "push"
	Polling Detection = "polling"
	Clock   Detection = "clock"
)

// OAuthSettings is how a user connects the service (UC-S2), and how AREA revokes the credential (UC-S3).
type OAuthSettings struct {
	ClientID     string // empty when the service's variables are not set: the service then shows disabled
	ClientSecret string
	AuthURL      string
	TokenURL     string
	Scopes       []string
	Account      AccountFunc
	Revoke       RevokeFunc
}

// Configured tells whether the service's client ID and secret are set.
func (o *OAuthSettings) Configured() bool { return o.ClientID != "" && o.ClientSecret != "" }

// TokenResponse is the service's answer to the code exchange. Extra reads its other fields, such as Discord's
// webhook. It keeps golang.org/x/oauth2 out of this package (3.2, L8).
type TokenResponse struct {
	AccessToken string
	Extra       func(key string) any
}

// AccountFunc reads, from the token response, who connected and the credential AREA keeps.
type AccountFunc func(ctx context.Context, tok TokenResponse) (Account, error)

// Account is who connected at the service, and the credential stored, encrypted, for the REActions. Credential is
// a secret: never log it or return it.
type Account struct {
	ID         string // the account's id at the service
	Name       string // shown to the user, such as a username
	Credential string
}

// RevokeFunc ends the credential at the service when the user disconnects. A credential the service no longer
// knows counts as revoked.
type RevokeFunc func(ctx context.Context, credential string) error

// FieldError reports a field of a node the service refuses, such as a time block value of 0.
type FieldError struct {
	Field  string
	Reason string // a code, such as too_small or unknown_option
}

func (e *FieldError) Error() string { return e.Field + ": " + e.Reason }

// ServiceError is a refusal by the service, with its HTTP status and its message. The message comes from the
// service's answer, never from the request, so it holds no credential.
type ServiceError struct {
	Service string
	Status  int
	Message string
}

func (e *ServiceError) Error() string {
	return e.Service + ": " + e.Message + " (HTTP " + strconv.Itoa(e.Status) + ")"
}
