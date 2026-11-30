# Architecture overview

AREA is a suite inspired by IFTTT and Zapier. Users connect services, then build workflows that run when an Action happens in one of them. The server holds all the business logic. The web and Flutter clients only present data and collect input.

## Goals

- One server with all the logic, exposed through one HTTP API.
- A workflow that runs end to end: a trigger, at least two reactions, and one condition.
- Adding a service means adding one module and one registry entry.
- Both clients in at least two languages, meeting WCAG AA.
- The full stack starts with Docker Compose.

## Non-goals

- Building workflows on mobile. The subject puts the builder on the web client only.
- AI automation in the editor.
- Email notifications for failures. Failures appear in the app only.

## Glossary

| Term | Meaning |
| --- | --- |
| Service | An external platform, such as Gmail or GitHub |
| Action | An event that AREA detects in a service |
| REAction | A task that AREA performs in a service |
| Hook | Code that detects Actions: webhooks, polling, or the time block |
| Trigger node | The node that represents the Action |
| Reaction node | A node that represents a REAction |
| Condition node | An optional node that sends the run into one of its branches: `if` or `else`. `else if` is a bonus |
| Workflow | A trigger, a chain of reactions, and at most one condition |
| AREA | The smallest workflow: one Action linked to one REAction |
| Draft | A saved workflow that cannot run, because a required field is missing |
| Time block | A trigger that runs a workflow periodically, in minutes, hours, days, months, or years |
| Delegated credential | An OAuth 2.0 token that lets AREA act for a user on a service |

## Layers

A layer uses only the layers below it. Lower layers never import upper ones. The domain is layer 1 because it imports nothing, so every layer above it can use it.

```mermaid
flowchart BT
    L1["<b>1. Domain</b><br/>Workflow model, validation rules, pure"]
    L2["<b>2. Persistence</b><br/>PostgreSQL, repositories"]
    L3["<b>3. Integration</b><br/>Service adapters, OAuth 2.0, mail, webhooks, polling"]
    L4["<b>4. Execution</b><br/>Workflow engine, hooks"]
    L5["<b>5. Application</b><br/>Use cases"]
    L6["<b>6. HTTP API</b><br/>Routes, authentication, OpenAPI"]
    L7["<b>7. API client</b><br/>Calls to the server API"]
    L8["<b>8. Presentation</b><br/>Pages, workflow editor"]
    L1 ~~~ L2 ~~~ L3 ~~~ L4 ~~~ L5 ~~~ L6 ~~~ L7 ~~~ L8
```

Cross-cutting concerns (configuration, secrets, logging, health checks) are used by all layers. Configuration comes from environment variables: `AREA_ENCRYPTION_KEY`, `AREA_PUBLIC_URL` (the base URL in email links), and the SMTP settings. **Decided.**

| # | Layer | Responsibility | Where it lives |
| --- | --- | --- | --- |
| 1 | Domain | Workflow model and validation rules. Imports nothing | `server/internal/domain/` |
| 2 | Persistence | Read and write PostgreSQL | `server/internal/store/`, `server/migrations/` |
| 3 | Integration | Talk to external services and send account email | `server/internal/services/`, `server/internal/mail/` |
| 4 | Execution | Detect events and run workflows | `server/internal/engine/`, `server/internal/hooks/` |
| 5 | Application | One use case per user action | `server/internal/app/` |
| 6 | HTTP API | Routes (Gin), authentication, OpenAPI | `server/cmd/server/`, `server/internal/api/`, `server/internal/auth/` |
| 7 | API client | Calls to the server, generated from the OpenAPI description | `web/src/api/`, `mobile/lib/api/` |
| 8 | Presentation | Screens and the workflow editor | `web/src/`, `mobile/lib/` |

Layers 7 and 8 use these folders. Layer 7 is generated from the OpenAPI description, and nobody edits it by hand ([ADR 0012](../decisions/0012-generated-api-clients.md)). **Decided.**

## Components

### Server

