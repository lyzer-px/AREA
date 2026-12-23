# 3.4 Class model

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-09 |
| **Owner** | Jean-Marc |
| **Chapter** | [3. Backend](README.md) |

## Purpose

This page shows what the server is made of: its main classes, what each one holds, and how they relate. Go has no classes: a "class" here is a struct or an interface, and a method is a function on it. Names are those of the code, with their package as a prefix in the tables.

The page shows the static view. What happens when the server runs (event to run, sign-in, OAuth…) is in [3.5 Runtime flows](runtime-flows.md).

## How to read the diagrams

| Mark | Meaning |
|---|---|
| `<<model>>` | A GORM struct in `models/`: one row of a table of the [MLD](../data-model/mld.md). Only its main attributes are shown; the full list is in the [data dictionary](../data-model/data-dictionary.md) |
| `<<interface>>` | A Go interface. A dotted arrow with a hollow head points from what implements it |
| `<<use case>>` | A struct in `usecases/`, `engine/` or `triggers/` that carries out use cases ([3.2](layers.md)) |
| `<<value>>` | A struct with no identity, kept inside another, such as a node inside a workflow's graph |
| `<<enumeration>>` | A fixed list of values, stored as text with a `CHECK` constraint |
| `A "1" --> "*" B` | Association: one A is linked to many B |
| `A *-- B` | Composition: B is part of A, and does not exist without it |
| `A ..> B` | Dependency: A uses B, through an interface ([3.3](components.md#calling-another-component)) |
| `A <\|-- B` | B is a kind of A |

## Overview

The main classes of each area, and the links between areas. Each section below zooms into one area.

```mermaid
classDiagram
    direction LR

    class User {
        <<model>>
    }
    class Subscription {
        <<model>>
    }
    class Service {
        <<interface>>
    }
    class ServiceState {
        <<model>>
    }
    class Workflow {
        <<model>>
    }
    class Graph {
        <<value>>
    }
    class TriggerState {
        <<model>>
    }
    class Run {
        <<model>>
    }
    class Step {
        <<model>>
    }
    class Notice {
        <<model>>
    }
    class Template {
        <<model>>
    }
    class AuditEntry {
        <<model>>
    }
    class Registry {
        <<use case>>
    }
    class Engine {
        <<use case>>
    }

    User "1" --> "*" Subscription : connects
    User "1" --> "*" Workflow : owns
    User "1" --> "*" Template : makes
    User "1" --> "*" Notice : receives
    User "1" --> "*" Run : owns
    Subscription "*" --> "1" ServiceState : to
    Registry "1" o-- "*" Service : registers
    Service "1" --> "1" ServiceState : enabled state
    Workflow "1" *-- "1" Graph : definition
    Workflow "1" --> "0..1" TriggerState : watched by
    Workflow "1" ..> "*" Run : copied into
    Run "1" *-- "*" Step
    Engine ..> Workflow : runs
    Engine ..> Service : calls REActions
    Notice "*" --> "0..1" Run : about
    AuditEntry "*" ..> "*" Run : keeps
```

- A dotted line between models is a **copy**, not a foreign key: a run copies its workflow's id and name, so its record survives when the workflow is deleted ([RG26](../data-model/business-rules.md#rg26)). An audit entry copies the ids of the runs it keeps.
- `Service` is code, `ServiceState` is its row in `SERVICES`: the catalogue lives in the code, only the enabled state is stored ([UC-S1](../use-cases/uc-s1-browse-catalogue.md#identifiers)).

## Accounts

```mermaid
classDiagram
    direction LR

    class User {
        <<model>>
        +ID UUID
        +Username string
        +Email string
        +PasswordHash string
        +Role Role
        +State AccountState
        +ConfirmedAt time
        +Language string
    }
    class GoogleIdentity {
        <<model>>
        +Subject string
        +Email string
        +LinkedAt time
    }
    class Session {
        <<model>>
        +TokenHash bytes
        +CreatedAt time
        +ExpiresAt time
    }
    class AccountToken {
        <<model>>
        +Purpose TokenPurpose
        +TokenHash bytes
        +ExpiresAt time
        +UsedAt time
    }
    class Passkey {
        <<model>>
        +CredentialID bytes
        +PublicKey bytes
        +SignCount int
        +Name string
        +LastUsedAt time
    }
    class PasskeyChallenge {
        <<model>>
        +Purpose string
        +Challenge bytes
        +ExpiresAt time
    }
    class SignInLock {
        <<model>>
        +Identifier string
        +FailedCount int
        +WindowStartedAt time
        +LockedUntil time
    }
    class Role {
        <<enumeration>>
        user
        admin
    }
    class AccountState {
        <<enumeration>>
        active
        disabled
        banned
    }
    class TokenPurpose {
        <<enumeration>>
        confirm_email
        reset_password
    }

    class Accounts {
        <<use case>>
        +Register(username, email, password)
        +Confirm(token)
        +ResendConfirmation(email)
        +RequestPasswordReset(email)
        +ResetPassword(token, password) sessionsClosed
        +SetLanguage(user, language)
        +Delete(user, confirmation)
    }
    class SignIn {
        <<use case>>
        +WithPassword(username, password) Session
        +WithPasskey(assertion) Session
        +SignOut(sessionID)
        +Lookup(token) User, sessionID
    }
    class GoogleSignIn {
        <<use case>>
        +Begin() authURL, FlowState
        +WithGoogle(code, verifier, nonce) Session
    }
    class Passkeys {
        <<use case>>
        +BeginRegistration(user) Challenge
        +FinishRegistration(user, name, credential) Passkey
        +Remove(user, passkey)
    }
    class Mailer {
        <<interface>>
        +Send(to, template, language, data)
    }

    User "1" --> "0..1" GoogleIdentity
    User "1" --> "*" Session
    User "1" --> "*" AccountToken
    User "1" --> "0..10" Passkey
    User "1" --> "*" PasskeyChallenge : registering
    User ..> Role
    User ..> AccountState
    AccountToken ..> TokenPurpose
    SignIn ..> SignInLock : password attempts
    SignIn ..> Session : opens
    Accounts ..> User
    Accounts ..> Mailer
    Passkeys ..> Passkey
    Passkeys ..> Mailer : warns the owner
```

| Class | Kind | Description |
|---|---|---|
| `models.User` | Model | One account. `Username` and `Email` are unique without regard to case. A Google-only account has no `PasswordHash` until it sets one ([UC-A9](../use-cases/uc-a9-link-google.md)) |
| `models.GoogleIdentity` | Model | The Google account linked to a user, by Google's `Subject`. At most one per user ([UC-A4](../use-cases/uc-a4-sign-in-google.md)) |
| `models.Session` | Model | An open session. Only the SHA-256 hash of the token is stored. Lasts 7 days from sign-in ([ADR 0018](../../decisions/0018-sessions-last-seven-days.md)) |
| `models.AccountToken` | Model | A single-use email link: confirming the account or resetting the password |
| `models.Passkey` | Model | A passkey's public key and sign counter. Up to 10 per user ([UC-A10](../use-cases/uc-a10-add-passkey.md#passkey-rules)) |
| `models.PasskeyChallenge` | Model | A WebAuthn challenge, valid 5 minutes. Has a user when registering, none when signing in |
| `models.SignInLock` | Model | Failed password attempts for one username, existing or not ([UC-A3](../use-cases/uc-a3-sign-in-local.md#lockout-rules)) |
| `usecases.Accounts` | Use case | Registration, confirmation, password reset, language, account deletion ([UC-A1](../use-cases/uc-a1-register.md), [A2](../use-cases/uc-a2-confirm-account.md), [A6](../use-cases/uc-a6-reset-password.md), [A7](../use-cases/uc-a7-choose-language.md), [A12](../use-cases/uc-a12-delete-account.md)) |
| `usecases.SignIn` | Use case | The three ways to sign in, sign-out, and `Lookup`, which the session middleware calls on every request ([UC-A3](../use-cases/uc-a3-sign-in-local.md), [A4](../use-cases/uc-a4-sign-in-google.md), [A5](../use-cases/uc-a5-sign-out.md), [A11](../use-cases/uc-a11-sign-in-passkey.md)) |
| `usecases.GoogleSignIn` | Use case | Sign-in with Google ([UC-A4](../use-cases/uc-a4-sign-in-google.md)): `Begin` gives Google's page and the flow's state; `WithGoogle` exchanges the code, checks the ID token through `GoogleIdentity` (`oauth.Google`), then finds, creates or links the account and opens a session in one transaction. Built only when `GOOGLE_CLIENT_ID` is set |
| `oauth.Flow`, `oauth.Google` | Value | The authorization code flow with PKCE, which the service connections reuse, and Google's ID token check with go-oidc. `Exchange` returns a `catalog.TokenResponse`: no `x/oauth2` type leaves `internal/oauth` (3.2, L8) |
| `usecases.NotConfigured` | Value | The error kind of a feature whose variables are not set: 503, such as `google_unavailable` |
| `usecases.Passkeys` | Use case | Adding and removing passkeys ([UC-A10](../use-cases/uc-a10-add-passkey.md)) |
| `mail.Mailer` | Interface | Sends an email from a template, in the user's language. Mailpit catches them in development |

## Catalogue and services

The contract every service implements. This is the class diagram a developer reads before adding a service.

```mermaid
classDiagram
    direction TB

    class Registry {
        <<use case>>
        +NewRegistry(Service...) Registry
        +Services() Service[]
        +Service(id) Service
        +Action(service, id) ActionSpec
        +Reaction(service, id) ReactionSpec
        +SyncStates(store)
    }
    class Service {
        <<interface>>
        +ID() string
        +Name() string
        +Description() string
        +OAuth() OAuthSettings
        +Actions() ActionSpec[]
        +Reactions() ReactionSpec[]
    }
    class ActionSpec {
        <<value>>
        +ID string
        +Name string
        +Description string
        +Detection Detection
        +Fields FieldSpec[]
        +Publishes KeySpec[]
        +Check(fields) FieldError
    }
    class ReactionSpec {
        <<value>>
        +ID string
        +Name string
        +Description string
        +Fields FieldSpec[]
        +Publishes KeySpec[]
        +Run ReactionFunc
        +Wait(Values) Duration
    }
    class FieldSpec {
        <<value>>
        +Name string
        +Type ValueType
        +Required bool
        +Options string[]
    }
    class KeySpec {
        <<value>>
        +Key string
        +Type ValueType
    }
    class Detection {
        <<enumeration>>
        webhook
        push
        polling
        clock
    }
    class OAuthSettings {
        <<value>>
        +ClientID string
        +ClientSecret string
        +AuthURL string
        +TokenURL string
        +Scopes string[]
        +Account AccountFunc
        +Revoke RevokeFunc
        +Configured() bool
    }
    class Account {
        <<value>>
        +ID string
        +Name string
        +Credential string
    }
    class WebhookSource {
        <<interface>>
        +Register(token, fields) hookID
        +Unregister(token, hookID)
        +Parse(request) Event[]
    }
    class Poller {
        <<interface>>
        +Poll(token, fields, cursor) Event[], cursor
    }
    class ServiceState {
        <<model>>
        +ID string
        +Enabled bool
        +DisabledReason string
    }
    class GitHub {
        +ID() github
    }
    class Spotify {
        +ID() spotify
    }
    class TimeBlock {
        +ID() timeblock
    }

    Registry "1" o-- "*" Service
    Registry ..> ServiceState : syncs at startup
    Service "1" *-- "*" ActionSpec
    Service "1" *-- "*" ReactionSpec
    Service "1" *-- "0..1" OAuthSettings
    OAuthSettings ..> Account : reads at connection
    ActionSpec *-- FieldSpec
    ActionSpec *-- KeySpec
    ReactionSpec *-- FieldSpec
    ReactionSpec *-- KeySpec
    ActionSpec ..> Detection
    Service <|.. GitHub
    Service <|.. Spotify
    Service <|.. TimeBlock
    WebhookSource <|.. GitHub
    Poller <|.. Spotify
```

The contract, in Go:

```go
// catalog/service.go
type Service interface {
    ID() string             // fixed key, such as "github"
    Name() string           // shown to users, such as "GitHub"
    Description() string
    OAuth() *OAuthSettings  // nil for a service with no account, such as timeblock
    Actions() []ActionSpec
    Reactions() []ReactionSpec
}

// ReactionFunc carries out one REAction. in holds the node's fields, with every
// {{ … }} already replaced. It returns the values the REAction publishes.
// Values hold a string, an int64 or a []string, as the ValueType says.
type ReactionFunc func(ctx context.Context, token string, in Values) (Values, error)

// AccountFunc reads, from the service's answer to the code exchange, who connected
// and the credential AREA keeps, encrypted. TokenResponse holds the access token and
// Extra, the answer's other fields: catalog never imports golang.org/x/oauth2 (3.2, L8).
type AccountFunc func(ctx context.Context, tok TokenResponse) (Account, error)
```

| Class | Kind | Description |
|---|---|---|
| `catalog.Registry` | Use case | The list of services, built in `cmd/serve.go` (`newRegistry`). `NewRegistry` refuses a service ID, or an Action or REAction ID within a service, given twice: the server does not start. Answers the catalogue ([UC-S1](../use-cases/uc-s1-browse-catalogue.md)) and `/about.json`. `SyncStates` adds a `SERVICES` row for each new service at startup, and never changes an existing one |
| `usecases.Catalog` | Use case | `List` and `Get` for `GET /services` ([UC-S1](../use-cases/uc-s1-browse-catalogue.md)): the registry's services, each enabled when its `SERVICES` row is and, for a service with an account, its client is configured |
| `catalog.Service` | Interface | One external service. Its `ID` and each Action's and REAction's `ID` are fixed: workflows store them |
| `catalog.ActionSpec` | Value | An event the service can detect: the fields the user fills in, the keys it publishes, and its `Detection`. `Check`, optional, refuses fields their types and options cannot, such as a time zone that does not exist, with a `*FieldError`; the save calls it (UC-W3) |
| `catalog.ReactionSpec` | Value | A task the service can carry out: its fields, the keys it publishes, and `Run`, the function that does it, or `Wait`, for one that only lets time pass |
| `catalog.FieldSpec`, `catalog.KeySpec` | Value | A field the user fills in, and a value a node publishes for the next nodes ([UC-W2](../use-cases/uc-w2-map-data.md)). A field's `Options`, when set, are the only values allowed. A `ValueType` is `string`, `integer` (an `int64`) or `list of strings` |
| `catalog.Detection` | Enumeration | How an Action is noticed ([UC-X1](../use-cases/uc-x1-detect-action.md#how-each-service-is-watched)). A `polling` Action shows the `poll` setting in the editor |
| `catalog.OAuthSettings` | Value | How a user connects the service, and how AREA revokes its credential on disconnection ([UC-S2](../use-cases/uc-s2-connect-service.md), [UC-S3](../use-cases/uc-s3-disconnect-service.md)). `ClientID` and `ClientSecret` come from the service's variables: while they are empty, `Configured` is false and the service shows disabled. `Account` reads who connected and the credential to keep |
| `catalog.Account` | Value | Who connected (`ID`, `Name`, shown in the catalogue) and `Credential`, what the REActions get as `token`. A secret: stored encrypted, never logged or returned |
| `catalog.FieldError`, `catalog.ServiceError` | Value | A node field the service refuses, with a reason code; a refusal by the service, with its HTTP status and message. Neither holds a credential |
| `catalog.WebhookSource` | Interface | Implemented by services that call AREA (GitHub; Gmail and Calendar through push). Registers the hook at the service, checks a delivery's signature and turns it into events |
| `catalog.Poller` | Interface | Implemented by services AREA must ask (Spotify). Returns the events since the cursor, and the new cursor |
| `models.ServiceState` | Model | The row of `SERVICES`: whether an admin disabled the service ([UC-M3](../use-cases/uc-m3-disable-service.md)) |

**Adding an Action or a REAction**, in short:

1. In `services/<id>/`, add an `ActionSpec` or a `ReactionSpec` to the lists the service returns, with a new fixed `ID`.
2. For a REAction, write its `Run` function. For an Action, extend `Parse` (webhook, push) or `Poll` (polling) to return the new events.
3. Test it against a fake of the service, with `httptest`.
4. Nothing else changes: the catalogue, `/about.json`, the editor and the checks of [UC-W3](../use-cases/uc-w3-save-workflow.md) read the registry.

A new service also adds one line to the registry in `cmd/serve.go`, and its OAuth variables to `.env.example`.

## Connections

```mermaid
classDiagram
    direction LR

    class Subscription {
        <<model>>
        +ID UUID
        +UserID UUID
        +ServiceID string
        +ExternalAccountID string
        +ExternalAccountName string
        +Status SubscriptionStatus
        +AccessToken encrypted
        +RefreshToken encrypted
        +TokenExpiresAt time
        +Scopes string[]
        +WatchID string
        +WatchExpiresAt time
    }
    class SubscriptionStatus {
        <<enumeration>>
        active
        revoked
    }
    class Connections {
        <<use case>>
        +Start(user, service) redirectURL, FlowState
        +Complete(user, FlowState, code)
        +Disconnect(user, service) DisconnectResult
        +Token(user, service) string
        +MarkRevoked(subscription)
        +RefreshDue()
        +RenewWatches()
    }
    class Flow {
        <<use case>>
        +AuthURL(settings, state) string
        +Exchange(settings, code) Token
        +Refresh(settings, refreshToken) Token
    }
    class Cipher {
        +Seal(plain, id, column) bytes
        +Open(sealed, id, column) plain
    }
    class Registry {
        <<use case>>
    }
    class Notices {
        <<interface>>
        +Reconnect(user, service)
    }
    class Watches {
        <<interface>>
        +StopForService(user, service)
    }

    Subscription ..> SubscriptionStatus
    Connections ..> Subscription : reads, writes
    Connections ..> Flow
    Connections ..> Cipher : tokens at rest
    Connections ..> Registry : OAuth settings
    Connections ..> Notices
    Connections ..> Watches
```

| Class | Kind | Description |
|---|---|---|
| `models.Subscription` | Model | A user's account at one service, at most one per service ([UC-S2](../use-cases/uc-s2-connect-service.md)). Tokens are stored encrypted. `WatchID` is the push watch of Gmail or Calendar, renewed before `WatchExpiresAt` |
| `usecases.Connections` | Use case | Connects, disconnects and reconnects services ([UC-S2](../use-cases/uc-s2-connect-service.md) to [S4](../use-cases/uc-s4-reconnect-service.md)). `Token` returns a valid access token and refreshes it when needed, one refresh at a time per subscription ([UC-X3](../use-cases/uc-x3-refresh-token.md)). `MarkRevoked` follows [UC-X4](../use-cases/uc-x4-mark-revoked.md). `RefreshDue` and `RenewWatches` are called by the scheduler ([3.5](runtime-flows.md#background-work)) |
| `oauth.Flow` | Use case | The OAuth 2.0 authorization code flow, from `golang.org/x/oauth2`, shared by Google sign-in and every service |
| `auth.Cipher` | Class | AES-256-GCM with the key derived from `AREA_ENCRYPTION_KEY` for tokens (`auth.TokensKey`). A sealed value is bound to its row id and column, so it cannot be copied to another row ([3.7](security.md#service-tokens-at-rest)) |
| `Notices`, `Watches` | Interface | What `Connections` needs from `notices` and `triggers`: the reconnect notice, and stopping the webhooks and watches of a disconnected service |

## Workflows and templates

```mermaid
classDiagram
    direction TB

    class Workflow {
        <<model>>
        +ID UUID
        +UserID UUID
        +Name string
        +Definition Graph
        +Status Status
        +Enabled bool
        +Missing Issue[]
        +Errors Issue[]
    }
    class Status {
        <<enumeration>>
        complete
        draft
        invalid
    }
    class Graph {
        <<value>>
        +Version int
        +Nodes Node[]
        +Connections Connection[]
        +Trigger() Node
        +Next(node, output) Node
        +Before(node) Node[]
    }
    class Node {
        <<value>>
        +ID string
        +Type NodeType
    }
    class TriggerNode {
        <<value>>
        +Service string
        +Action string
        +Fields Fields
        +Poll PollSetting
    }
    class ReactionNode {
        <<value>>
        +Service string
        +Reaction string
        +Fields Fields
        +ContinueOnFailure bool
    }
    class ConditionNode {
        <<value>>
        +Match Match
        +Tests Test[]
    }
    class Test {
        <<value>>
        +Value string
        +Operator string
        +CompareTo string
    }
    class Connection {
        <<value>>
        +From string
        +To string
        +Output Output
    }
    class PollSetting {
        <<value>>
        +Mode every, daily, weekly
        +Value int
        +Unit minutes, hours
        +At time of day
        +Day weekday
        +TimeZone string
    }
    class Issue {
        <<value>>
        +Error string
        +Node string
        +Field string
        +Key string
        +Service string
        +Reason string
    }
    class Template {
        <<model>>
        +ID UUID
        +OwnerID UUID
        +Name string
        +Description string
        +Definition Graph
    }
    class Workflows {
        <<use case>>
        +Create(user, graph) Workflow
        +Save(user, id, graph) Workflow
        +Get(user, id) Workflow
        +List(user) Summary[]
        +Enable(user, id) Workflow
        +Disable(user, id) Workflow
        +Run(user, id) UUID
        +Delete(user, id)
        +Export(user, id) Graph
    }
    class Checker {
        <<use case>>
        +Check(user, graph) Status, Missing, Errors
    }
    class Templates {
        <<use case>>
        +List(user) Summary[]
        +Get(user, id) Graph
        +CreateFrom(user, workflow, name) Template
    }

    Workflow *-- Graph
    Workflow ..> Status
    Workflow *-- "*" Issue
    Template *-- Graph
    Graph "1" *-- "1..*" Node
    Graph "1" *-- "*" Connection
    Node <|-- TriggerNode
    Node <|-- ReactionNode
    Node <|-- ConditionNode
    TriggerNode *-- "0..1" PollSetting
    ConditionNode "1" *-- "1..*" Test
    Workflows ..> Workflow
    Workflows ..> Checker : on every save
    Checker ..> Graph
    Templates ..> Template
    Templates ..> Workflows : copies a workflow
```

| Class | Kind | Description |
|---|---|---|
| `models.Workflow` | Model | One user's workflow. `Definition` is the graph, stored as JSON ([ADR 0003](../../decisions/0003-one-json-document-per-workflow.md)). `Status` comes from the last check; `Enabled` is the user's switch, possible only when `complete` ([RG21](../data-model/business-rules.md#rg21)) |
| `graph.Graph` | Value | The document of [ADR 0016](../../decisions/0016-workflows-as-graphs.md): flat `Nodes`, a list of `Connections`, and `Version`. `Next` follows a connection from a node, for one output |
| `graph.Node` and its kinds | Value | A trigger (one Action, with its `Poll` setting when the Action is polled), a reaction (one REAction, with `ContinueOnFailure`) or a condition. In JSON, one object with a `type` field |
| `graph.ConditionNode`, `graph.Test` | Value | Tests combined with `all` or `any`; `then` and `else` are the outputs of its connections ([condition rules](../use-cases/uc-w1-create-workflow.md#condition-rules)). `Operator` is one of the text operators: `is`, `is_not`, `contains`, `does_not_contain`, `starts_with`, `ends_with`, `is_empty`, `is_not_empty`. The last two ignore `CompareTo`. The comparison is on text only: no code is ever evaluated ([B12](../../requirements/constraints.md#b12)). Text comparisons are exact and case-sensitive. A list key must be the whole value of a test, with `contains`, `does_not_contain`, `is_empty` or `is_not_empty`; `contains` means an element equals `CompareTo` exactly ([UC-W2](../use-cases/uc-w2-map-data.md#comparison-rules)) |
| `graph.Connection` | Value | A link from one node to the next. `Output` is `then` or `else` from a condition, empty otherwise |
| `graph.PollSetting` | Value | When a polling trigger checks its service ([ADR 0017](../../decisions/0017-polling-triggers-with-poll-times.md)). Every minute by default, which is also the minimum |
| `graph.Issue` | Value | One entry of `missing` (`node` and `field`, or `service` and `reason`) or `errors` (a stable code in `error`, with `node`, `field` and `key`) ([UC-W3](../use-cases/uc-w3-save-workflow.md#statuses), [3.6](http-api.md#errors)) |
| `usecases.Workflows` | Use case | [UC-W1](../use-cases/uc-w1-create-workflow.md) to [W7](../use-cases/uc-w7-delete-workflow.md), and the JSON export and import ([UC-T3](../use-cases/uc-t3-copy-json.md), [T4](../use-cases/uc-t4-import-json.md)) |
| `usecases.Checker` | Use case | The checks of [UC-W3](../use-cases/uc-w3-save-workflow.md): the [structure rules](../use-cases/uc-w3-save-workflow.md#structure-rules) from `graph`, then each node against the catalogue, each `{{ … }}` against the keys earlier nodes publish, and each service against the user's subscriptions |
| `models.Template`, `usecases.Templates` | Model, use case | Built-in templates have no owner. A user's template is private ([UC-T5](../use-cases/uc-t5-create-template.md)). Starting from a template stores nothing ([UC-T2](../use-cases/uc-t2-add-template.md)) |

## Triggers and runs

```mermaid
classDiagram
    direction TB

    class Event {
        <<value>>
        +ID string
        +TriggeredBy string
        +Values Values
    }
    class TriggerState {
        <<model>>
        +WorkflowID UUID
        +Cursor string
        +NextCheckAt time
        +ExternalHookID string
    }
    class ProcessedEvent {
        <<model>>
        +WorkflowID UUID
        +EventID string
        +ProcessedAt time
    }
    class Triggers {
        <<use case>>
        +Arm(workflow) TriggerState
        +Disarm(workflow)
        +RunNow(workflow) UUID
        +Receive(service, request)
        +PollDue()
        +FireClocks(now)
        -deliver(workflow, event)
    }
    class Engine {
        <<use case>>
        +Submit(workflow, event) UUID
        +SubmitIdle(workflow, event) UUID, bool
        +Start(ctx, workers) error
        +Stop()
    }
    class Queue {
        +Push(job)
        +Pop() job
    }
    class Execution {
        -run Run
        -graph Graph
        -values Values
        +Execute()
        -step(node)
        -resolve(fields) Values
        -evaluate(condition) Output
    }
    class Run {
        <<model>>
        +ID UUID
        +UserID UUID
        +WorkflowID UUID
        +WorkflowName string
        +TriggeredBy string
        +EventID string
        +Outcome RunOutcome
        +StopReason string
        +StartedAt time
        +FinishedAt time
    }
    class Step {
        <<model>>
        +Position int
        +NodeID string
        +NodeType string
        +ServiceID string
        +Operation string
        +Outcome StepOutcome
        +Branch string
        +Error string
    }
    class RunOutcome {
        <<enumeration>>
        running
        succeeded
        partial
        failed
        stopped
    }
    class StepOutcome {
        <<enumeration>>
        succeeded
        failed
        not_run
    }
    class ProgressHub {
        +Publish(runID, stepEvent)
        +Subscribe(user, runID) stream
    }
    class Notice {
        <<model>>
        +UserID UUID
        +Kind NoticeKind
        +RunID UUID
        +ServiceID string
        +SeenAt time
    }
    class NoticeKind {
        <<enumeration>>
        run_failed
        run_stopped
        run_partial
        reconnect
    }

    Triggers ..> TriggerState : one per enabled workflow
    Triggers ..> ProcessedEvent : claims each event once
    Triggers ..> Event : builds
    Triggers ..> Engine : Submit
    Engine "1" *-- "1" Queue
    Engine "1" --> "0..20" Execution : runs at once
    Execution "1" --> "1" Run : records
    Run "1" *-- "*" Step
    Run ..> RunOutcome
    Step ..> StepOutcome
    Execution ..> ProgressHub : step events
    Execution ..> Notice : when the run ends badly
    Notice ..> NoticeKind
```

| Class | Kind | Description |
|---|---|---|
| `engine.Event` | Value | One occurrence of an Action, built by a `WebhookSource`, a `Poller` or the clock. `ID` is the event's id at the service, empty for a time block; `TriggeredBy` a short description; `Values` the keys the Action publishes. Defined in `engine`, so `triggers` imports it without a cycle. Never stored ([UC-W9](../use-cases/uc-w9-view-run.md)) |
| `models.TriggerState` | Model | What is watched for one enabled workflow: the polling cursor, the next check, the id of the webhook registered at the service |
| `models.ProcessedEvent` | Model | An event id already handed to a workflow. Claimed once, so a webhook delivered twice runs once. Kept 15 days ([RG25](../data-model/business-rules.md#rg25)) |
| `triggers.Triggers` | Use case | [UC-X1](../use-cases/uc-x1-detect-action.md). `Arm` gives the state to store and `Disarm` drops it; `usecases.Workflows` calls them, through its `Arming` interface, when a workflow is enabled, changed, disabled or deleted, and `Connections.Disconnect` when it switches workflows off. `RunNow`, also through `Arming`, submits a run by hand with the trigger's keys of this moment and claims nothing ([UC-W11](../use-cases/uc-w11-run-now.md)). `deliver` claims the event and submits it, once `usecases.Runnable` has said the workflow can run ([RG22](../data-model/business-rules.md#rg22)) |
| `usecases.Runnable` | Use case | [RG22](../data-model/business-rules.md#rg22), in layer 3 because `triggers/` cannot read the tables: `Usable` checks the services of a graph (enabled, connected, not revoked), `Workflow` the whole rule at each event. `Workflows.Enable` uses `Usable` |
| `engine.Engine` | Use case | [UC-X2](../use-cases/uc-x2-run-workflow.md). Puts each submitted event in the `Queue`, an unbounded FIFO in memory, so `Submit` never blocks, and answers the id the run will have; counts each workflow's jobs queued or running, so `SubmitIdle` refuses a run by hand while one is in flight ([UC-W11](../use-cases/uc-w11-run-now.md)); runs at most `engine.Workers` (20, fixed) `Execution`s at once for the whole server, without those whose branches all wait. `Start` first ends as failed the runs a crash cut off. It reads tokens through `Connections.Token` and writes through a `RunRepository`, both small interfaces |
| `engine.Execution` | Use case | One run: walks the graph from the trigger, resolves each `{{ … }}` from `values` ([UC-W2](../use-cases/uc-w2-map-data.md)), evaluates the condition, calls each REAction's `Run` or waits, and records each step |
| `models.Run`, `models.Step` | Model | The run record and its steps, a snapshot: workflow, service and operation are copies ([RG26](../data-model/business-rules.md#rg26)). Kept 15 days ([RG28](../data-model/business-rules.md#rg28)) |
| `engine.ProgressHub` | Class | Streams step events to the run's owner as Server-Sent Events, and keeps them 5 minutes after the run ([ADR 0009](../../decisions/0009-run-progress-events.md)) |
| `models.Notice` | Model | A message for the user: a run that failed, stopped or ended partial, or a service to reconnect ([UC-W10](../use-cases/uc-w10-failures-warnings.md)) |

Not shown in the diagrams: each use case that owns rows with a lifetime (`SignIn`, `Accounts`, `Triggers`, the runs) has a `PurgeExpired(now)` method, which the cleanup job calls ([3.5](runtime-flows.md#background-work)).

## Administration

```mermaid
classDiagram
    direction LR

    class AuditEntry {
        <<model>>
        +ID UUID
        +AdminID UUID
        +AdminUsername string
        +Action AuditAction
        +TargetUserID UUID
        +TargetUsername string
        +TargetServiceID string
        +Reason string
        +Succeeded bool
        +CreatedAt time
    }
    class AuditEntryRun {
        <<model>>
        +AuditEntryID UUID
        +RunID UUID
    }
    class AuditAction {
        <<enumeration>>
        disable_user
        enable_user
        ban_user
        lift_ban
        disable_service
        enable_service
        send_reset_email
        send_username_email
    }
    class Admin {
        <<use case>>
        +Users(filter) UserSummary[]
        +User(id) UserDetail
        +Disable(admin, user, reason)
        +Ban(admin, user, reason)
        +LiftBan(admin, user)
        +SetServiceEnabled(admin, service, enabled)
        +SendAccountEmail(admin, user, kind)
        +AuditLog(filter) AuditEntry[]
    }

    AuditEntry "1" *-- "*" AuditEntryRun
    AuditEntry ..> AuditAction
    Admin ..> AuditEntry : writes one per action
```

| Class | Kind | Description |
|---|---|---|
| `models.AuditEntry` | Model | One admin action, never changed nor deleted ([RG35](../data-model/business-rules.md#rg35)). It copies the names it shows, so it survives the deletion of the admin, the user or the run |
| `models.AuditEntryRun` | Model | A run the entry keeps, by copied id ([RG36](../data-model/business-rules.md#rg36)) |
| `usecases.Admin` | Use case | [UC-M1](../use-cases/uc-m1-inspect-users.md) to [M5](../use-cases/uc-m5-audit-log.md). Calls `Accounts`, `Connections`, `Registry` and `Workflows` through interfaces, and writes the audit entry in the same transaction |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-07 | First version: overview, accounts, catalogue and services, connections, workflows and templates, triggers and runs, administration. | Jean-Marc |
| 2026-12-07 | `Connections.RenewWatches` and the `PurgeExpired` methods added, for the scheduled jobs of 3.5. | Jean-Marc |
| 2026-12-08 | Condition operators listed, from the former workflow engine page. | Jean-Marc |
| 2026-12-09 | `Accounts.ResendConfirmation` added (UC-A2, 3a); `Register` returns nothing, since its answer is the same for a used email. | Liam |
| 2026-12-09 | `SignIn.Lookup` also returns the session id, which `SignOut` takes: the session middleware has already found it. | Liam |
| 2026-12-09 | `Accounts.ResetPassword` returns the number of sessions it closed (UC-A6 output `sessions_closed`), which is logged. | Liam |
| 2026-12-10 | Catalogue (AREA-305): `NewRegistry` refuses repeated IDs; `OAuthSettings` gains `ClientID`, `ClientSecret`, `Account` and `Configured`; `FieldSpec.Options`; `Account`, `FieldError`, `ServiceError` and `usecases.Catalog` added. | Liam |
| 2026-12-10 | `WithGoogle` moves to `usecases.GoogleSignIn`, with `Begin`; `oauth.Flow`, `oauth.Google` and `NotConfigured` added (AREA-296). | Liam |
| 2026-12-10 | `Connections` methods as built; `Cipher.Seal` and `Open` bind a token to its row and column (AREA-306). | Liam |
| 2026-12-10 | Workflows (AREA-307): `catalog.ActionSpec.Check`; `models.Problem` becomes `graph.Issue` (Huma names schemas by type, and `Problem` is the error body); `Graph.Before`; `Workflows.Create`; `Checker.Check` takes the user; the comparison rules. | Liam |
| 2026-12-10 | Runs (AREA-308): `Event` moves to `engine` with `TriggeredBy`; `Submit` returns nothing (the worker inserts the run); `Start` takes a context and fails the runs a crash cut off. | Liam |
| 2026-12-10 | Triggers (AREA-309): `Arm` returns the state, `FireClocks` takes the time; `usecases.Runnable` holds RG22. | Liam |
| 2026-12-10 | A run by hand (AREA-312): `Workflows.Run`, `Triggers.RunNow`; `Submit` answers the run's id, made at submit; `SubmitIdle` and the count of jobs in flight. | Liam |
| 2026-12-23 | `catalog.ReactionSpec.Wait`, for the time block's `sleep`. | Liam |
