# Interfaces

This page lists the functions that each module exposes to the others. The signatures are the contract for the MVP. They are written as Go sketches, not compiled code. A pull request that changes a signature updates this page in the same change and needs one approval from a team member other than its author. **Decided.**

## Shared types

```go
type Values map[string]any // data passed between nodes, keyed by node and field

type Event struct {
    Service string    // for example "gmail"
    Action  string    // for example "new_mail"
    ID      string    // external event ID, used to skip duplicates
    Time    time.Time // when the event occurred, as reported by the service
    Values  Values    // the values the Action publishes
}

type Connection struct {
    UserID  string
    Service string
    Token   OAuthToken // decrypted in memory, for one call only
}
```

Shared errors:

- `ErrRevoked`: the user has withdrawn access to the service.
- `ErrInvalidWorkflow`: the workflow fails structural validation.
- `ErrNotAuthenticated`: the session token is unknown or expired, or a webhook signature is wrong.
- `ErrNotFound`: the object does not exist, or the user does not own it. Both cases get the same answer.

## Shared values

```go
type Input struct {
    Literal any    // a value typed by the user, used when Ref is empty
    Ref     string // a reference picked in the editor, such as "trigger.subject"
}

type OAuthToken struct {
    AccessToken  string
    RefreshToken string
    Expiry       time.Time
}

type WorkflowStatus int // Draft, Enabled, or Disabled

type RunStatus int // Queued, Running, Succeeded, Failed, or Stopped

type SubscriptionStatus int // Active or Revoked
```

