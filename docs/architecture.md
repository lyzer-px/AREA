# Architecture

This document describes the layers of AREA and the path a workflow takes at runtime. The diagrams use Mermaid and render on GitHub.

## Layers

```mermaid
flowchart BT
    L1["<b>1. Persistence</b><br/>PostgreSQL, repositories"]
    L2["<b>2. Integration</b><br/>Service adapters, OAuth 2.0, webhooks, polling"]
    L3["<b>3. Execution</b><br/>Workflow engine, hooks"]
    L4["<b>4. Domain</b><br/>Workflow model, validation rules"]
    L5["<b>5. Application</b><br/>Use cases"]
    L6["<b>6. HTTP API</b><br/>Routes, authentication, OpenAPI"]
    L7["<b>7. API client</b><br/>Calls to the server API"]
    L8["<b>8. Presentation</b><br/>Pages, workflow editor"]
    L1 ~~~ L2 ~~~ L3 ~~~ L4 ~~~ L5 ~~~ L6 ~~~ L7 ~~~ L8
```

Each layer uses only the layers below it. Lower layers never import upper ones. Cross-cutting concerns (configuration and secrets, logging, health checks) are used by all layers.

| # | Layer | Responsibility | Where it lives |
|---|---|---|---|
| 1 | Persistence | Read and write PostgreSQL | `server/internal/store/`, `server/migrations/` |
| 2 | Integration | Talk to external services | `server/internal/services/` |
| 3 | Execution | Detect events and run workflows | `server/internal/engine/`, `server/internal/hooks/` |
| 4 | Domain | Workflow rules, checked on save | To decide |
| 5 | Application | Use cases for users | To decide |
| 6 | HTTP API | Routes, authentication, OpenAPI | `server/cmd/server/`, `server/internal/auth/`, rest to decide |
| 7 | API client | Calls to the server | `web/`, `mobile/` |
| 8 | Presentation | Screens and the workflow editor | `web/`, `mobile/` |

## Runtime flow

A hook detects an Action, the engine runs the workflow, and an adapter performs each REAction.

```mermaid
sequenceDiagram
    participant Ext as External service
    participant Hook as Hook
    participant Eng as Workflow engine
    participant Repo as Repository
    participant Adp as Service adapter

    Ext->>Hook: Event (webhook or poll)
    Hook->>Repo: Is this event already processed?
    Repo-->>Hook: No
    Hook->>Repo: Mark event as processed
    Hook->>Eng: Start workflow run
    Eng->>Repo: Load workflow
    Repo-->>Eng: Workflow JSON
    Eng->>Adp: Run each REAction in order
    Adp->>Ext: API call
    Ext-->>Adp: Response
    Adp-->>Eng: Result
```

If a REAction fails, the run stops and the app shows a warning to the user.

## Server

```mermaid
flowchart TB
    WEB["Web client"]
    MOB["Mobile client"]
    OIDC["Google sign-in"]
    EXT["Discord, Gmail, Google Calendar,<br/>GitHub, Spotify APIs"]
    DB[("PostgreSQL")]
    subgraph SERVER["Server (Go)"]
        API["HTTP API<br/>routes, auth, OpenAPI, discovery"]
        APP["Application<br/>use cases"]
        DOM["Domain<br/>workflow rules"]
        ENG["Workflow engine"]
        HOOKS["Hooks<br/>webhooks, polling, time block"]
        SVC["Service adapters"]
        STORE["Store<br/>repositories"]
    end
    WEB --> API
    MOB --> API
    OIDC --> API
    API --> APP
    APP --> DOM
    APP --> STORE
    HOOKS --> ENG
    ENG --> DOM
    ENG --> SVC
    ENG --> STORE
    HOOKS --> STORE
    HOOKS --> SVC
    SVC --> EXT
    EXT -- "webhooks" --> HOOKS
    STORE --> DB
```

- **HTTP API:** the only entry point for clients. Serves the OpenAPI description and the service discovery endpoint.
- **Application:** one use case per user action. Calls the domain and the store.
- **Domain:** workflow model and validation rules. No HTTP or database code.
- **Workflow engine:** runs a workflow's nodes in order and passes data between them.
- **Hooks:** receive webhooks, poll services, and fire time blocks. Each event is checked against `processed_events` first.
- **Service adapters:** one per service. Handle OAuth 2.0 and API calls.
- **Store:** repositories that read and write PostgreSQL.
- **Health endpoint and configuration:** cross-cutting. The health endpoint never exposes secrets.

## Clients

```mermaid
flowchart LR
    subgraph WEBC["Web client (browser)"]
        W1["Sign in, sign up"]
        W2["Subscribe to services"]
        W3["Workflow builder"]
        W4["List, enable, disable, monitor"]
    end
    subgraph MOBC["Mobile client (Flutter, Android)"]
        M1["Sign in, passkeys"]
        M2["List, enable, disable, monitor"]
        M3["Failure warnings in the app"]
    end
    API["Server HTTP API<br/>(OpenAPI contract)"]
    WEBC --> API
    MOBC --> API
```

- Both clients use the same server API, described by the OpenAPI contract.
- Both clients support at least two languages and meet WCAG AA.
- Only the web client builds workflows. The mobile client lists, enables, disables, and monitors them.
- Android first. iOS is a later target.
- Service subscription on mobile: to confirm.

## Database

PostgreSQL stores the server's state. Each workflow is one JSON document, so the engine loads a whole workflow in one query. Migrations are SQL files in `server/migrations/`.

| Table | Stores | Notes |
|---|---|---|
| `users` | id, username, email, password hash, role, confirmed at | Role is `user` or `admin`. Email confirmation is required. |
| `oidc_identities` | user id, provider, subject | Links a Google account (its `sub` ID) to a local user. |
| `passkeys` | credential ID, user id, public key, sign counter | Used for passkey sign-in. |
| `service_subscriptions` | user id, service, encrypted credentials, status, sync cursor | Status becomes `revoked` when access is withdrawn. Cursors: Gmail `historyId`, Calendar `syncToken`. |
| `workflows` | user id, name, definition (JSON), status | Status is `draft` (cannot run), `enabled`, or `disabled`. Drafts are hidden from the mobile list. |
| `processed_events` | workflow id, service, event ID, processed at | Unique per workflow and event. Prevents the same event from running a workflow twice. |
| `executions` (planned) | workflow id, started at, status, error | Run history, shown in the app and the admin panel. |
| `admin_audit` (planned) | admin id, action, target, created at | Actions taken by admins. |

- Passwords are stored as hashes only.
- Delegated credentials are encrypted before storage. The encryption key comes from the environment, never from the repository.
- Google-only accounts have no password hash (proposed).
