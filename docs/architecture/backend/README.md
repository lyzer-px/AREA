# 3. Backend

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
- **Background work**: the server acts on its own, without a client waiting. It detects Actions, runs workflows, refreshes tokens and deletes old records ([3.5](runtime-flows.md#background-work)).

## Principles

| # | Principle | Where it shows |
|---|---|---|
| P1 | **All the logic is in the server.** The web and mobile clients only show data and collect input, through one HTTP API | [3.2 Layers](layers.md) |
| P2 | **Only the server reaches PostgreSQL and the external services.** A client, including the Next.js server of the web client, only calls the HTTP API ([ADR 0013](../../decisions/0013-nextjs-web-client.md)) | [The server at a glance](#the-server-at-a-glance) |
| P3 | **Adding a service touches its own package and one registry line.** Nothing else lists the services: the catalogue, `/about.json` and the editor read the registry ([UC-S1](../use-cases/uc-s1-browse-catalogue.md#identifiers)) | [3.4 Class model](class-model.md#catalogue-and-services) |
| P4 | **Secrets come from the environment.** They never appear in the repository, in logs, or in the health report | [3.8](configuration-and-deployment.md#environment-variables), [3.7](security.md#secrets-and-logs) |
| P5 | **Failures are shown in the app.** The server records them as notices; it does not email the user about a failed run ([UC-W10](../use-cases/uc-w10-failures-warnings.md)) | [3.3 Components](components.md) |
| P6 | **The whole stack starts with Docker Compose**, the server on port 8080 | [3.8 Configuration and deployment](configuration-and-deployment.md) |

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
| OAuth 2.0 | `golang.org/x/oauth2`, for Google sign-in and service connections; `coreos/go-oidc` to check Google's ID tokens | Proposed |
| Scheduling | `time.Ticker` and goroutines | Proposed |
| Workflows | One JSON document, a graph of nodes and connections | [ADR 0003](../../decisions/0003-one-json-document-per-workflow.md), [ADR 0016](../../decisions/0016-workflows-as-graphs.md) |
| Event detection | Webhooks and push first, polling where there is none, the clock for time blocks | [ADR 0004](../../decisions/0004-webhooks-for-event-detection.md), [ADR 0017](../../decisions/0017-polling-triggers-with-poll-times.md) |
| Run progress | Server-Sent Events | [ADR 0009](../../decisions/0009-run-progress-events.md) |
| Linter and CI | golangci-lint with `depguard`, GitHub Actions | [ADR 0007](../../decisions/0007-github-actions-ci.md) |
| Tests | Go `testing`, `httptest` for fake services, `humatest` for routes | [Testing](../../development/testing.md) |
| Packaging | Docker image, started by Docker Compose | [ADR 0001](../../decisions/0001-go-server.md) |

"Proposed" rows are the defaults this chapter is written with. Each one gets an ADR before the code depends on it.

## Glossary

The words used in this chapter, and in the code.

| Term | Meaning |
|---|---|
| Service | An external platform AREA works with, such as GitHub or Gmail. Identified by a fixed key, such as `github` |
| Action | An event AREA can detect in a service, such as "a new issue is opened". It starts a workflow |
| REAction | A task AREA can carry out in a service, such as "post a message" |
| Catalogue | The list of services with their Actions and REActions. It is code, registered at startup |
| Subscription | A user's connected account at a service, with its OAuth tokens. Managed by the `connections` component. Active or revoked |
| Delegated credential | An OAuth 2.0 token that lets AREA act for a user at a service. Stored encrypted |
| Workflow | A graph of nodes and connections, owned by one user ([ADR 0016](../../decisions/0016-workflows-as-graphs.md)) |
| Node | One box in a workflow: a **trigger** (the Action), a **reaction** (a REAction) or a **condition** |
| Connection | In a workflow, a link from one node to the next. A condition has two outputs, `then` and `else`. Not to be confused with the `connections` component |
| Condition | A node that tests values with `all` or `any` of its tests, and sends the run to `then` or `else` |
| Status | What the server found when it checked a saved workflow: `complete`, `draft` (something missing) or `invalid` (something wrong). Only a `complete` workflow can be enabled |
| Enabled | The user's choice to let a workflow run. Separate from the status |
| Detection | How an Action is noticed: **webhook** or **push** (the service calls AREA), **polling** (AREA asks the service at the node's poll times), or the **clock** (time blocks) |
| Time block | A trigger fired by the clock, with no external service |
| Event | One occurrence of an Action, with its id and the values it publishes. An event id is processed once per workflow |
| Run | One execution of a workflow, started by an event. Ends as `succeeded`, `partial`, `failed` or `stopped` |
| Step | One node of a run. Ends as `succeeded`, `failed` or `not_run` |
| Notice | A message the user sees in the app: a run that failed, stopped or ended partial, or a service to reconnect |
| Template | A ready-made workflow, built in or made by a user, to start a new workflow from |
| Audit entry | The record of one admin action. Never changed nor deleted |

## Pages

| § | Page | Content | Status |
|---|---|---|---|
| 3.1 | [Project structure](project-structure.md) | The stack, the folders of `server/` by layer, the commands, and where new code goes | Draft |
| 3.2 | [Layers](layers.md) | The layers, their rules, and how a request crosses them | Draft |
| 3.3 | [Components](components.md) | Each functional area: its responsibility, its use cases, its tables, its files in each layer | Draft |
| 3.4 | [Class model](class-model.md) | The main classes of each area, their relationships and descriptions, including the contract every service implements and how to add an Action | Draft |
| 3.5 | [Runtime flows](runtime-flows.md) | What happens when the server runs: workflow, subscription, run and step states, from an event to a finished run, tokens, sign-in, OAuth, background work, stopping. State, activity and sequence diagrams | Draft |
| 3.6 | [HTTP API](http-api.md) | Conventions, authentication, every route by group, errors, OpenAPI, `/about.json`, `/health` | Draft |
| 3.7 | [Security](security.md) | What is protected, threats, passwords, tokens, sessions, OAuth, service tokens, keys, hooks, authorization, audit, input, secrets, limits | Draft |
| 3.8 | [Configuration and deployment](configuration-and-deployment.md) | Environments, the Compose stack, environment variables, the server image, boot sequence, production, deploying and rolling back, logs | Draft |
| 3.9 | Testing | What is tested at each layer, and how | Not started |

## Reading guide

| You want to… | Read |
|---|---|
| Find your way in the code | [3.1 Project structure](project-structure.md), then [3.3 Components](components.md) |
| Add an endpoint | [3.2 Layers](layers.md), then [3.6 HTTP API](http-api.md#adding-an-endpoint) |
| Add a service, an Action or a REAction | [3.4 Class model](class-model.md#catalogue-and-services) |
| Understand why a run failed | [3.4 Class model](class-model.md#triggers-and-runs), then [3.5 Runtime flows](runtime-flows.md#from-an-event-to-a-finished-run) |
| Change a table | The [MLD](../data-model/mld.md), then the owner of the table in [3.3 Components](components.md#table-ownership) |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-07 | First version: the server at a glance, tech stack, pages and reading guide. | Jean-Marc |
| 2026-12-07 | Tech stack: Huma, Cobra, GORM, Goose, `x/oauth2`, `time.Ticker`. | Jean-Marc |
| 2026-12-07 | Principles and glossary added, from the former overview page. | Jean-Marc |
| 2026-12-07 | Pages 3.4 to 3.8 merged into two: 3.4 Class model and 3.5 Runtime flows. Later pages renumbered 3.6 to 3.9. | Jean-Marc |
| 2026-12-07 | 3.5 Runtime flows drafted. | Jean-Marc |
| 2026-12-08 | 3.6 HTTP API drafted. | Jean-Marc |
| 2026-12-08 | 3.8 Configuration and deployment drafted. | Jean-Marc |
| 2026-12-08 | 3.7 Security drafted; `go-oidc` added to the tech stack. | Jean-Marc |