- A text field may hold `{{ node.key }}` inside its literal text. The rules are in [workflow engine](workflow-engine.md#data-between-nodes). **Decided.**

## Service adapter

Location: `server/internal/services/<name>/`. One module per service. Each module is registered once, in the service registry.

```go
type Service interface {
    ID() string                                     // stable identifier, for example "github"
    Auth() AuthMethod                               // none or OAuth 2.0
    Actions() []ActionSpec                          // events the service can detect
    REActions() []REActionSpec                      // tasks the service can perform
    Run(ctx context.Context, conn Connection, reaction string, in Values) (Values, error)
}

type ActionSpec struct {
    Name        string
    Description string      // one sentence, shown in GET /about.json
    Fields      []FieldSpec // what the user configures in the editor
    Publishes   []string    // keys the Action publishes, for example "subject"
}

type REActionSpec struct {
    Name        string
    Description string // one sentence, shown in GET /about.json
    Fields      []FieldSpec
    Publishes   []string
}
```

- `Actions()` and `REActions()` feed the service discovery endpoint and the editor sidebar. Neither is hard-coded anywhere else.
- `Run` executes one REAction. It never logs tokens or other credentials.

```go
type FieldType int // Text, Number, Reference (a value from an earlier node), or Choice

type FieldSpec struct {
    Key      string    // for example "subject"
    Label    string    // shown in the editor
    Type     FieldType
    Required bool      // a missing required field makes the workflow a draft
}

type AuthMethod int // AuthNone or AuthOAuth2
```

## Hook

Location: `server/internal/hooks/`. A hook detects Actions for one subscription.

```go
type Hook interface {
    Start(ctx context.Context, sink EventSink) error // registers a webhook, or starts a polling loop
    Stop(ctx context.Context) error
}

type EventSink interface {
    Deliver(ctx context.Context, ev Event) error // called once for each new event
}
```

- A hook never runs a workflow itself. It only calls `Deliver`, and the sink starts the runs.
- Deduplication happens in the sink, before a run starts, through `ProcessedEvents`. **Decided.**
- Polled services are checked every 60 seconds. **Decided.**
- Gmail watches expire after seven days. A daily check renews each watch that expires within two days. **Decided.**
- Webhooks arrive at `POST /hooks/{service}`. The application layer checks the provider's signature (`Webhooks.Receive`) and passes the event to the sink. **Decided.**

```go
type ProcessedEvents interface {
    // Claim returns false if this event was already processed for this workflow.
    Claim(ctx context.Context, workflowID string, ev Event) (bool, error)
}
```

`ProcessedEvents` is backed by the `processed_events` table.

## Mailer

Location: `server/internal/mail/`, layer 3. The only code that sends account email. Mailpit receives it in development.

```go
type Mailer interface {
    SendConfirmation(ctx context.Context, to, link string) error
    SendPasswordReset(ctx context.Context, to, link string) error
}
```

## Workflow engine

Location: `server/internal/engine/`.

```go
type Engine interface {
    Run(ctx context.Context, runID string, w Workflow, trigger Event, obs StepObserver) (RunResult, error)
}

type RunResult struct {
    Status     RunStatus // Succeeded, Failed, or Stopped
    FailedNode string    // node ID, when Status is Failed
    Cause      error     // ErrRevoked, or the error of the failing REAction
}

type Connections interface {
    // Resolve returns ErrRevoked if the user has withdrawn access to the service.
    Resolve(ctx context.Context, userID, service string) (Connection, error)
}
```

`Run` resolves the connection of every service the workflow uses before it executes any REAction. If a connection is revoked, the run ends with `Stopped`, and no REAction runs. See [flows](flows.md#revoked-access). The full behaviour is in the [workflow engine](workflow-engine.md).

### Run progress

The live run view needs one event for each node status change, and one final event for the run. The API starts a run without waiting for it. The caller passes `runID` from the start, so it can subscribe before the first event. **Decided:** [ADR 0009](../decisions/0009-run-progress-events.md).

```go
type StepStatus int // Running, Succeeded, Failed, or Stopped

type StepEvent struct {
    RunID  string
    NodeID string     // the node whose status changed; empty for the final event of the run
    Status StepStatus // on the final event, the outcome of the run
    Error  string     // the message shown to the user, when Status is Failed; never a token or credential
    Time   time.Time
}

// StepObserver receives one call for each status change.
// Implementations must not block: the engine does not wait for delivery.
type StepObserver interface {
    OnStep(ctx context.Context, ev StepEvent)
}
```

- The engine is in layer 4 and defines `StepObserver`. The application layer implements it, so layer 4 never imports layer 5.
- The application layer keeps a hub. It buffers each run's events for five minutes after the run ends, and fans them out to subscribers.
- A subscriber gets the buffered events first, then the live ones. It gets events only for runs its user owns.
- A queued run sends no events until it starts. Its status is `Queued` until then.

## Workflow and nodes

Location: `server/internal/domain/`, layer 1. Decided: the domain layer owns workflows, nodes and their validation. The engine does not validate. The application layer calls `Validate` before it saves a workflow.

```go
type Workflow struct {
    ID     string
    UserID string
    Name   string
    Status WorkflowStatus // Draft, Enabled, or Disabled
    Nodes  []Node         // the first node is the trigger
}

type NodeKind int // Trigger, Reaction, or Condition

type Node struct {
    ID      string
    Kind    NodeKind
    Service string           // empty for a Condition
    Name    string           // Action or REAction name, empty for a Condition
    Inputs  map[string]Input // literal values, or references such as trigger.subject
    Next    []string         // one successor; one per branch for a Condition; none at a branch end
}
```

```go
// Validate checks a workflow's structure. It does no I/O.
func Validate(w Workflow) []ValidationError

type ValidationError struct {
    NodeID  string // the node at fault
    Message string
}
```

Structural rules, checked by `Validate` on save:

- Exactly one trigger, and it is the first node.
- The normal chain is linear.
- At most one Condition. It has two successors: `if` and `else`. `else if` is a bonus.
- Branches end the workflow. They never merge, and conditions never nest.
- A reference must point to a key that an earlier node publishes.
- A missing required field is not an error. The workflow is saved as a `Draft` and cannot run.
- An invalid structure is an `ErrInvalidWorkflow`, with the node at fault.

## Application layer

Location: `server/internal/app/`, layer 5. One method per use case. The HTTP API calls these interfaces and nothing else.

```go
type Workflows interface {
    Save(ctx context.Context, userID string, w Workflow) (WorkflowStatus, error) // Draft when a required field is missing, ErrInvalidWorkflow when the structure is wrong
    Enable(ctx context.Context, userID, workflowID string) error
    // Run starts the run in the background through the engine, and returns at once.
    Run(ctx context.Context, userID, workflowID string) (runID string, err error)
}

type Runs interface {
    // Subscribe streams the step events of one run, buffered ones first. ErrNotFound for a run the user does not own.
    Subscribe(ctx context.Context, userID, runID string) (events <-chan StepEvent, cancel func(), err error)
    // Unseen lists the user's Failed and Stopped runs that were not yet seen, newest first.
    Unseen(ctx context.Context, userID string) ([]RunSummary, error)
    // MarkSeen records that the app showed the outcome of the run.
    MarkSeen(ctx context.Context, userID, runID string) error
}

type RunSummary struct {
    ID         string
    WorkflowID string
    Status     RunStatus
    FailedNode string // empty unless Status is Failed
    Error      string
    EndedAt    time.Time
}

type Accounts interface {
    Register(ctx context.Context, username, email, password string) error
    Confirm(ctx context.Context, token string) error
    Login(ctx context.Context, username, password string) (sessionToken string, err error) // refused until confirmed; locked for 15 minutes after five failures in 15 minutes
    Logout(ctx context.Context, sessionToken string) error
    SignInWithGoogle(ctx context.Context, code, verifier string) (sessionToken string, err error) // never links by email, see ADR 0011
    LinkGoogle(ctx context.Context, userID, code, verifier string) error
    PasskeyChallenge(ctx context.Context) (challenge []byte, err error) // kept for five minutes
    SignInWithPasskey(ctx context.Context, assertion []byte) (sessionToken string, err error) // refused when the sign counter does not increase
    PasskeyRegistrationOptions(ctx context.Context, userID string) (options []byte, err error)
    RegisterPasskey(ctx context.Context, userID string, attestation []byte) error
    RequestPasswordReset(ctx context.Context, email string) error // same answer for every email
    ResetPassword(ctx context.Context, token, newPassword string) error // deletes every session of the user
}

type Sessions interface {
    // Lookup returns the user of a session token. ErrNotAuthenticated when the token is unknown or expired.
    Lookup(ctx context.Context, sessionToken string) (userID string, err error)
}

type Webhooks interface {
    // Receive checks the provider's signature, then passes the event to the hook's sink. ErrNotAuthenticated when the signature is wrong.
    Receive(ctx context.Context, service string, headers map[string][]string, body []byte) error
}

type Subscriptions interface {
    List(ctx context.Context, userID string) ([]Subscription, error)
    Connect(ctx context.Context, userID, service string) (redirectURL string, err error) // starts OAuth 2.0 with a state value
    Complete(ctx context.Context, state, code string) error // exchanges the code, stores the encrypted token
    Disconnect(ctx context.Context, userID, service string) error // deletes the token and disables the workflows that use the service
}

type Subscription struct {
    Service string
    Status  SubscriptionStatus
}
```

## HTTP routes (MVP)

The MVP routes, served with Gin. Each one is listed in the OpenAPI description, and a test fails when the two disagree. **Decided.**

| Route | Purpose |
| --- | --- |
| `GET /health` | Answers 200 with a status field. |
| `POST /login` | Signs a user in with a password. Returns a session. |
| `POST /logout` | Ends the session. |
| `GET /auth/google` | Starts Google sign-in. With `?link=true`, links Google to the signed-in account. |
| `GET /auth/google/callback` | Completes Google sign-in. |
| `POST /auth/passkey/begin` | Starts passkey sign-in. |
| `POST /auth/passkey/finish` | Completes passkey sign-in. Returns a session. |
| `POST /account/passkeys/begin` | Starts passkey registration for the signed-in user. |
| `POST /account/passkeys/finish` | Completes passkey registration. |
| `POST /register` | Creates an account. It cannot log in until its email is confirmed. |
| `POST /confirm` | Confirms an email, from the token in the link. |
| `POST /password-reset` | Sends a reset link. Same answer for every email. |
| `POST /password-reset/confirm` | Sets a new password, from the token in the link. |
| `GET /admin` | The admin area. Admin role only. |
| `GET /workflows` | Lists the user's workflows. |
| `GET /workflows/{id}` | Reads one workflow. |
| `POST /workflows/{id}` | Saves one workflow. |
| `DELETE /workflows/{id}` | Deletes one workflow. |
| `POST /workflows/{id}/enable` | Enables a saved workflow. |
| `POST /workflows/{id}/run` | Starts a run of an enabled workflow. Returns `202 Accepted` with the run ID at once. |
| `GET /runs/{id}/events` | Streams the step events of one run to its owner, as Server-Sent Events. |
| `GET /runs?unseen=true` | Lists the user's failed and stopped runs that were not yet seen. |
| `POST /runs/{id}/seen` | Records that the app showed a run's outcome. |
| `GET /subscriptions` | Lists the user's services, each Active or Revoked. |
| `GET /services/{name}/connect` | Starts OAuth 2.0 for a service. |
| `GET /services/{name}/callback` | Completes OAuth 2.0 and stores the encrypted token. |
| `DELETE /subscriptions/{name}` | Disconnects a service and disables the workflows that use it. |
| `POST /hooks/{service}` | Receives a provider's webhook. Public, with no session. Checks the provider's signature first. |
| `GET /about.json` | Service discovery: the services, their Actions, and their REActions. |
| `GET /openapi.yaml` | The OpenAPI description of the HTTP API. |

## Service discovery

`GET /about.json` describes the client and the server, and lists the registered services. The server builds it from each module's `Actions()` and `REActions()`, so no list is kept by hand.

```json
{
  "client": {
    "host": "203.0.113.7"
  },
  "server": {
    "current_time": 1780000000,
    "services": [
      {
        "name": "gmail",
        "actions": [
          { "name": "new_mail", "description": "A new mail arrives in the inbox" }
        ],
        "reactions": [
          { "name": "send_mail", "description": "Send a mail" }
        ]
      },
      {
        "name": "discord",
        "actions": [],
        "reactions": [
          { "name": "post_message", "description": "Post a message in a channel" }
        ]
      }
    ]
  }
}
```

- `client.host` is the address of the caller, taken from the request.
- `server.current_time` is the server clock, in Unix seconds.
- Each service lists its Actions and REActions with their names and descriptions.
