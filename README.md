# AREA

[![CI](https://github.com/lyzer-px/AREA/actions/workflows/ci.yml/badge.svg)](https://github.com/lyzer-px/AREA/actions/workflows/ci.yml)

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
| Workflow | A trigger, a chain of reactions, and at most one condition with its `if` and `else` branches |

## Features

- Sign in with a username and password, with Google, or with a passkey.
- Subscribe to services. Access is delegated with OAuth 2.0, and credentials are stored encrypted.
- Build workflows in the web client with a visual editor.
- Run workflows automatically, including on a schedule with the Time block.
- Enable, disable, and monitor workflows from the mobile app.
- See an in-app warning when a run fails.

## Services

Planned services: Discord, Gmail, Google Calendar, GitHub, and Spotify.

## Architecture

```
 [Web client]        [Mobile client (Flutter)]
        \                  /
         [Server (Go)] ---- [PostgreSQL]
                |
   Discord, Gmail, Google Calendar, GitHub, Spotify
```

- **Server (Go):** API, workflow engine, and hooks that detect Actions. Serves the OpenAPI description.
- **PostgreSQL:** stores users, service subscriptions, and workflows. Each workflow is one JSON document.
- **Web client:** the only place where workflows are built.
- **Mobile client (Flutter):** lists, enables, disables, and monitors workflows. Android and iOS, both built from day 1.
- **Docker Compose:** starts the full stack.

## Getting started

### Prerequisites

- Docker
- Docker Compose

### Run the stack

```bash
git clone <repository-url>
cd area
cp .env.example .env    # fill in the values
docker compose up --build
```

| Component | Address |
|---|---|
| Web client | `http://localhost:5173` |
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

All variables are listed in `.env.example`, with empty values and a comment. Never commit `.env`.

## API

- The server serves an OpenAPI description of the HTTP API at `/openapi.yaml`.
- The service discovery endpoint at `/about.json` lists the available services, Actions, and REActions.

## Testing

- Tests: `go test ./...` in `server/`, `npm test` in `web/`, `flutter test` in `mobile/`, and the Hurl functional tests in `tests/functional/`.
- Lint: `golangci-lint run` in `server/`, `npm run lint` in `web/`, and `flutter analyze` in `mobile/`.

CI runs on GitHub Actions. It runs the linter, the tests, and the builds of the server, the web client, and the Android and iOS apps on every contribution. A merge of a `release-x.x.x` branch into `main` creates a release named `x.x.x`.

## Documentation

- [`HOWTOCONTRIBUTE.md`](HOWTOCONTRIBUTE.md): how to add services, Actions, REActions, and workflow nodes.
- [`docs/README.md`](docs/README.md): index of the technical documentation.
- [`docs/architecture/overview.md`](docs/architecture/overview.md): layers, components, and dependency rules.
- [`docs/decisions/`](docs/decisions/): architecture decision records.

## Contributing

See [`HOWTOCONTRIBUTE.md`](HOWTOCONTRIBUTE.md).

## Team

- Liam Lequet
- Jean-Marc Guigonon KOTTIN
- Lucas Boucher
- Edouard Silvestre

## License

This project is licensed under the MIT License. See [`LICENSE`](LICENSE).
