# Interfaces

This page lists the functions that each module exposes to the others. All signatures are proposals, written as Go sketches. They are not compiled code. The team validates them before the code is written. A pull request that changes a signature updates this page in the same change.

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
- Deduplication happens in the sink, before a run starts, through `ProcessedEvents`.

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

### Run progress (proposed)

The live run view needs one event for each node status change. The caller passes `runID`, so it can subscribe before the run starts. Proposed, not decided.

```go
type StepStatus int // Running, Succeeded, or Failed

type StepEvent struct {
    RunID  string
    NodeID string     // the node whose status changed
    Status StepStatus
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
- The application layer keeps a hub that buffers events per run and fans them out to subscribers.
- A subscriber gets events only for runs its user owns.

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
    Run(ctx context.Context, userID, workflowID string) (RunResult, error) // calls the engine
}

// Proposed, not decided: Run returns the run ID at once, so the client follows the run through Subscribe.
// Then Workflows.Run becomes: Run(ctx context.Context, userID, workflowID string) (runID string, err error)

type Runs interface {
    // Subscribe streams the step events of one run. It gives the same not-found answer for a run the user does not own.
    Subscribe(ctx context.Context, userID, runID string) (events <-chan StepEvent, cancel func(), err error)
}

type Accounts interface {
    Register(ctx context.Context, username, email, password string) error
    Confirm(ctx context.Context, token string) error
    Login(ctx context.Context, username, password string) (userID string, err error) // refused until confirmed
    RequestPasswordReset(ctx context.Context, email string) error // same answer for every email
    ResetPassword(ctx context.Context, token, newPassword string) error
}
```

## HTTP routes (MVP)

The MVP routes, served with Gin and listed in the OpenAPI description. Each returns a placeholder until its feature is built.

| Route | Purpose |
| --- | --- |
| `GET /health` | Answers 200 with a status field. |
| `POST /login` | Signs a user in. |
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
| `POST /workflows/{id}/run` | Runs an enabled workflow. Proposed: returns the run ID at once. |
| `GET /runs/{id}/events` | Streams the step events of one run to its owner. Proposed; transport open (SSE or WebSocket). |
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
