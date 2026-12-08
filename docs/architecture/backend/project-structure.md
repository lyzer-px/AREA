# 3.1 Project structure

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-07 |
| **Owner** | Jean-Marc |
| **Chapter** | [3. Backend](README.md) |

## Principle

The folders follow the layers ([3.2](layers.md)). A request goes down the tree: a Cobra command starts the server, a handler receives the request, a use case applies the business rules, a repository reads or writes the models, and the models map the tables.

```mermaid
flowchart LR
    CMD["cmd/<br/>Cobra commands"] --> HND["internal/handlers/<br/>routes, middleware"]
    CMD --> SCH["internal/scheduler/<br/>internal/triggers/"]
    HND --> UC["internal/usecases/<br/>internal/engine/"]
    SCH --> UC
    UC --> REPO["internal/repositories/<br/>queries"]
    REPO --> MOD["internal/models/<br/>tables"]
    MOD --> DB[("PostgreSQL")]
    MIG["migrations/<br/>Goose"] --> DB
```

## Stack used in the code

| Concern | Library | Where |
|---|---|---|
| Command line | [Cobra](https://github.com/spf13/cobra): one binary with the `serve`, `migrate`, `seed` and `openapi` commands | `cmd/` |
| Routing | [Gin](https://github.com/gin-gonic/gin) ([ADR 0005](../../decisions/0005-gin-http-framework.md)) | `internal/handlers/` |
| OpenAPI | [Huma v2](https://huma.rocks), through its Gin adapter `humagin`. Routes are declared with typed inputs and outputs, and the description is generated from them ([ADR 0019](../../decisions/0019-openapi-generated-with-huma.md)) | `internal/handlers/` |
| Database access | [GORM](https://gorm.io), with its PostgreSQL driver | `internal/models/`, `internal/repositories/`, `internal/database/` |
| Migrations | [Goose](https://github.com/pressly/goose): SQL files with an up and a down part, run by the `migrate` command. GORM's `AutoMigrate` is never used | `migrations/` |
| Configuration | Environment variables, and a `.env` file in development, read once at startup | `config/` |
| Passwords | Argon2id (`golang.org/x/crypto/argon2`) | `internal/auth/` |
| Service tokens | AES-256-GCM (standard library) | `internal/auth/` |
| Passkeys | `go-webauthn/webauthn` | `internal/auth/` |
| OAuth 2.0 | `golang.org/x/oauth2`, for Google sign-in and for connecting services | `internal/oauth/` |
| Scheduling | `time.Ticker` and goroutines. No external scheduler | `internal/scheduler/` |
| Mail | `net/smtp`, with the templates in English and French | `internal/mail/` |
| Tests | Go `testing`, `httptest`, `humatest` for the routes | Next to the code |

## The `server/` folder

```text
server/
├── main.go                         Entry point: calls cmd.Execute()
├── cmd/                            Cobra commands: how the server is started and maintained
│   ├── root.go                     Root command. Loads the configuration in PersistentPreRunE
│   ├── serve.go                    `serve`: syncs the catalogue, starts the HTTP server, the scheduler and the run workers
│   ├── migrate.go                  `migrate up | down | status`: runs the Goose migrations
│   ├── seed.go                     `seed`: adds the built-in templates, and a first admin in development
│   └── openapi.go                  `openapi`: prints the OpenAPI description, for the generated clients
├── config/
│   └── config.go                   Reads and checks the environment variables
├── internal/
│   ├── handlers/                   HTTP layer: one file per route group
│   │   ├── router.go               Creates the Gin engine and the Huma API (humagin), registers every group
│   │   ├── middleware/
│   │   │   ├── request_id.go       Gives each request an id, used in the logs
│   │   │   ├── recover.go          Turns a panic into a 500
│   │   │   ├── logger.go           Logs method, route, status and duration. Never a body or a header
│   │   │   ├── session.go          Finds the user from the cookie or the bearer token
│   │   │   ├── admin.go            Lets only admins through
│   │   │   └── errors.go           Turns an error kind into a status code and a problem body
│   │   ├── account.go              Registration, confirmation, password reset, language, deletion (UC-A1, A2, A6, A7, A12)
│   │   ├── sessions.go             Sign-in and sign-out (UC-A3, A5)
│   │   ├── google.go               Google sign-in and linking (UC-A4, A9)
│   │   ├── passkeys.go             Passkeys (UC-A10, A11)
│   │   ├── catalog.go              The catalogue and /about.json (UC-S1)
│   │   ├── connections.go          Connecting, disconnecting, reconnecting services (UC-S2 to S4)
│   │   ├── workflows.go            Workflows, export and import (UC-W1 to W7, T3, T4)
│   │   ├── templates.go            Templates (UC-T1, T2, T5)
│   │   ├── runs.go                 Run history, one run, live progress as Server-Sent Events (UC-W8, W9)
│   │   ├── notices.go              Failures and warnings (UC-W10)
│   │   ├── admin.go                The admin area (UC-M1 to M5)
│   │   ├── hooks.go                POST /hooks/{service}: webhooks and push notifications (UC-X1)
│   │   └── health.go               GET /health (UC-X5)
│   ├── usecases/                   Business logic, with no HTTP: one file per area
│   │   ├── account.go              Registration, confirmation, language
│   │   ├── signin.go               The three ways to sign in, sessions, lockout
│   │   ├── passkeys.go
│   │   ├── password_reset.go
│   │   ├── account_deletion.go     UC-A12, across every area
│   │   ├── connections.go          Connecting services, token refresh, revocation (UC-S2 to S4, X3, X4)
│   │   ├── workflows.go            Saving, status, enabling, deleting
│   │   ├── workflow_check.go       The checks of UC-W3: missing fields, errors, status
│   │   ├── templates.go
│   │   ├── runs.go                 Reading run records
│   │   ├── notices.go
│   │   ├── admin.go                Disabling, banning, account emails, audit entries
│   │   ├── health.go
│   │   ├── validate.go             Input rules: username, email, password
│   │   └── errors.go               The error kinds: NotFound, Invalid, Conflict… (3.2)
│   ├── engine/                     Running workflows (UC-X2): queue, 20 workers, steps, progress hub
│   ├── triggers/                   Detecting Actions (UC-X1): webhook dispatch, polling, clock, duplicates
│   ├── scheduler/                  Jobs on a timer: polling ticks, token refresh, watch renewal, cleanup (3.5)
│   ├── graph/                      The workflow document: nodes, connections, parsing, structure rules. Pure
│   ├── catalog/                    The service contract, the registry, the sync of the SERVICES table
│   ├── services/                   One package per external service (3.4)
│   │   ├── github/
│   │   ├── gmail/
│   │   ├── gcalendar/
│   │   ├── discord/
│   │   ├── spotify/
│   │   ├── timeblock/              The clock trigger. No external service
│   │   └── google/                 What Gmail and Google Calendar share: OAuth scopes, push handling
│   ├── repositories/               Queries, with GORM: one file per table group
│   │   ├── users.go                USERS, GOOGLE_IDENTITIES, SIGN_IN_LOCKS
│   │   ├── sessions.go             SESSIONS, ACCOUNT_TOKENS
│   │   ├── passkeys.go             PASSKEYS, PASSKEY_CHALLENGES
│   │   ├── services.go             SERVICES
│   │   ├── subscriptions.go        SUBSCRIPTIONS
│   │   ├── workflows.go            WORKFLOWS
│   │   ├── triggers.go             TRIGGER_STATES, PROCESSED_EVENTS
│   │   ├── templates.go            TEMPLATES
│   │   ├── runs.go                 RUNS, RUN_STEPS
│   │   ├── notices.go              NOTICES
│   │   ├── audit.go                AUDIT_ENTRIES, AUDIT_ENTRY_RUNS
│   │   └── tx.go                   Transactions carried in the context
│   ├── models/                     GORM models: one struct per table of the MLD
│   │   ├── user.go
│   │   ├── session.go
│   │   ├── workflow.go
│   │   └── …                       18 tables in all
│   ├── database/
│   │   └── db.go                   Opens the GORM connection to PostgreSQL
│   ├── auth/                       Argon2id, token hashes, AES-256-GCM, WebAuthn settings
│   ├── oauth/                      The OAuth 2.0 code flow: Google sign-in and service connections
│   ├── mail/                       SMTP, and the email templates in both languages
│   ├── logger/                     Structured logs, with secrets removed
│   └── fuzz/                       Sends malformed requests to every route (existing)
├── migrations/                     Goose SQL files, named by `goose create`
│   ├── 20261207120000_create_users_table.sql
│   ├── 20261207120100_create_sessions_table.sql
│   └── …
├── Dockerfile
├── .golangci.yml                   Linter settings, including the import rules (3.2)
├── .env.example                    Every variable, with safe example values
├── go.mod
└── go.sum
```

## Configuration

`config/config.go` reads every setting from the environment once, at startup, and stops the server with a clear message when one is missing or wrong. In development, a `.env` file fills the environment; `.env.example` lists every variable with a safe value. The full list is in [3.8](configuration-and-deployment.md#environment-variables).

| Variable | Use |
|---|---|
| `AREA_ENCRYPTION_KEY` | The AES-256-GCM key for service tokens: 32 random bytes in base64. Never logged, never stored in the database |
| `AREA_PUBLIC_URL` | The web client's base address, used in email links |
| `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` | The PostgreSQL connection |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, `SMTP_PASSWORD`, `SMTP_FROM` | The mail server. In development, Mailpit receives every email, with its interface at `http://localhost:8025` |
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | Google sign-in. Each service's OAuth application adds its own pair, when the service is written |

These are the variables of the repository's `.env.example`. Empty values fall back to the development defaults in `docker-compose.yml`.

## The commands

```mermaid
flowchart TD
    BIN(("server")) --> ROOT["root: load and check the configuration"]
    ROOT --> SERVE["serve"]
    ROOT --> MIGRATE["migrate up | down | status"]
    ROOT --> SEED["seed"]
    ROOT --> OPENAPI["openapi"]
    SERVE --> S1["Sync the catalogue<br/>with the SERVICES table"]
    S1 --> S2["Start the run workers<br/>and the scheduler"]
    S2 --> S3["Listen on :8080<br/>until SIGTERM"]
    MIGRATE --> M1["Apply or roll back<br/>the Goose migrations"]
    SEED --> D1["Add the built-in templates<br/>(and a first admin in development)"]
    OPENAPI --> O1["Print the OpenAPI description,<br/>with no database"]
```

In Docker Compose, a one-shot `migrate` service runs `migrate up`, and `server` runs `serve` once it has succeeded ([3.8](configuration-and-deployment.md#boot-sequence)). CI runs `openapi` to regenerate the clients and compares them with the committed ones ([ADR 0012](../../decisions/0012-generated-api-clients.md)).

## Where new code goes

```mermaid
flowchart TD
    START(("New code")) --> Q1{"Does it talk to an<br/>external service's API?"}
    Q1 -- Yes --> SVC["internal/services/&lt;service&gt;/"]
    Q1 -- No --> Q2{"Is it a route,<br/>or reads a request?"}
    Q2 -- Yes --> HND["internal/handlers/&lt;group&gt;.go"]
    Q2 -- No --> Q3{"Is it a business rule<br/>or the steps of a use case?"}
    Q3 -- Yes --> UC["internal/usecases/&lt;area&gt;.go"]
    Q3 -- No --> Q4{"Is it a query?"}
    Q4 -- Yes --> REP["internal/repositories/"]
    Q4 -- No --> Q5{"Is it a new table<br/>or column?"}
    Q5 -- Yes --> MIG["migrations/ (goose create)<br/>then internal/models/"]
    Q5 -- No --> Q6{"Does it run on a timer?"}
    Q6 -- Yes --> SCH["internal/scheduler/"]
    Q6 -- No --> OTHER["The support package it belongs to:<br/>auth, oauth, mail, logger, config"]
```

A new table always comes with a Goose migration first, then its model. The migration is the reference for the schema: the model only maps it.

## From the current folders

`server/` today holds empty folders from the former layout. They move as follows when the code is written:

| Current folder | Becomes |
|---|---|
| `cmd/server/` | `main.go` and `cmd/`, with Cobra |
| `internal/auth/` | Unchanged |
| `internal/store/` | `internal/repositories/`, `internal/models/` and `internal/database/` |
| `internal/hooks/` | `internal/triggers/`, and `internal/handlers/hooks.go` for the route |
| `internal/engine/` | Unchanged |
| `internal/services/` | Unchanged |
| `internal/health/` | `internal/handlers/health.go` and `internal/usecases/health.go` |
| `internal/fuzz/` | Unchanged |
| `migrations/` | Unchanged, with Goose |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-07 | First version: split by component, the folder tree, where new code goes. | Jean-Marc |
| 2026-12-07 | Folders follow the layers: `cmd/` with Cobra, `handlers/` with Gin and Huma, `usecases/`, `repositories/`, `models/` with GORM, `migrations/` with Goose. Stack table and commands added. | Jean-Marc |
| 2026-12-07 | Configuration variables added, from the former overview page. | Jean-Marc |
| 2026-12-08 | Migrations run as their own Compose service; links to 3.8. | Jean-Marc |
