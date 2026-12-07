# 4. Backend

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-07 |
| **Owner** | Jean-Marc |
| **Sources** | [use cases](../use-cases/README.md), [data model](../data-model/README.md), [decisions](../../decisions/) |

## Purpose

This chapter is the developer's guide to the AREA server: how its code is organised, what each part does, how the parts work together, and where to add new code. It turns the [use cases](../use-cases/README.md) and the [data model](../data-model/README.md) into a design that can be built.

It holds text and diagrams first. Go appears only where a contract must be exact, such as the interface every service implements. The Go shown is a sketch: the code is the reference once it exists.

## The server at a glance

The server is one Go program. Clients reach it through a REST API. External services reach it through webhooks and push notifications, and it reaches them through their APIs. Everything it keeps is in PostgreSQL.

```mermaid
flowchart LR
    subgraph Clients
        WEB["Web client<br/>Next.js"]
        MOB["Mobile client<br/>Flutter"]
    end

    subgraph Server["AREA server (Go)"]
        API["HTTP API<br/>Gin, Huma"]
        COMP["Use cases<br/>account, catalog, connections,<br/>workflows, templates, notices, admin"]
        BG["Background work<br/>triggers, engine,<br/>scheduled jobs"]
        API --> COMP
        BG --> COMP
    end

    DB[("PostgreSQL")]
    EXT["External services<br/>GitHub, Gmail, Google Calendar,<br/>Discord, Spotify"]
    GOOGLE["Google sign-in"]
    SMTP["Mail server"]

    WEB -- "REST, cookie" --> API
    MOB -- "REST, bearer token" --> API
    EXT -- "webhooks, push" --> API
    GOOGLE -- "OAuth callback" --> API
    COMP --> DB
    BG --> DB
    BG -- "API calls, polling" --> EXT
    COMP -- "OAuth, revoke" --> EXT
    COMP --> SMTP
```

The server has two kinds of entry points:

- **Requests**: a client, a webhook or a callback calls the HTTP API, and the call ends with a response.
- **Background work**: the server acts on its own, without a client waiting. It detects Actions, runs workflows, refreshes tokens and deletes old records (4.8).

## Tech stack

| Concern | Choice | Status |
|---|---|---|
| Language | Go | [ADR 0001](../../decisions/0001-go-server.md) |
| HTTP framework | Gin | [ADR 0005](../../decisions/0005-gin-http-framework.md) |
| API style | REST, described with OpenAPI | [ADR 0015](../../decisions/0015-rest-api-with-openapi.md), proposed |
| OpenAPI description | Huma v2 with its Gin adapter `humagin`: generated from the typed routes, served at `/openapi.json` and `/docs` | [ADR 0019](../../decisions/0019-openapi-generated-with-huma.md), proposed |
| Command line | Cobra: `serve`, `migrate`, `seed`, `openapi` | Proposed |
| Database | PostgreSQL | [ADR 0002](../../decisions/0002-postgresql.md) |
| Database access | GORM, with its PostgreSQL driver. Models map the tables; the schema comes from the migrations | Proposed |
| Migrations | Goose: SQL files in `server/migrations/`, run by `migrate up` before `serve` | [Data model](../data-model/README.md#conventions). Goose proposed |
| Sessions | Random tokens stored as hashes, 7 days | [ADR 0010](../../decisions/0010-server-side-sessions.md), [ADR 0018](../../decisions/0018-sessions-last-seven-days.md) |
| Passwords | Argon2id (`golang.org/x/crypto/argon2`) | [Data model](../data-model/README.md#conventions) |
| Service tokens | AES-256-GCM, key from `AREA_ENCRYPTION_KEY` | [Data model](../data-model/README.md#conventions) |
| Passkeys | WebAuthn (`go-webauthn/webauthn`) | Proposed |
| OAuth 2.0 | `golang.org/x/oauth2`, for Google sign-in and service connections | Proposed |
| Scheduling | `time.Ticker` and goroutines | Proposed |
| Workflows | One JSON document, a graph of nodes and connections | [ADR 0003](../../decisions/0003-one-json-document-per-workflow.md), [ADR 0016](../../decisions/0016-workflows-as-graphs.md) |
| Event detection | Webhooks and push first, polling where there is none, the clock for time blocks | [ADR 0004](../../decisions/0004-webhooks-for-event-detection.md), [ADR 0017](../../decisions/0017-polling-triggers-with-poll-times.md) |
| Run progress | Server-Sent Events | [ADR 0009](../../decisions/0009-run-progress-events.md) |
| Linter and CI | golangci-lint with `depguard`, GitHub Actions | [ADR 0007](../../decisions/0007-github-actions-ci.md) |
| Tests | Go `testing`, `httptest` for fake services, `humatest` for routes | [Testing](../../development/testing.md) |
| Packaging | Docker image, started by Docker Compose | [ADR 0001](../../decisions/0001-go-server.md) |

"Proposed" rows are the defaults this chapter is written with. Each one gets an ADR before the code depends on it.

## Pages

| § | Page | Content | Status |
|---|---|---|---|
| 4.1 | [Project structure](project-structure.md) | The stack, the folders of `server/` by layer, the commands, and where new code goes | Draft |
| 4.2 | [Layers](layers.md) | The layers, their rules, and how a request crosses them | Draft |
| 4.3 | [Components](components.md) | Each functional area: its responsibility, its use cases, its tables, its files in each layer | Draft |
| 4.4 | Class diagrams | The types of each component | Not started |
| 4.5 | Services | How a service plugs in, one table per service, and how to add an Action | Not started |
| 4.6 | Workflow engine | From an event to a finished run | Not started |
| 4.7 | Sequences | The main flows across components, as sequence diagrams | Not started |
| 4.8 | Background work | What runs without a client, and when | Not started |
| 4.9 | HTTP API | Route groups, authentication, errors, OpenAPI, `/about.json` | Not started |
| 4.10 | Security | Passwords, sessions, tokens, signatures, logs | Not started |
| 4.11 | Configuration and deployment | Environment variables, Docker, boot sequence | Not started |
| 4.12 | Testing | What is tested at each layer, and how | Not started |

## Reading guide

| You want to… | Read |
|---|---|
| Find your way in the code | [4.1 Project structure](project-structure.md), then [4.3 Components](components.md) |
| Add an endpoint | [4.2 Layers](layers.md), then 4.9 HTTP API |
| Add a service, an Action or a REAction | 4.5 Services |
| Understand why a run failed | 4.6 Workflow engine, then 4.7 Sequences |
| Change a table | The [MLD](../data-model/mld.md), then the owner of the table in [4.3 Components](components.md#table-ownership) |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-07 | First version: the server at a glance, tech stack, pages and reading guide. | Jean-Marc |
| 2026-12-07 | Tech stack: Huma, Cobra, GORM, Goose, `x/oauth2`, `time.Ticker`. | Jean-Marc |
