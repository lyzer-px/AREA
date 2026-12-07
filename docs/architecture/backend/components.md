# 3.3 Components

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-07 |
| **Owner** | Jean-Marc |
| **Chapter** | [3. Backend](README.md) |

## Overview

The code is split by layer ([3.1](project-structure.md)), but the work is split by area: accounts, workflows, runs… Each area below is a component. It implements a group of [use cases](../use-cases/README.md), owns a set of [tables](../data-model/mld.md), and has one file in each layer.

| Component | Responsibility | Use cases |
|---|---|---|
| `account` | Who the user is: registration, confirmation, the three ways to sign in, sessions, lockout, language, passkeys, account deletion | [UC-A1](../use-cases/uc-a1-register.md) to [UC-A12](../use-cases/uc-a12-delete-account.md), except UC-A8, which is on the phone |
| `catalog` | What AREA can do: the service contract, the registry of services, their Actions and REActions, and whether an admin disabled a service | [UC-S1](../use-cases/uc-s1-browse-catalogue.md), [UC-M3](../use-cases/uc-m3-disable-service.md) (the state), `/about.json` |
| `connections` | The user's accounts at each service: OAuth connection, tokens and their refresh, revocation | [UC-S2](../use-cases/uc-s2-connect-service.md), [UC-S3](../use-cases/uc-s3-disconnect-service.md), [UC-S4](../use-cases/uc-s4-reconnect-service.md), [UC-X3](../use-cases/uc-x3-refresh-token.md), [UC-X4](../use-cases/uc-x4-mark-revoked.md) |
| `workflows` | The user's workflows: saving, checking against the structure rules, status, enabling, deleting, JSON export and import | [UC-W1](../use-cases/uc-w1-create-workflow.md) to [UC-W7](../use-cases/uc-w7-delete-workflow.md), [UC-T3](../use-cases/uc-t3-copy-json.md), [UC-T4](../use-cases/uc-t4-import-json.md) |
| `templates` | Ready-made workflows, built in or made by users | [UC-T1](../use-cases/uc-t1-browse-templates.md), [UC-T2](../use-cases/uc-t2-add-template.md), [UC-T5](../use-cases/uc-t5-create-template.md) |
| `triggers` | Noticing that an Action happened: webhooks, push, polling, the clock. Skipping events already seen. Handing each new event to the engine | [UC-X1](../use-cases/uc-x1-detect-action.md) |
| `engine` | Running workflows: the queue, the 20 workers, each step, the run records, live progress | [UC-X2](../use-cases/uc-x2-run-workflow.md), [UC-W8](../use-cases/uc-w8-run-history.md), [UC-W9](../use-cases/uc-w9-view-run.md) |
| `notices` | What the user must know: failed, stopped and partial runs, services to reconnect | [UC-W10](../use-cases/uc-w10-failures-warnings.md) |
| `admin` | The admin area: inspecting users, disabling and banning, account emails, the audit log | [UC-M1](../use-cases/uc-m1-inspect-users.md), [UC-M2](../use-cases/uc-m2-disable-ban-user.md), [UC-M3](../use-cases/uc-m3-disable-service.md), [UC-M4](../use-cases/uc-m4-send-account-email.md), [UC-M5](../use-cases/uc-m5-audit-log.md) |
| `health` | Whether the server and its dependencies work | [UC-X5](../use-cases/uc-x5-report-health.md) |

## Files in each layer

Where each component lives. `internal/` is left out of the paths.

| Component | Interface (layer 2) | Business logic (layer 3) | Data access (layer 4) |
|---|---|---|---|
| `account` | `handlers/account.go`, `sessions.go`, `google.go`, `passkeys.go` | `usecases/account.go`, `signin.go`, `passkeys.go`, `password_reset.go`, `account_deletion.go` | `repositories/users.go`, `sessions.go`, `passkeys.go` |
| `catalog` | `handlers/catalog.go` | `catalog/`, with the `services/*` packages | `repositories/services.go` |
| `connections` | `handlers/connections.go`, `scheduler/` (token refresh) | `usecases/connections.go` | `repositories/subscriptions.go` |
| `workflows` | `handlers/workflows.go` | `usecases/workflows.go`, `workflow_check.go`, with `graph/` | `repositories/workflows.go` |
| `templates` | `handlers/templates.go` | `usecases/templates.go` | `repositories/templates.go` |
| `triggers` | `handlers/hooks.go`, `triggers/`, `scheduler/` (polling, clock) | `triggers/` (what can run) | `repositories/triggers.go` |
| `engine` | `handlers/runs.go` | `engine/`, `usecases/runs.go` | `repositories/runs.go` |
| `notices` | `handlers/notices.go` | `usecases/notices.go` | `repositories/notices.go` |
| `admin` | `handlers/admin.go` | `usecases/admin.go` | `repositories/audit.go` |
| `health` | `handlers/health.go` | `usecases/health.go` | None |

