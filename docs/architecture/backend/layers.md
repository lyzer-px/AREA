# 3.2 Layers

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-07 |
| **Owner** | Jean-Marc |
| **Chapter** | [3. Backend](README.md) |

## The layers

Each layer is a set of folders ([3.1](project-structure.md#the-server-folder)). A layer only calls the layers below it, never the ones above.

```mermaid
flowchart TB
    subgraph L1["1. Entry · cmd/"]
        CMD["Cobra commands<br/>serve, migrate, seed, openapi"]
    end
    subgraph L2["2. Interface · handlers/, scheduler/, triggers/"]
        HND["handlers/<br/>Huma routes on Gin, middleware"]
        BG["scheduler/, triggers/<br/>timers, webhooks, polling"]
    end
    subgraph L3["3. Business logic · usecases/, engine/"]
        UC["usecases/<br/>one file per area"]
        ENG["engine/<br/>runs workflows"]
    end
    subgraph L4["4. Data access · repositories/"]
        REP["repositories/<br/>GORM queries, transactions"]
    end
    subgraph L5["5. Data · models/, migrations/"]
        MOD["models/<br/>one struct per table"]
        MIG["migrations/<br/>Goose SQL"]
    end
    DB[("PostgreSQL")]

    SUP["Support packages, usable from layers 2 to 4:<br/>graph, catalog, services/*, auth, oauth, mail, logger, config"]

    CMD --> HND
    CMD --> BG
    HND --> UC
    BG --> UC
    BG --> ENG
    UC --> ENG
    UC --> REP
    ENG --> REP
    REP --> MOD
    MOD --> DB
    MIG --> DB
    L3 -.-> SUP
```

| # | Layer | Folders | Does | Never does |
|---|---|---|---|---|
| 1 | Entry | `main.go`, `cmd/`, `config/` | Reads the configuration, builds every object and connects them, starts the server, the workers and the scheduler, runs the migrations | Business rules |
| 2 | Interface | `handlers/`, `handlers/middleware/`, `scheduler/`, `triggers/` | Receives what comes from outside: an HTTP request, a webhook, a timer tick. Reads and checks the input's shape, calls one use case, turns the result or the error into a response | Business rules, queries |
| 3 | Business logic | `usecases/`, `engine/`, `graph/` | Carries out the use cases, step by step, and applies the [business rules](../data-model/business-rules.md), such as "only a `complete` workflow can be enabled" ([RG21](../data-model/business-rules.md#rg21)). Opens the transactions | HTTP, Gin, Huma, GORM |
| 4 | Data access | `repositories/`, `database/` | Runs the queries, one function per question the business logic asks. Turns "no row" into `ErrNotFound` | Rules, or deciding what a missing row means |
| 5 | Data | `models/`, `migrations/` | Describes the tables: Goose migrations create them, GORM models map them | Logic of any kind |

`triggers/` belongs to layer 2 because it receives events, like a handler receives requests. Deciding whether a workflow can run, and running it, is in layer 3.

## Rules

| # | Rule | Checked by |
|---|---|---|
| L1 | Only `handlers/` imports Gin and Huma ([ADR 0005](../../decisions/0005-gin-http-framework.md), [ADR 0019](../../decisions/0019-openapi-generated-with-huma.md)) | `depguard` |
| L2 | Only `repositories/`, `models/` and `database/` import GORM | `depguard` |
| L3 | A layer never imports a layer above it | `depguard` |
| L4 | Handlers call use cases, never repositories | `depguard` |
| L5 | Use cases reach repositories through interfaces they declare, so their tests use fakes | Review |
| L6 | Models are never sent to a client. Handlers copy what the client needs into a response type, so a field such as `password_hash` cannot leak | Review |
| L7 | `graph/` imports the standard library only | `depguard` |
| L8 | Only `services/` and `oauth/` call external APIs | `depguard` and review |
| L9 | A repository file writes only the tables it is named after ([3.3](components.md#table-ownership)) | Review |

The `depguard` settings live in `server/.golangci.yml` ([ADR 0007](../../decisions/0007-github-actions-ci.md)).

## One use case through the layers

[UC-W6](../use-cases/uc-w6-enable-disable-workflow.md), "Enable a workflow", in each layer. Simplified: the real use case also starts watching for the trigger's Action ([3.5](runtime-flows.md#enabling-a-workflow)).

**Model** (`models/workflow.go`): the `WORKFLOWS` table of the [MLD](../data-model/mld.md#workflows), as a struct.

```go
type Workflow struct {
    ID         uuid.UUID      `gorm:"type:uuid;primaryKey"`
    UserID     uuid.UUID      `gorm:"type:uuid;not null"`
    Name       string         `gorm:"not null"`
    Definition datatypes.JSON `gorm:"type:jsonb;not null"` // the graph (ADR 0016)
    Status     string         `gorm:"not null"`            // complete, draft or invalid
    Enabled    bool           `gorm:"not null"`
    CreatedAt  time.Time
    UpdatedAt  time.Time
}
```

**Repository** (`repositories/workflows.go`): the queries.

```go
func (r *Workflows) Get(ctx context.Context, userID, id uuid.UUID) (models.Workflow, error) {
    var w models.Workflow
    err := r.conn(ctx).Where("id = ? AND user_id = ?", id, userID).First(&w).Error
    if errors.Is(err, gorm.ErrRecordNotFound) {
        return w, ErrNotFound // also when another user owns it
    }
    return w, err
}
```

**Use case** (`usecases/workflows.go`): the steps and the rule. The repository is an interface.

```go
type WorkflowRepository interface {
    Get(ctx context.Context, userID, id uuid.UUID) (models.Workflow, error)
    SetEnabled(ctx context.Context, id uuid.UUID, enabled bool) error
}

// Enable carries out UC-W6.
func (u *Workflows) Enable(ctx context.Context, userID, id uuid.UUID) (models.Workflow, error) {
    var w models.Workflow
    err := u.tx.InTx(ctx, func(ctx context.Context) error {
        var err error
        if w, err = u.repo.Get(ctx, userID, id); err != nil {
            return notFoundOr(err, "workflow")
        }
        if w.Status != StatusComplete { // RG21
            return Invalid("workflow_not_complete", "Finish the workflow before enabling it")
        }
        w.Enabled = true
        return u.repo.SetEnabled(ctx, id, true)
    })
    return w, err
}
```

**Handler** (`handlers/workflows.go`): the route, declared with Huma. The input and output types become the OpenAPI description.

```go
type enableInput struct {
    ID uuid.UUID `path:"id" doc:"The workflow's id"`
}

type enableOutput struct {
    Body struct {
        WorkflowID    uuid.UUID `json:"workflow_id"`
        Enabled       bool      `json:"enabled"`
        WatchingSince time.Time `json:"watching_since"`
    }
}

func (h *Workflows) Register(api huma.API) {
    huma.Register(api, huma.Operation{
        OperationID: "enable-workflow",
        Method:      http.MethodPost,
        Path:        "/workflows/{id}/enable",
        Summary:     "Enable a workflow",
        Tags:        []string{"Workflows"},
    }, h.enable)
}

func (h *Workflows) enable(ctx context.Context, in *enableInput) (*enableOutput, error) {
    w, err := h.workflows.Enable(ctx, middleware.User(ctx).ID, in.ID)
    if err != nil {
        return nil, toHTTPError(err) // the error kind gives the status code
    }
    out := &enableOutput{}
    out.Body.WorkflowID, out.Body.Enabled, out.Body.WatchingSince = w.ID, true, w.UpdatedAt
    return out, nil
}
```

## How a request crosses the server

The same use case, as it runs:

```mermaid
sequenceDiagram
    autonumber
    actor U as User (web)
    participant MW as Gin middleware
    participant H as handlers.Workflows (Huma)
    participant UC as usecases.Workflows
    participant R as repositories.Workflows
    participant DB as PostgreSQL

    U->>MW: POST /workflows/{id}/enable, session cookie
    MW->>DB: find the session (through usecases.Sessions)
    DB-->>MW: user u_42
    MW->>H: request, with the user in the context
    Note over H: Huma checks the path parameter is a UUID, or answers 422
    H->>UC: Enable(u_42, wf_7)
    UC->>R: Get(u_42, wf_7), in a transaction
    R->>DB: SELECT … WHERE id AND user_id
    DB-->>R: row
    R-->>UC: models.Workflow
    alt status is complete
        UC->>R: SetEnabled(wf_7, true)
        R->>DB: UPDATE workflows
        UC-->>H: workflow, enabled
        H-->>U: 200, workflow_id, enabled, watching_since
    else draft or invalid
        UC-->>H: Invalid, transaction rolled back
        H-->>U: 422, with the reason
    end
```

The middleware runs before every handler, in this order:

```mermaid
flowchart TD
    IN(("Request")) --> RID["Give it a request id"]
    RID --> REC["Catch panics:<br/>a panic becomes a 500, logged with the request id"]
    REC --> LOG["Log method, route, status, duration.<br/>Never the body or the headers"]
    LOG --> PUB{"Public route?<br/>(sign-in, webhooks, health, about.json, docs)"}
    PUB -- Yes --> HANDLER["Huma handler"]
    PUB -- No --> SES{"Valid session?"}
    SES -- No --> R401(("401"))
    SES -- Yes --> ADM{"Admin route?"}
    ADM -- No --> HANDLER
    ADM -- Yes --> ROLE{"Role is admin?"}
    ROLE -- No --> R403(("403"))
    ROLE -- Yes --> HANDLER
    HANDLER --> OUT(("Response"))
```

## Errors

Each layer has its own errors, and each one translates the errors of the layer below:

- **Repositories** return `ErrNotFound` or `ErrDuplicate`, or the database error as it is.
- **Use cases** return one of the kinds below, from `usecases/errors.go`.
- **Handlers** turn the kind into a status code and a problem-details body ([RFC 9457](https://www.rfc-editor.org/rfc/rfc9457), Huma's format). The body is described in [3.6](http-api.md#errors).

| Kind | Meaning | Status |
|---|---|---|
| `NotFound` | The object does not exist, **or belongs to someone else**. Both get the same answer, so ids cannot be probed | 404 |
| `Invalid` | The action breaks a rule. Carries a code and the fields at fault. Huma gives the same status when the input's shape is wrong | 422 |
| `Conflict` | The state changed, or the value is taken, such as a username | 409 |
| `Unauthenticated` | No valid session, or a wrong webhook signature | 401 |
| `Forbidden` | Signed in, but not allowed, such as a non-admin on an admin route | 403 |
| `Limited` | Too many attempts, such as the sign-in [lockout](../use-cases/uc-a3-sign-in-local.md#lockout-rules) | 429 |
| `Unavailable` | An external service did not answer | 502 |
| Any other error | A bug or an outage. Logged with the request id; the response says nothing more | 500 |

```mermaid
flowchart LR
    R(("Repository error")) --> U{"Use case:<br/>what does it mean here?"}
    U -- "ErrNotFound" --> NF["NotFound"]
    U -- "ErrDuplicate" --> CF["Conflict"]
    U -- "Anything else" --> RAW["Returned as it is"]
    NF --> H{"Handler:<br/>a known kind?"}
    CF --> H
    RAW --> H
    H -- Yes --> MAP["Status from the table,<br/>code and message to the client"]
    H -- No --> LOG["Log it with the request id"] --> G500["500, generic message"]
```

## Transactions

- One use case is one transaction, opened by the use case with `InTx`, from `repositories/tx.go`.
- The transaction travels in the `context`. Every repository called during the use case uses it without knowing it.
- Calls to external services never run inside a transaction: a slow service would hold database locks. The use case saves first, commits, then calls out, or calls out first and saves the result.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-07 | First version: the four layers, their rules, an example through each layer, middleware, errors and transactions. | Jean-Marc |
| 2026-12-07 | Layers follow the folders: entry, interface, business logic, data access, data. Example rewritten with Huma and GORM; errors translated at each layer. | Jean-Marc |
| 2026-12-07 | Links to 3.5 Runtime flows. | Jean-Marc |
| 2026-12-08 | Link to 3.6 HTTP API for the error body. | Jean-Marc |
