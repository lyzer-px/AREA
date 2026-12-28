# 3.8 Configuration and deployment

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-08 |
| **Owner** | Jean-Marc |
| **Chapter** | [3. Backend](README.md) |

## Purpose

How the server gets its settings, how it is packaged, how it starts, and how it reaches production. It follows the repository as it is today (`docker-compose.yml`, `.env.example`, `.github/workflows/release.yml`) and marks what is still to be built.

| Requirement | Where it is met |
|---|---|
| The whole stack starts with Docker Compose, with migrations applied reproducibly ([D6](../../requirements/constraints.md#d6), [O1](../../requirements/constraints.md#o1)) | [The stack](#the-stack), [Boot sequence](#boot-sequence) |
| A fresh clone runs from `.env.example` ([X7](../../requirements/constraints.md#x7)) | [Environment variables](#environment-variables) |
| Secrets come from the environment, never from files in the repository or the image, never in logs ([X8](../../requirements/constraints.md#x8)) | [Environment variables](#environment-variables), [Logs](#logs) |
| Production runs the published images, reports its version, and rolls back by itself ([X1](../../requirements/constraints.md#x1) to [X4](../../requirements/constraints.md#x4), [P2](../../requirements/constraints.md#p2)) | [Production](#production) |

## Environments

| | Development | CI (`functional_job`) | Production |
|---|---|---|---|
| Where | A developer's machine | GitHub Actions | One Azure for Students VM ([P4](../../requirements/constraints.md#p4) to [P7](../../requirements/constraints.md#p7)) |
| Images | Built from the sources: `docker compose up --build` | Built from the sources | Pulled from GHCR, tagged with the release ([P2](../../requirements/constraints.md#p2)) |
| Settings | `.env`, copied from `.env.example`; empty values take the Compose defaults | The Compose defaults | `.env` on the VM, readable by its owner only |
| Email | Mailpit catches every email, UI at `http://localhost:8025` | Mailpit | A real SMTP server |
| HTTPS | No: `http://localhost` | No | Yes, at the reverse proxy |
| Webhooks | Not reachable from the services: polling is the fallback ([SV3](../../requirements/constraints.md#sv3)) | Not reachable | Reachable |

## The stack

The services of `docker-compose.yml`, and the one this page adds (`migrate`):

```mermaid
flowchart LR
    subgraph Host["Host: a developer's machine or the VM"]
        subgraph Compose["Docker Compose project 'area'"]
            WEB["web<br/>Next.js, :8081"]
            MIG["migrate<br/>server image, runs once"]
            SRV["server<br/>Go, :8080"]
            DB[("db<br/>postgres:19-alpine<br/>volume db-data")]
            MP["mailpit<br/>dev only, :8025"]
        end
    end
    BROWSER["Browser"] -- ":8081" --> WEB
    BROWSER -- ":8080<br/>(AREA_SERVER_URL)" --> SRV
    APP["Mobile app"] -- ":8080" --> SRV
    MIG -- "migrate up" --> DB
    SRV --> DB
    SRV -- "SMTP :1025" --> MP
    SRV -- "HTTPS" --> EXT["External services, Google"]
```

| Service | Image | Ports | Starts after |
|---|---|---|---|
| `db` | `postgres:19-alpine`, data in the `db-data` volume | `127.0.0.1:5433`, for the integration tests only | |
| `mailpit` | `axllent/mailpit` | `8025` (UI), `127.0.0.1:1025` (SMTP) | |
| `migrate` | The server image, command `migrate up` | None | `db` healthy |
| `server` | The server image, command `serve` | `8080` | `migrate` completed successfully |
| `web` | The web image, with `AREA_SERVER_URL`: the pages call the API from the browser and the Next.js server never does ([ADR 0020](../../decisions/0020-browser-calls-the-api.md)) | `8081` | `server` |

**Proposed change to `docker-compose.yml`**: migrations become their own one-shot service, rather than a step inside `serve`. The server never starts on a schema that failed to migrate, and the deployment can run the migration as a separate, visible step ([release question](../../planning/questions/release-rollback.md)):

```yaml
  migrate:
    build: ./server
    command: ["migrate", "up"]
    env_file: .env
    environment:
      DATABASE_URL: postgres://${POSTGRES_USER:-area}:${POSTGRES_PASSWORD:-area}@db:5432/${POSTGRES_DB:-area}?sslmode=disable
    depends_on:
      db:
        condition: service_healthy
    restart: "no"

  server:
    # as today, plus:
    command: ["serve"]
    depends_on:
      migrate:
        condition: service_completed_successfully
```

## Environment variables

`config/config.go` reads them once, at startup, checks them all, and stops with **every** problem listed before anything else starts. Nothing reads `os.Getenv` anywhere else: the rest of the code receives a `config.Config`.

| Variable | Required | Default (Compose) | Secret | Use |
|---|---|---|---|---|
| `DATABASE_URL` | Yes | Built by Compose from the three `POSTGRES_*` | Yes, holds the password | The PostgreSQL connection. The server reads only this one |
| `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` | | `area`, `area`, `area` | The password | Read by the `db` image to create the database, and by Compose to build `DATABASE_URL` |
| `AREA_ENCRYPTION_KEY` | Yes | None | Yes | 32 random bytes in base64 (`openssl rand -base64 32`). The keys for service tokens, the OAuth cookie and the webhook secrets are derived from it ([3.7](security.md#keys)). Changing it makes every stored token unreadable |
| `AREA_PUBLIC_URL` | Yes | `http://localhost:8081` | | The web client's address: email links, redirects after OAuth, the CORS origin and the `Origin` check ([3.6](http-api.md#authentication)) |
| `AREA_SERVER_URL` | Yes | `http://localhost:8080` | | **New.** The server's public address: the OAuth callback URLs, the webhook URL registered at the services (`AREA_SERVER_URL/hooks/github`), and the address the web client's pages call. Read by `server` and `web` |
| `SMTP_HOST`, `SMTP_PORT` | Yes | `mailpit`, `1025` | | The mail server. The server sends with STARTTLS when the mail server offers it, so use port 587, not 465 |
| `DOCKER_SMTP_HOST`, `DOCKER_SMTP_PORT` | | Empty: Mailpit | | Read by Compose only: the mail server the containers use instead of Mailpit, to receive real emails, such as `smtp.gmail.com`, `587`. Set `SMTP_USERNAME`, `SMTP_PASSWORD` and `SMTP_FROM` for it too |
| `SMTP_USERNAME`, `SMTP_PASSWORD` | Production | Empty | The password | SMTP authentication. Empty for Mailpit |
| `SMTP_FROM` | Yes | `AREA <no-reply@area.local>` | | Sender of the account emails |
| `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` | For Google sign-in | None | The secret | Google sign-in. When empty, the server starts and `/auth/google` answers 503: local sign-in still works ([SV2](../../requirements/constraints.md#sv2)) |
| `DISCORD_CLIENT_ID`, `DISCORD_CLIENT_SECRET` | For Discord | None | The secret | The Discord OAuth client ([discord.md](../../services/discord.md#credentials)). Both empty: the server starts and the catalogue shows Discord disabled. Only one set: the server does not start |
| `LOG_LEVEL` | | `info` | | **New.** `debug`, `info`, `warn` or `error` |
| `<SERVICE>_CLIENT_ID`, `<SERVICE>_CLIENT_SECRET`, and the service's own keys | For that service | None | The secrets | **Added with each service**: for example `GITHUB_CLIENT_ID`, `SPOTIFY_CLIENT_ID`. Webhook secrets are not variables: they are derived from `AREA_ENCRYPTION_KEY` ([3.7](security.md#keys)). A service whose variables are empty is not registered, and `/about.json` leaves it out |

Each new variable goes into `.env.example` in the same pull request, with a comment and a safe value ([X7](../../requirements/constraints.md#x7)).

Values that are **not** variables, because changing them would break a rule of a use case: the 20 run workers ([UC-X2](../use-cases/uc-x2-run-workflow.md#concurrent-runs)), the 7-day sessions ([ADR 0018](../../decisions/0018-sessions-last-seven-days.md)), the lockout limits ([UC-A3](../use-cases/uc-a3-sign-in-local.md#lockout-rules)). They are constants in the code. The port is always 8080 inside the container; Compose maps it.

How the configuration is loaded and checked:

```go
// config/config.go
type Config struct {
    DatabaseURL   string
    EncryptionKey []byte // 32 bytes
    PublicURL     *url.URL
    ServerURL     *url.URL
    SMTP          SMTP
    Google        OAuthClient // empty: Google sign-in is off
    LogLevel      slog.Level
}

// Load reads the environment and returns every problem at once.
func Load() (Config, error) {
    var c Config
    var errs []error
    c.DatabaseURL = required("DATABASE_URL", &errs)
    if key, err := base64.StdEncoding.DecodeString(required("AREA_ENCRYPTION_KEY", &errs)); err != nil || len(key) != 32 {
        errs = append(errs, errors.New("AREA_ENCRYPTION_KEY: must be 32 bytes in base64 (openssl rand -base64 32)"))
    } else {
        c.EncryptionKey = key
    }
    c.PublicURL = parseURL("AREA_PUBLIC_URL", &errs)
    c.ServerURL = parseURL("AREA_SERVER_URL", &errs)
    // … SMTP, Google, LOG_LEVEL
    return c, errors.Join(errs...) // the message names variables, never their values
}
```

## The server image

`server/Dockerfile` does not exist yet. The release workflow and CI's image build need it. Proposed, from the [Go spike](../../selection/studies/back-end/go/README.md):

```dockerfile
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
ARG TARGETOS TARGETARCH VERSION=dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w -X area/server/cmd.version=$VERSION" -o /area .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /area /area
EXPOSE 8080
ENV GIN_MODE=release
ENTRYPOINT ["/area"]
CMD ["serve"]
```

| Choice | Why |
|---|---|
| Distroless `static`, not `scratch` as in the spike | The server calls services over HTTPS, so it needs CA certificates; the poll times have time zones ([ADR 0017](../../decisions/0017-polling-triggers-with-poll-times.md)), so it needs the time zone database. Distroless has both, and still no shell |
| `nonroot` | The process does not run as root |
| One binary, every command | `migrate`, `serve`, `seed` and `openapi` are the same image with another command ([3.1](project-structure.md#the-commands)) |
| Migrations embedded | The Goose SQL files are compiled in with `embed`, so the image needs nothing from the repository |
| `VERSION` build argument | Set by the release workflow to `x.x.x`; reported by `/health` and the first log line ([X3](../../requirements/constraints.md#x3)) |

The release workflow already builds and pushes `ghcr.io/<owner>/area-server:x.x.x` from this file; it needs `--build-arg VERSION=x.x.x` added.

## Boot sequence

What happens between `docker compose up` and the first request served:

```mermaid
sequenceDiagram
    autonumber
    participant DC as Docker Compose
    participant DB as db
    participant M as migrate
    participant S as server (serve)

    DC->>DB: start
    loop every 5 s, up to 10 times
        DC->>DB: pg_isready
    end
    DC->>M: start, once db is healthy
    M->>M: config.Load, fails on any bad variable
    M->>DB: goose up: apply the pending migrations, each in a transaction
    M-->>DC: exit 0, or exit 1 and the server never starts
    DC->>S: start, once migrate exited 0
    S->>S: config.Load, log "starting", version
    S->>DB: connect, retry for 30 s
    S->>DB: schema version = the latest embedded migration?
    alt older or newer
        S-->>DC: exit 1, "run migrate up" or "the database is ahead of this image"
    else equal
        S->>S: build the registry: each service with its variables set
        S->>DB: Registry.SyncStates: add a SERVICES row for each new service
        S->>DB: mark the runs still running as failed (3.5)
        S->>S: start the 20 engine workers, then the scheduler
        S->>S: listen on :8080
        S-->>DC: running, /health answers
    end
```

- **Failing fast**: a bad variable, a database that never answers, or a schema at the wrong version stops the server with exit code 1 and one clear log line. `restart: unless-stopped` then tries again, which covers a database that was slow to start.
- **"The database is ahead of this image"** is the case of a rollback after a migration. With [expand-and-contract](#rollback-and-migrations), the previous image accepts a newer schema made only of additions: the check then accepts any version up to the latest one this image's release declared compatible. To be settled with the rollback decision.
- **The workers start before the HTTP server**, so an event received by the first webhook can be queued at once.
- Stopping is in [3.5](runtime-flows.md#stopping-the-server).

## Production

The decided target: one small Linux VM on Azure for Students, running the same Compose stack, with the images pulled from GHCR ([constraints, 9b](../../requirements/constraints.md#p1)). The decision is still to be recorded in an ADR.

```mermaid
flowchart LR
    U["Browsers, mobile app"] -- "HTTPS 443" --> PX
    GH["GitHub, Google push"] -- "HTTPS 443<br/>/hooks/…" --> PX
    subgraph VM["Azure VM (Docker, firewall: 22, 80, 443)"]
        PX["Reverse proxy<br/>HTTPS certificates"]
        PX -- "app.DOMAIN" --> WEB["web :8081"]
        PX -- "api.DOMAIN" --> SRV["server :8080"]
        SRV --> DB[("db<br/>volume db-data")]
        MIG["migrate"] --> DB
        BK["Backups<br/>pg_dump before each deploy"] --> DB
        DK["Docker engine<br/>runs every container"]
    end
    REG["GHCR<br/>area-server:x.x.x<br/>area-web:x.x.x"] -. "docker compose pull" .-> DK
    SRV --> SMTP["SMTP provider"]
    SRV --> EXT["External services"]
```

- **Two subdomains of one domain** (`app.` and `api.`): the session cookie works between them with `SameSite=Lax` ([3.6](http-api.md#open-points), point 3). `AREA_PUBLIC_URL` is `https://app.DOMAIN`, `AREA_SERVER_URL` is `https://api.DOMAIN`.
- **The reverse proxy** ends HTTPS and gets the certificates by itself ([P7](../../requirements/constraints.md#p7)). Caddy is proposed: automatic certificates, a configuration of a few lines. Only the proxy publishes ports; `server` and `web` are reached through the Compose network, and `db` publishes nothing.
- **A Compose override**, `compose.prod.yaml`, replaces `build:` with `image: ghcr.io/<owner>/area-server:${AREA_VERSION}`, removes Mailpit and the published ports, and adds the proxy. The same base file is used everywhere, so development stays close to production.
- **`client.host`** in `/about.json` comes from `X-Forwarded-For`, trusted only from the proxy ([3.6](http-api.md#aboutjson)).

### Deploying a release

Releases are built by `release.yml` on the merge of `release-x.x.x` into `main` ([CI](../../development/ci.md#releases)). Deploying them is the part still to build ([SYS-RELEASE](../../requirements/features.md#sys-release), roadmap [B14](../../planning/roadmap.md#task-b14)). Proposed, as one script on the VM, `deploy.sh x.x.x`, which a deploy job calls over SSH once the release exists ([P6](../../requirements/constraints.md#p6)), and which a person can run by hand to redeploy any release:

```mermaid
flowchart TD
    IN(("deploy.sh 1.3.0")) --> PREV["Remember the running version: 1.2.0"]
    PREV --> PULL["AREA_VERSION=1.3.0<br/>docker compose pull"]
    PULL --> BK["pg_dump to backups/<br/>before-1.3.0.sql.gz"]
    BK --> MIG["docker compose run --rm migrate"]
    MIG --> MOK{"Exit 0?"}
    MOK -- No --> RB
    MOK -- Yes --> UP["docker compose up -d"]
    UP --> HC{"GET /health is up<br/>within 60 s?"}
    HC -- Yes --> OK(("Deployed 1.3.0"))
    HC -- No --> RB["AREA_VERSION=1.2.0<br/>docker compose up -d"]
    RB --> HC2{"GET /health is up?"}
    HC2 -- Yes --> RBOK(("Rolled back to 1.2.0.<br/>The deploy job fails, visible on GitHub"))
    HC2 -- No --> RST["Restore before-1.3.0.sql.gz,<br/>then start 1.2.0"]
    RST --> RBOK
```

- **The check** is `/health` answering `up` or `degraded` with the expected `version` ([3.6](http-api.md#health)). A database that is down is `down`, so the check fails.
- **The backup is the last resort**: restoring it loses what was written since. With expand-and-contract migrations, rolling back the image is enough, and the backup is not needed.
- **One command** redeploys any earlier release: `deploy.sh 1.1.0` ([X4](../../requirements/constraints.md#x4)).

### Rollback and migrations

The open question of the [release brief](../../planning/questions/release-rollback.md) decides how this works. Its recommendation, which this page follows:

- **Expand-and-contract**: a release only adds to the schema (a table, a nullable column, an index). Removing or renaming happens in a later release, once no image reads the old shape. The previous image then works on the new schema, and a rollback is only an image change.
- **A backup before each deployment**, as a safety net.

The brief names golang-migrate, from the [persistence study](../../selection/studies/persistence/README.md); this chapter uses Goose ([tech stack](README.md#tech-stack)). Both apply plain SQL files in order, so the rule does not change. The brief needs updating when the tool is decided.

## Logs

- **Format**: JSON lines on standard output, with `log/slog`. Docker keeps them: `docker compose logs server`. Each line has `time`, `level`, `msg`, and where relevant `request_id`, `user_id`, `workflow_id`, `run_id`, `job`.
- **Never logged**: request and response bodies, headers, tokens, passwords, `DATABASE_URL`, the encryption key ([X8](../../requirements/constraints.md#x8)). `logger/` removes any attribute whose name holds `token`, `password`, `secret` or `key`, as a second line of defence. The details are in [3.7](security.md#secrets-and-logs).
- **The first line** of `serve` gives the version and which services are registered, never a variable's value.
- **Rotation**: Docker's `json-file` driver with `max-size: 10m` and `max-file: 5`, set in `compose.prod.yaml`, so the logs cannot fill the VM's disk ([P5](../../requirements/constraints.md#p5)).

## Open points

| # | Point | Proposal |
|---|---|---|
| 1 | `server/Dockerfile` is missing; the release workflow fails without it | The file above, with the `VERSION` build argument added to `release.yml` |
| 2 | Migrations inside `serve`, or as their own service | Their own one-shot `migrate` service, as above |
| 3 | Rollback after a migration ([release brief](../../planning/questions/release-rollback.md)) | Expand-and-contract, plus a backup. Decision and the schema-version check of the [boot sequence](#boot-sequence) to settle together |
| 4 | The deployment target is decided but has no ADR | An ADR for the Azure VM with Compose and GHCR. Another for the reverse proxy (Caddy proposed) |
| 5 | The deploy job and `deploy.sh` | Owned by roadmap task [B14](../../planning/roadmap.md#task-b14) |
| 6 | `AREA_SERVER_URL` and `LOG_LEVEL` are new | To add to `.env.example` and `docker-compose.yml` with the server code |
| 7 | [Health brief](../../planning/questions/health-reporting.md): providers are checked by a background job, and `/health` answers from the cached result | Followed in [3.6](http-api.md#health) |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-08 | First version: environments, the stack, environment variables, the server image, the boot sequence, production, deployment and rollback, logs. | Jean-Marc |
| 2026-12-08 | Keys derived from `AREA_ENCRYPTION_KEY`; links to 3.7. | Jean-Marc |
| 2026-12-10 | `DISCORD_CLIENT_ID` and `DISCORD_CLIENT_SECRET` (AREA-305). | Liam |
| 2026-12-10 | The `web` service is on, with `AREA_SERVER_URL` read at request time; `AREA_API_URL` is removed, since the browser calls the API ([ADR 0020](../../decisions/0020-browser-calls-the-api.md), AREA-311). | Liam |
| 2026-12-10 | `DOCKER_SMTP_HOST` and `DOCKER_SMTP_PORT`, to send real emails from the Docker stack. | Liam |