```mermaid
flowchart TB
    WEB["Web client"]
    MOB["Mobile client"]
    OIDC["Google sign-in"]
    EXT["Discord, Gmail, Google Calendar,<br/>GitHub, Spotify APIs"]
    DB[("PostgreSQL")]
    SMTP["SMTP server"]
    subgraph SERVER["Server (Go)"]
        API["HTTP API<br/>routes, auth, OpenAPI, discovery"]
        APP["Application<br/>use cases"]
        DOM["Domain<br/>workflow rules"]
        ENG["Workflow engine"]
        HOOKS["Hooks<br/>webhooks, polling, time block"]
        SVC["Service adapters"]
        STORE["Store<br/>repositories"]
        MAIL["Mailer<br/>SMTP"]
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
    APP --> MAIL
    MAIL --> SMTP
```

- **HTTP API:** the only entry point for clients. Calls the application layer only. Serves the OpenAPI description and the service discovery endpoint. Receives provider webhooks at `POST /hooks/{service}`.
- **Application:** one use case per user action. Calls the domain, the store and the mailer.
- **Domain:** layer 1. Workflow model and validation rules (`Validate`). Pure: no HTTP, database or I/O code.
- **Workflow engine:** runs a workflow's nodes in order and passes data between them.
- **Hooks:** receive webhooks, poll services, and fire time blocks. Each event goes to the event sink, which checks `processed_events` before a run starts.
- **Service adapters:** one per service. Handle OAuth 2.0 and API calls.
- **Mailer:** sends confirmation and reset emails over SMTP. Mailpit catches them in development.
- **Store:** repositories that read and write PostgreSQL.
- **Health endpoint and configuration:** cross-cutting. The health endpoint never exposes secrets.

### Clients

```mermaid
flowchart LR
    subgraph WEBC["Web client (browser)"]
        W1["Sign in, sign up"]
        W2["Subscribe to services"]
        W3["Workflow builder"]
        W4["List, enable, disable, monitor"]
    end
    subgraph MOBC["Mobile client (Flutter, Android and iOS)"]
        M1["Sign in, passkeys"]
        M2["List, enable, disable, monitor"]
        M3["Failure warnings in the app"]
    end
    API["Server HTTP API<br/>(OpenAPI contract)"]
    WEBC --> API
    MOBC --> API
```

- Both clients use the same server API, described by the OpenAPI contract.
- Both support at least two languages and meet WCAG AA.
- Only the web client builds workflows. The mobile client lists, enables, disables, and monitors them.
- Android and iOS apps, built from day 1.
- Subscriptions are made on the web client only. The mobile client shows their status and the reconnect notice.

## Dependency rules

Decided.

1. **Downward only.** A layer imports only the layers below it.
2. **The domain is pure.** It is layer 1 and imports nothing from other layers.
3. **Clients use the HTTP API only.** They never reach PostgreSQL or an external service.
4. **Adapters are the only bridges to external services.** Hooks and the engine call services through them.
5. **Secrets come from the environment.** They never appear in logs or in the repository.
6. **One service, one module.** Adding a service changes its own module and the registry, nothing else.
7. **Gin stays in the HTTP API.** Only the HTTP API layer imports the Gin framework ([ADR 0005](../decisions/0005-gin-http-framework.md)).
8. **CI enforces rules 1, 2, 4 and 7.** The `depguard` linter, configured in `server/.golangci.yml`, fails the build on an import that breaks them ([ADR 0007](../decisions/0007-github-actions-ci.md)).

## Repository layout

```text
area/
├── server/
│   ├── cmd/server/        entry point
│   ├── internal/
│   │   ├── api/           Gin routes, and openapi.yaml, embedded (layer 6)
│   │   ├── app/           use cases (layer 5)
│   │   ├── auth/          login, Google sign-in, passkeys, credentials
│   │   ├── domain/        workflow model and validation rules (layer 1)
│   │   ├── engine/        workflow execution (layer 4)
│   │   ├── hooks/         webhooks, polling, time block (layer 4)
│   │   ├── mail/          SMTP mailer (layer 3)
│   │   ├── services/      one folder per service (layer 3)
│   │   ├── store/         PostgreSQL access (layer 2)
│   │   └── health/        health endpoint
│   ├── migrations/        SQL schema
├── web/                   web client and workflow builder
├── mobile/                Flutter client
├── docs/                  this documentation
├── .github/workflows/     CI
├── docker-compose.yml
├── .env.example
├── README.md
└── HOWTOCONTRIBUTE.md
```

The domain (`domain/`) is layer 1. The application (`app/`) and HTTP API (`api/`) folders hold layers 5 and 6.