Shared by several components:

| Package | Role |
|---|---|
| `graph/` | The workflow document of [ADR 0016](../../decisions/0016-workflows-as-graphs.md): nodes, connections, parsing, and the structure rules of [UC-W3](../use-cases/uc-w3-save-workflow.md). Pure, used by `workflows`, `templates` and `engine` |
| `services/<id>/` | One per external service, implementing the contract of `catalog` ([3.4](class-model.md#catalogue-and-services)) |
| `auth/`, `oauth/`, `mail/`, `logger/`, `config/` | Technical support with no business rules ([3.1](project-structure.md#the-server-folder)) |

## How the components call each other

An arrow means "the business logic of one calls the business logic of the other". Every call goes through an interface declared by the caller ([below](#calling-another-component)).

```mermaid
flowchart TB
    API["api/<br/>router, middleware"]

    subgraph USER["Called by users"]
        ACC["account"]
        WF["workflows"]
        TPL["templates"]
        ADM["admin"]
        NOT["notices"]
    end

    subgraph SERVICE["Services"]
        CAT["catalog"]
        CON["connections"]
        SVC["services/*"]
    end

    subgraph RUN["Running workflows"]
        TRG["triggers"]
        ENG["engine"]
    end

    API -- "session lookup" --> ACC

    ACC -- "revoke everything<br/>(UC-A12)" --> CON
    ADM -- "disable, ban, emails" --> ACC
    ADM -- "remove on ban" --> CON
    ADM -- "disable a service" --> CAT
    ADM -- "a user's workflows" --> WF
    ADM -- "runs to keep" --> ENG

    TPL -- "read a workflow<br/>(UC-T5)" --> WF
    WF -- "check nodes" --> CAT
    WF -- "connected services" --> CON
    WF -- "start or stop watching" --> TRG

    CON -- "OAuth settings, revoke" --> CAT
    CON -- "reconnect notice" --> NOT
    CON -- "stop watching" --> TRG

    TRG -- "detection" --> CAT
    TRG -- "tokens, status" --> CON
    TRG -- "new event" --> ENG

    ENG -- "load the workflow" --> WF
    ENG -- "REAction handlers" --> CAT
    ENG -- "tokens, revoked" --> CON
    ENG -- "run ended badly" --> NOT

    CAT -.->|"registered at startup"| SVC
```

Reading the diagram:

- **`catalog` and `notices` call no other component.** Many components depend on them, so they stay simple.
- **A paused workflow is not a stored state.** A workflow runs only if it is enabled and `complete`, and every service it uses is enabled and has an active subscription ([RG22](../data-model/business-rules.md#rg22)). `triggers` checks this before handing over an event. So revoking access ([UC-X4](../use-cases/uc-x4-mark-revoked.md)) or disabling a service ([UC-M3](../use-cases/uc-m3-disable-service.md)) needs no call to `workflows`: reconnecting or enabling again is enough to resume.
- **Some calls go both ways**, such as `connections` and `triggers`. This is allowed because each side only knows a small interface, wired in `cmd/serve.go`, so Go packages never import each other in a cycle.
- `health` is not shown: it calls only `database/` and reads the state of the scheduler and the workers.

## Table ownership

Each table belongs to one component. Only that component's repository file writes it ([L9](layers.md#rules)). Another component that needs the data asks the owner's business logic.

| Component | Tables |
|---|---|
| `account` | [USERS](../data-model/data-dictionary.md#users), [GOOGLE_IDENTITIES](../data-model/data-dictionary.md#google_identities), [SESSIONS](../data-model/data-dictionary.md#sessions), [ACCOUNT_TOKENS](../data-model/data-dictionary.md#account_tokens), [PASSKEYS](../data-model/data-dictionary.md#passkeys), [PASSKEY_CHALLENGES](../data-model/data-dictionary.md#passkey_challenges), [SIGN_IN_LOCKS](../data-model/data-dictionary.md#sign_in_locks) |
| `catalog` | [SERVICES](../data-model/data-dictionary.md#services) |
| `connections` | [SUBSCRIPTIONS](../data-model/data-dictionary.md#subscriptions) |
| `workflows` | [WORKFLOWS](../data-model/data-dictionary.md#workflows) |
| `templates` | [TEMPLATES](../data-model/data-dictionary.md#templates) |
| `triggers` | [TRIGGER_STATES](../data-model/data-dictionary.md#trigger_states), [PROCESSED_EVENTS](../data-model/data-dictionary.md#processed_events) |
| `engine` | [RUNS](../data-model/data-dictionary.md#runs), [RUN_STEPS](../data-model/data-dictionary.md#run_steps) |
| `notices` | [NOTICES](../data-model/data-dictionary.md#notices) |
| `admin` | [AUDIT_ENTRIES](../data-model/data-dictionary.md#audit_entries), [AUDIT_ENTRY_RUNS](../data-model/data-dictionary.md#audit_entry_runs) |
| `health` | None |

Deleting rows is the one exception: `ON DELETE CASCADE` in the [MLD](../data-model/mld.md) removes the rows of other components when a user or a workflow is deleted. That is the database applying the MLD's rules, not a component writing another's table.

## The components one by one

### `account`

- **Owns** who the user is, and every way of proving it.
- **Gives others** the session lookup for the middleware, a user's state and language (for email and admin), and the actions an admin takes on an account: disable, ban, lift a ban, send an account email.
- **Uses** `connections` to revoke everything when an account is deleted, and `mail/` and `auth/`.
- **Notes:** the largest component. Its business logic is split into several files in `usecases/`: `account.go`, `signin.go`, `passkeys.go`, `password_reset.go`, `account_deletion.go`.

### `catalog`

- **Owns** the list of services. The list is code: each `services/<id>` package describes its Actions and REActions, and `cmd/serve.go` registers them. Only the enabled state is stored.
- **Gives others** the description of any Action or REAction (fields, published keys, detection), its handler, the OAuth settings of a service, and whether a service is enabled.
- **At startup**, the `serve` command adds a `SERVICES` row, enabled, for every registered service that has none ([3.1](project-structure.md#the-commands)).

### `connections`

- **Owns** the link between a user and their account at a service, and the tokens, encrypted.
- **Gives others** a valid access token for a user and a service, refreshed if needed, one refresh at a time per subscription. A subscription's state: active or revoked.
- **Uses** `catalog` for each service's OAuth settings and revoke call, `notices` for the reconnect notice, and `triggers` to stop watching a service the user disconnected.

### `workflows`

- **Owns** the workflow documents, their status (`complete`, `draft`, `invalid`), the `missing` and `errors` lists, and the `enabled` flag.
- **Gives others** a workflow's graph, for a run or a template.
- **Uses** `graph` for the structure rules, `catalog` to check each node's fields, `connections` to know which services are connected (a missing one makes a draft), and `triggers` to start watching when a workflow is enabled and to stop when it is disabled, changed or deleted.

### `templates`

- **Owns** the templates: built-in ones and those users made.
- **Uses** `workflows` to copy a workflow into a new template ([UC-T5](../use-cases/uc-t5-create-template.md)). Starting from a template stores nothing: the editor opens with a copy ([UC-T2](../use-cases/uc-t2-add-template.md)).

### `triggers`

- **Owns** what is being watched for each enabled workflow (its cursor, its next check, its external hook id) and the events already seen.
- **Receives** webhooks and push notifications at `POST /hooks/{service}`. On a schedule, it polls services and fires time blocks.
- **For each new event**, it checks the workflow can run ([RG22](../data-model/business-rules.md#rg22)), claims the event id once, and hands the event to `engine`.
- **Uses** `catalog` for each service's way of detecting, and `connections` for tokens.

### `engine`

- **Owns** the runs and their steps.
- **Runs** each event through the workflow's graph, on at most 20 workers for the whole server. Records each step and the outcome, streams progress, and deletes records after 15 days.
- **Uses** `workflows` to load the graph, `catalog` for each REAction's handler, `connections` for tokens, and `notices` when a run fails, stops or ends partial.
- The details are in [3.4](class-model.md#triggers-and-runs) and [3.5](runtime-flows.md#from-an-event-to-a-finished-run).

### `notices`

- **Owns** the notices shown to the user, and whether they were seen.
- **Calls nobody.** `engine` and `connections` create notices; the clients read them.

### `admin`

- **Owns** the audit log. Every admin action writes an entry, and the entry copies the names it needs, so it survives the deletion of what it names.
- **Uses** `account` for user actions, `connections` to remove a banned user's services, `catalog` to disable a service, `workflows` to show a user's workflows, and `engine` to keep the runs an entry links to.

### `health`

- **Reports** whether the database answers, whether the scheduler and the workers are running, and the server's version. It never shows a secret.

## Calling another component

Each component's business logic is a struct, such as `usecases.Workflows` or `engine.Engine`. When it needs another component, it declares the small interface it needs, in its own file, and `cmd/serve.go` passes the other component's struct. Go accepts it as soon as the methods match.

```go
// engine/engine.go — what the engine needs from notices.
type Notices interface {
    RunEnded(ctx context.Context, userID, runID uuid.UUID, outcome string) error
}
```

```go
// usecases/notices.go — notices does not know the engine exists.
func (u *Notices) RunEnded(ctx context.Context, userID, runID uuid.UUID, outcome string) error {
    // creates a run_failed, run_stopped or run_partial notice
}
```

```go
// cmd/serve.go — the only place that builds and connects everything.
notices := usecases.NewNotices(repositories.NewNotices(db))
runner := engine.New(repositories.NewRuns(db), catalog, connections, workflows, notices)
```

Rules for these interfaces:

- They use ids, strings, times, models, and types from `graph` and `catalog`.
- They are small: one to three methods, named after what the caller needs.
- In tests, the caller uses a fake that implements the interface. No other component runs.

## A use case across components

Most use cases stay inside one component. Deleting an account ([UC-A12](../use-cases/uc-a12-delete-account.md)) is the widest. One lane per component:

```mermaid
flowchart TB
    subgraph L1["account"]
        A1(("Delete my account")) --> A2{"Confirmation<br/>valid?"}
        A2 -- No --> A3["Count a failed password<br/>towards the lockout"] --> AEND1(("Refused"))
        A2 -- Yes --> A4{"Only admin?"}
        A4 -- Yes --> AEND2(("Refused"))
        A4 -- No --> A5["Ask connections<br/>to revoke everything"]
        A6["DELETE the user.<br/>CASCADE removes sessions, passkeys,<br/>workflows, runs, notices…"]
        A7["Send the last email,<br/>naming any service<br/>that could not be reached"]
        A8(("Account deleted"))
    end

    subgraph L2["connections"]
        C1["For each subscription"] --> C2["Ask triggers to stop<br/>watching this service"]
        C2 --> C3{"Revoke the token<br/>at the service"}
        C3 -- "OK" --> C4["Next"]
        C3 -- "Unreachable" --> C5["Remember the service"] --> C4
    end

    subgraph L3["triggers"]
        T1["Remove the webhooks and<br/>push watches it registered"]
    end

    subgraph L4["engine"]
        E1["Runs in progress finish.<br/>Their record is not written:<br/>the user's rows are gone"]
    end

    A5 --> C1
    C2 -.-> T1
    C4 --> A6
    A6 -.-> E1
    A6 --> A7 --> A8
```

The audit entries about the user stay: they copied the usernames and have no foreign key to `USERS` ([MLD](../data-model/mld.md#administration)).

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-07 | First version: ten components, their calls, table ownership, how one component calls another, and account deletion across components. | Jean-Marc |
| 2026-12-07 | Components are areas across the layer folders: files of each component in each layer; calls wired in `cmd/serve.go`. | Jean-Marc |
| 2026-12-07 | Links to 3.5 Runtime flows. | Jean-Marc |
