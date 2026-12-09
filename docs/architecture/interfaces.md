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

## Class diagrams

One diagram per part: the server, the web client and the mobile client. The server diagram shows the types of the sketches above. Signatures are simplified: context arguments are left out, and the sketches stay the reference. The client diagrams follow the [screens](flows.md#screens) and [ADR 0006](../decisions/0006-flutter-mobile-client.md), [ADR 0008](../decisions/0008-react-web-client.md) and [ADR 0012](../decisions/0012-generated-api-clients.md). No client code exists yet, so their class names are proposals.

### Server

Each namespace is one layer from the [layers table](overview.md#layers). Shared types sit outside the layers.

```mermaid
classDiagram
    direction TB

    namespace Shared {
        class Event {
            +Service string
            +Action string
            +ID string
            +Time time.Time
            +Values Values
        }
        class Connection {
            +UserID string
            +Service string
            +Token OAuthToken
        }
        class OAuthToken {
            +AccessToken string
            +RefreshToken string
            +Expiry time.Time
        }
    }

    namespace Domain {
        class Workflow {
            +ID string
            +UserID string
            +Name string
            +Status WorkflowStatus
            +Nodes []Node
        }
        class Node {
            +ID string
            +Kind NodeKind
            +Service string
            +Name string
            +Inputs Map~string, Input~
            +Next []string
        }
        class Input {
            +Literal any
            +Ref string
        }
        class ValidationError {
            +NodeID string
            +Message string
        }
        class WorkflowStatus {
            <<enumeration>>
            Draft
            Enabled
            Disabled
        }
        class NodeKind {
            <<enumeration>>
            Trigger
            Reaction
            Condition
        }
    }

    namespace Persistence {
        class ProcessedEvents {
            <<interface>>
            +Claim(workflowID string, ev Event) bool, error
        }
    }

    namespace Integration {
        class Service {
            <<interface>>
            +ID() string
            +Auth() AuthMethod
            +Actions() []ActionSpec
            +REActions() []REActionSpec
            +Run(conn Connection, reaction string, in Values) Values, error
        }
        class ActionSpec {
            +Name string
            +Description string
            +Fields []FieldSpec
            +Publishes []string
        }
        class REActionSpec {
            +Name string
            +Description string
            +Fields []FieldSpec
            +Publishes []string
        }
        class FieldSpec {
            +Key string
            +Label string
            +Type FieldType
            +Required bool
        }
        class FieldType {
            <<enumeration>>
            Text
            Number
            Reference
            Choice
        }
        class AuthMethod {
            <<enumeration>>
            AuthNone
            AuthOAuth2
        }
        class Mailer {
            <<interface>>
            +SendConfirmation(to string, link string) error
            +SendPasswordReset(to string, link string) error
        }
    }

    namespace Execution {
        class Hook {
            <<interface>>
            +Start(sink EventSink) error
            +Stop() error
        }
        class EventSink {
            <<interface>>
            +Deliver(ev Event) error
        }
        class Engine {
            <<interface>>
            +Run(runID string, w Workflow, trigger Event, obs StepObserver) RunResult, error
        }
        class Connections {
            <<interface>>
            +Resolve(userID string, service string) Connection, error
        }
        class RunResult {
            +Status RunStatus
            +FailedNode string
            +Cause error
        }
        class RunStatus {
            <<enumeration>>
            Queued
            Running
            Succeeded
            Failed
            Stopped
        }
        class StepObserver {
            <<interface>>
            +OnStep(ev StepEvent)
        }
        class StepEvent {
            +RunID string
            +NodeID string
            +Status StepStatus
            +Error string
            +Time time.Time
        }
        class StepStatus {
            <<enumeration>>
            Running
            Succeeded
            Failed
            Stopped
        }
    }

    namespace Application {
        class Workflows {
            <<interface>>
            +Save(userID string, w Workflow) WorkflowStatus, error
            +Enable(userID string, workflowID string) error
            +Run(userID string, workflowID string) string, error
        }
        class Runs {
            <<interface>>
            +Subscribe(userID string, runID string) Events
            +Unseen(userID string) []RunSummary, error
            +MarkSeen(userID string, runID string) error
        }
        class RunSummary {
            +ID string
            +WorkflowID string
            +Status RunStatus
            +FailedNode string
            +Error string
            +EndedAt time.Time
        }
        class RunHub {
            +OnStep(ev StepEvent)
        }
        class Accounts {
            <<interface>>
            +Register(username string, email string, password string) error
            +Confirm(token string) error
            +Login(username string, password string) string, error
            +Logout(sessionToken string) error
            +SignInWithGoogle(code string, verifier string) string, error
            +LinkGoogle(userID string, code string, verifier string) error
            +PasskeyChallenge() []byte, error
            +SignInWithPasskey(assertion []byte) string, error
            +PasskeyRegistrationOptions(userID string) []byte, error
            +RegisterPasskey(userID string, attestation []byte) error
            +RequestPasswordReset(email string) error
            +ResetPassword(token string, newPassword string) error
        }
        class Sessions {
            <<interface>>
            +Lookup(sessionToken string) string, error
        }
        class Webhooks {
            <<interface>>
            +Receive(service string, headers map, body []byte) error
        }
        class Subscriptions {
            <<interface>>
            +List(userID string) []Subscription, error
            +Connect(userID string, service string) string, error
            +Complete(state string, code string) error
            +Disconnect(userID string, service string) error
        }
        class Subscription {
            +Service string
            +Status SubscriptionStatus
        }
        class SubscriptionStatus {
            <<enumeration>>
            Active
            Revoked
        }
    }

    namespace HTTPAPI {
        class Router {
            <<Gin only here>>
            +Routes()
        }
        class AuthMiddleware {
            +Authenticate()
        }
        class ServiceDiscovery {
            +About() AboutDocument
        }
    }

    Workflow *-- Node
    Node --> Input : Inputs
    Workflow --> WorkflowStatus
    Node --> NodeKind
    Connection *-- OAuthToken
    RunResult --> RunStatus
    RunSummary --> RunStatus
    StepEvent --> StepStatus
    Subscription --> SubscriptionStatus
    ActionSpec *-- FieldSpec
    REActionSpec *-- FieldSpec
    FieldSpec --> FieldType
    Service --> AuthMethod
    Service ..> ActionSpec : Actions()
    Service ..> REActionSpec : REActions()
    Hook ..> EventSink : Start(sink)
    EventSink ..> ProcessedEvents : Claim
    EventSink ..> Engine : starts run
    Engine ..> Workflow : runs
    Engine ..> Connections : Resolve
    Engine ..> Service : each REAction
    Engine ..> RunResult : returns
    Engine ..> StepObserver : reports
    StepObserver ..> StepEvent
    Connections ..> Connection
    Workflows ..> Engine : Run in background
    Workflows ..> Workflow : Save
    Workflows ..> ValidationError : from Validate
    Runs ..> RunHub : serves events
    Runs ..> RunSummary
    RunHub ..|> StepObserver : implements
    Accounts ..> Mailer : sends email
    Webhooks ..> EventSink : passes event
    Router ..> Workflows
    Router ..> Runs
    Router ..> Accounts
    Router ..> Subscriptions
    Router ..> Webhooks
    Router ..> ServiceDiscovery
    AuthMiddleware ..> Sessions : Lookup
    ServiceDiscovery ..> Service : Actions, REActions
```

- `Validate(w Workflow) []ValidationError` is a function, not a class. It does no I/O, so it sits in layer 1 with no dependencies.
- The engine never imports the application layer. The application layer implements `StepObserver` with `RunHub`. The name `RunHub` is proposed here; the run-progress section calls it "the hub".
- `EventSink` checks `ProcessedEvents` before it starts a run.
- Only the HTTP API layer imports Gin.
- `Events` is the `<-chan StepEvent` returned by `Subscribe`, with its cancel function and error.

### Web client

The web client is React with TypeScript, on Next.js ([ADR 0008](../decisions/0008-react-web-client.md), [ADR 0013](../decisions/0013-nextjs-web-client.md)). Its classes are grouped in layer 8 (pages and components) and layer 7 (the generated API client). Pages that read data or check the session are server components. The editor and the run monitor are client components, since they need the browser.

```mermaid
classDiagram
    direction TB

    namespace Pages {
        class LandingPage
        class LoginPage {
            +signInWithPassword()
            +signInWithPasskey()
            +signInWithGoogle()
        }
        class ServicesPage {
            +connect(service)
            +disconnect(service)
        }
        class AdminPage
        class WorkflowEditorPage {
            +save()
            +enable()
            +run()
        }
    }

    namespace Components {
        class AppShell {
            +locale
            +navigation
        }
        class WorkflowEditor {
            +addNode(service, name)
            +link(from, to)
        }
        class NodeCard
        class ServiceCatalog {
            +actions(service)
            +reactions(service)
        }
        class FieldEditor {
            +render(field FieldSpec)
        }
        class ReferencePicker {
            +keysBefore(nodeID)
        }
        class LinkValidator {
            +canLink(from, to)
        }
        class RunMonitor {
            +watch(runID)
        }
        class WorkflowList {
            +enable(id)
            +disable(id)
        }
    }

    namespace DataAccess {
        class ApiQueries {
            +useWorkflows()
            +useSaveWorkflow()
            +useSubscriptions()
            +useAdmin()
        }
        class ApiClient {
            <<generated>>
        }
        class ServerApi {
            <<server only>>
            +forwardSession(request)
        }
        class OpenAPISchemas {
            <<generated>>
        }
    }

    LandingPage ..> AppShell
    LoginPage ..> AppShell
    ServicesPage ..> AppShell
    AdminPage ..> AppShell
    WorkflowEditorPage ..> AppShell
    WorkflowEditorPage *-- WorkflowEditor
    WorkflowEditorPage *-- RunMonitor
    WorkflowEditor *-- NodeCard
    WorkflowEditor *-- FieldEditor
    WorkflowEditor ..> LinkValidator : checks while drawing
    WorkflowEditor ..> ServiceCatalog : feeds sidebar
    FieldEditor ..> ReferencePicker : Reference fields
    LoginPage ..> ApiQueries
    ServicesPage ..> ApiQueries
    AdminPage ..> ApiQueries
    WorkflowEditorPage ..> ApiQueries
    WorkflowList ..> ApiQueries
    ServiceCatalog ..> ApiQueries : GET /about.json
    ApiQueries ..> ApiClient
    ServicesPage ..> ServerApi : session check
    AdminPage ..> ServerApi : session and admin check
    ServerApi ..> ApiClient : same client
    ApiClient ..> OpenAPISchemas : types
```

- `WorkflowList` lists, enables, disables and monitors workflows. [Screens](flows.md#screens) names no screen for it. Where it lives is an open question.
- `LinkValidator` blocks invalid links while the user draws them. The server repeats the check in `Validate`.
- `ReferencePicker` lists only the keys that earlier nodes on the same path publish.
- The session is an httpOnly cookie, so no class holds the token.
- `ServerApi` runs on the Next.js server only. It passes the user's session cookie to the HTTP API before a protected page renders, and relays the cookie the API sets at sign-in. The API still enforces every rule.
- `RunMonitor` reads the run stream with the browser's event source API.

### Mobile client

The mobile client is Flutter for Android and iOS ([ADR 0006](../decisions/0006-flutter-mobile-client.md)). Its generated client comes from the OpenAPI description with the `dart-dio` generator.

```mermaid
classDiagram
    direction TB

    namespace Screens {
        class LandingScreen
        class LoginScreen {
            +signInWithPassword()
            +signInWithPasskey()
        }
        class WorkflowListScreen {
            +enable(id)
            +disable(id)
            +run(id)
        }
        class RunsScreen {
            +loadUnseen()
            +markSeen(runID)
        }
        class ServerSettingsScreen {
            +setServerAddress(url)
        }
    }

    namespace Widgets {
        class ReconnectNotice {
            +show(service)
        }
        class RunWarning
    }

    namespace Session {
        class SessionStore {
            +read()
            +write(token)
            +clear()
        }
        class AuthInterceptor {
            +addBearerToken(request)
        }
        class ServerSettings {
            +baseUrl string
        }
    }

    namespace DataAccess {
        class ApiClient {
            <<generated>>
        }
        class ApiModels {
            <<generated>>
        }
    }

    LandingScreen ..> LoginScreen : navigates
    LoginScreen ..> ApiClient : sign in
    LoginScreen ..> SessionStore : stores token
    WorkflowListScreen *-- ReconnectNotice
    WorkflowListScreen ..> ApiClient
    RunsScreen *-- RunWarning
    RunsScreen ..> ApiClient : unseen runs
    ServerSettingsScreen ..> ServerSettings : writes
    ServerSettings ..> ApiClient : base URL
    ApiClient ..> AuthInterceptor : each request
    AuthInterceptor ..> SessionStore : reads token
    ApiClient ..> ApiModels : types
```

- The mobile client does not build workflows, so it has no editor class.
- The session token lives in platform secure storage. `AuthInterceptor` sends it as a bearer token.
- Subscriptions are made on the web only. `ReconnectNotice` shows the status and the reconnect notice.
- Drafts are hidden from the mobile list, as the [data model](data-model/README.md) states.
