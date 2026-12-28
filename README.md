# AREA

[![CI](https://github.com/lyzer-px/AREA/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/lyzer-px/AREA/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/lyzer-px/AREA?sort=semver)](https://github.com/lyzer-px/AREA/releases)

AREA is a web and mobile suite that connects online services. It is inspired by IFTTT and Zapier: an event in one service starts a task in another.

> Status: in development. Team project at Epitech.

## Overview

AREA runs **workflows**. A workflow starts with an **Action** and runs **REActions** in response.

Example: *When a new mail arrives in Gmail, send a message on Discord.*

| Term | Meaning |
|---|---|
| Service | An external platform, such as Gmail or GitHub |
| Action | An event that AREA detects in a service |
| REAction | A task that AREA performs in a service |
| AREA | One Action linked to one REAction |
| Workflow | A trigger, then reactions and conditions. It can split into parallel branches, and a condition can hold another in its `then` or `else` branch |
| Draft | A saved workflow that cannot run, because a required field is missing |
| Time block | A trigger that runs a workflow on a schedule, in minutes, hours, days, months, or years. Its Sleep block makes a branch wait, from one second to 7 days |

## Features

- Sign in with a username and password, with Google, or with a passkey.
- Subscribe to services. Access is delegated with OAuth 2.0, and credentials are stored encrypted.
- Build workflows in the web client with a visual editor.
- Run workflows automatically, including on a schedule with the Time block.
- Enable, disable, and monitor workflows from the mobile app.
- See an in-app warning when a run fails.

## Services

Planned services: Discord, Gmail, Google Calendar, GitHub, Spotify, Atlassian, and a Claude plugin. Each service is one module with its own Actions, REActions, and auth type. See the [services README](docs/services/README.md).

## How a workflow runs

- A hook detects an Action: a webhook or a push from the service, or polling at the poll times set on the trigger (every minute at most). The time block fires on its schedule.
- The hook hands the event to the engine. An event already handled for a workflow is dropped before a run starts.
- Before the run, the engine checks access to each service. If access was revoked, the run stops before any reaction, and the user is asked to reconnect.
- Reactions of a branch run in order; parallel branches run at the same time. A condition tests values with `all` or `any` of its tests, and sends the run down `then` or `else`.
- Each reaction call times out after 30 seconds, except a Sleep block, which waits as long as it is set to. A failed node stops its branch, the other branches go on to their end, and the run is marked failed; it shows a warning in the app, unless the node is set to continue on failure; the run then ends as partial. Failed runs are not retried.
- No client needs to be open. The app follows a run live, or shows its outcome at the next login.

| Rule | Detail |
|---|---|
| Structure | One trigger, first. A node may lead to several nodes, which run side by side. Conditions can nest, at any depth. Branches never merge, and nothing loops back. |
| Empty branch | Valid. That branch ends there. |
| Data | Use `{{ node.key }}` in text fields. The key must be declared by an earlier node on the same path. |
| Missing value | The default written after `??` is used; an optional field is left empty; a required field fails the node. |
| Concurrency | Each event starts its own run at once, even for the same workflow. At most 20 runs at the same time on the server; the others wait. A run whose branches all sleep does not count. |

The full rules are in the [use cases](docs/architecture/use-cases/README.md) and the [runtime flows](docs/architecture/backend/runtime-flows.md).

## Architecture

```
 [Web client]        [Mobile client (Flutter)]
        \                  /
         [Server (Go)] ---- [PostgreSQL]
                |
   Discord, Gmail, Google Calendar, GitHub, Spotify, Atlassian, Claude plugin
```

- **Server (Go):** API, workflow engine, and hooks that detect Actions. Serves the OpenAPI description.
- **PostgreSQL:** stores users, sessions, service subscriptions, workflows, and run history. Each workflow is one JSON document.
- **Web client:** the only place where workflows are built.
- **Mobile client (Flutter):** lists, enables, disables, and monitors workflows. Android and iOS, both built from day 1.
- **Docker Compose:** starts the full stack.
- **Authentication:** username and password, Google sign-in, or passkeys. Google sign-in links an existing account only when both sides proved they own the email ([ADR 0014](docs/decisions/0014-google-sign-in-merges-verified-emails.md)). Sessions are stored on the server, and only a hash of each token is kept.

The server is built in layers. Each layer uses only the layers below it, and CI enforces these rules. See the [backend chapter](docs/architecture/backend/README.md).

## Getting started

### Prerequisites

- Docker
- Docker Compose

### Run the stack

```bash
git clone https://github.com/lyzer-px/AREA.git
cd AREA
cp .env.example .env    # fill in the values
docker compose up --build
```

| Component | Address |
|---|---|
| Web client | `http://localhost:8081` |
| Mailpit | `http://localhost:8025` |
| Server API | `http://localhost:8080` |
| OpenAPI description | `http://localhost:8080/openapi.yaml` |

### Build the Android app

```bash
cd mobile
flutter build apk --release
```

The APK is written to `mobile/build/app/outputs/flutter-apk/app-release.apk`. The iOS build needs macOS and Xcode. CI builds it on a macOS runner.

## Release tags

A merge of a `release-x.x.x` branch into `main` creates a release named `x.x.x`. Each image of that release is tagged with the same version.

| Image | Tag | Example |
|---|---|---|
| Server | Version | `ghcr.io/lyzer-px/area-server:x.x.x` |
| Web client | Version | `ghcr.io/lyzer-px/area-web:x.x.x` |

The images are pushed to GitHub Container Registry, under `ghcr.io/lyzer-px/`.

## Configuration

All variables are listed in `.env.example`, with empty values and a comment. Never commit `.env`. The main ones:

| Variable | Purpose |
|---|---|
| `AREA_ENCRYPTION_KEY` | Encrypts the stored service credentials |
| `AREA_PUBLIC_URL` | Base URL used in email links |
| SMTP settings | Send the confirmation and reset emails. Mailpit catches them in development. |

## API

- The server serves an OpenAPI description of the HTTP API at `/openapi.yaml`.
- The service discovery endpoint at `/about.json` lists the available services, Actions, and REActions.
- Providers send webhooks to `POST /hooks/{service}`. The server checks the provider's signature first.

## Testing

- Unit tests: `go test ./...` in `server/`, `npm test` in `web/`, and `flutter test` in `mobile/`.
- Integration tests: in `server/integration/`, calling the HTTP routes against the Compose stack.
- Functional tests: Hurl files in `tests/functional/`.
- Lint: `golangci-lint run` in `server/`, `npm run lint` in `web/`, and `flutter analyze` in `mobile/`.

CI runs on GitHub Actions. It runs the linter, the tests, and the builds of the server, the web client, and the Android and iOS apps on every contribution. A merge of a `release-x.x.x` branch into `main` creates a release named `x.x.x`.

## Documentation

- [`HOWTOCONTRIBUTE.md`](HOWTOCONTRIBUTE.md): how to add services, Actions, REActions, and workflow nodes.
- [`docs/README.md`](docs/README.md): index of the technical documentation.
- [`docs/architecture/use-cases/`](docs/architecture/use-cases/README.md): what each actor can do, and the rules of each use case.
- [`docs/architecture/data-model/`](docs/architecture/data-model/README.md): the database tables and their rules.
- [`docs/architecture/backend/`](docs/architecture/backend/README.md): the server's structure, layers, classes, runtime flows, HTTP API and deployment.
- [`docs/services/README.md`](docs/services/README.md): how to add a service.
- [`docs/decisions/`](docs/decisions/): architecture decision records.

## Contributing

See [`HOWTOCONTRIBUTE.md`](HOWTOCONTRIBUTE.md). Every change reaches `dev` through a pull request, which needs one approval from someone other than its author. Only a `release-x.x.x` branch merges into `main`.

## Team

- Liam Lequet
- Jean-Marc Guigonon KOTTIN
- Lucas Boucher
- Edouard Silvestre

## License

This project is licensed under the MIT License. See [`LICENSE`](LICENSE).
