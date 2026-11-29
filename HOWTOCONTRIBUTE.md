# How to contribute

> Draft, until the final review in the roadmap (D2).

## 1. Start the project

The app must be started with Docker Compose.

```bash
cp .env.example .env   # fill in the secrets
docker compose up --build
```

- Server: `http://localhost:8080`
- Web client: `http://localhost:5173`
- Secrets live in `.env`, never in git. `.env.example` lists every variable with an empty value.

## 2. Project layout

- `server/`: Go API, workflow engine, hooks
- `web/`: web client and workflow builder
- `mobile/`: Flutter client (Android and iOS, built from day 1)
- `docs/`: technical documents and decisions

## 3. Add a service

Each service is one module with its actions, reactions and auth type. The full guide, with a code example, is in [docs/services/README.md](docs/services/README.md).

1. Create `server/internal/services/<name>/`.
2. Define the service: name, logo, auth type (none or OAuth 2.0), actions and reactions.
3. Add the module to the service registry (one line in `server/internal/services/registry.go`).
4. Add its environment variables to `.env.example` with empty values and a comment.
5. Write tests for each action and reaction.
6. Check that the service appears on the service discovery endpoint, `GET /about.json`.
7. Write `docs/services/<name>.md`: what each action and reaction does, required scopes, how to get credentials.
8. Run the tests and the linter.

## 4. Change the API

- Update the OpenAPI description served by the server.
- A test fails if the code and the OpenAPI description disagree.

## 5. Tests and lint

- Tests: `go test ./...` in `server/`, `npm test` in `web/`, `flutter test` in `mobile/`. The rules are in [testing](docs/development/testing.md).
- Lint: `golangci-lint run` in `server/`, `npm run lint` in `web/`, `flutter analyze` in `mobile/`.
- CI runs both on every contribution, on GitHub Actions, including the iOS build. A failing check blocks the merge. A merge of a `release-x.x.x` branch into `main` creates a release named `x.x.x`.

## 6. Documentation

Write a document when needed: any decision, security claim or acceptance criterion that needs written proof. Put it in `docs/`.

## 7. Branches and pull requests

- Branch naming: `feature/<short-name>` for features, `fix/<short-name>` for fixes into `dev`, `docs/<short-name>` for documentation, and `release-x.x.x` for a release.
- One pull request per change. The title says what the change does.
- `main` and `dev` are protected. Nobody pushes to them directly, admins included.
- Every pull request into `dev` or `main` needs one approval. The author cannot approve it.
- `dev` never merges into `main`. Only a `release-x.x.x` branch, cut from `dev`, merges into `main`, and its merge creates the release `x.x.x`.
- A fix for `main` goes through `dev`, then into a new release.
- Force pushes and deletion of `main` or `dev` are not allowed.
- Required CI checks are added once the pipeline reports them (see [ADR 0007](docs/decisions/0007-github-actions-ci.md)).

## 8. Before you open a pull request

- [ ] Tests pass
- [ ] Linter passes
- [ ] No secret in code or logs
- [ ] `.env.example` updated if you added a variable
- [ ] Docs updated (service, API, decisions)
