# How to contribute

> Draft, until the final review in the roadmap (D2).

## 1. Start the project

The app must be started with Docker Compose.

```bash
cp .env.example .env   # fill in the secrets
docker compose up --build
```

- Server: `http://localhost:8080`
- Web client: `http://localhost:8081`
- Mailpit (caught emails): `http://localhost:8025`
- Secrets live in `.env`, never in git. `.env.example` lists every variable with an empty value.

### Google sign-in (optional)

Without it, the server starts and `GET /auth/google` answers 503 `google_unavailable`. To turn it on:

1. In the [Google Cloud console](https://console.cloud.google.com/apis/credentials), set up the OAuth consent screen (External, scopes `openid`, `email` and `profile`, your address as a test user).
2. Create an OAuth client ID of type **Web application**.
3. Add the authorized redirect URI `http://localhost:8080/auth/google/callback`: `AREA_SERVER_URL` followed by `/auth/google/callback`.
4. Put its client ID and secret in `.env` as `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET`, then restart the server.
5. Open `http://localhost:8080/auth/google`: after Google, you land signed in on `http://localhost:8081/`.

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

A change to the API goes through the layers from the top down. The example adds `GET /runs?unseen=true`, which lists the user's failed and stopped runs that were not yet seen. The layers are in [overview](docs/architecture/overview.md).

| Step | Where | What to write |
| --- | --- | --- |
| 1. Contract | `server/internal/api/openapi.yaml` | The path, the `unseen` query parameter, and the response schema. |
| 2. Interface | `docs/architecture/interfaces.md` | The route row, and the use case signature if it is new. |
| 3. Store | `server/internal/store/`, `server/migrations/` | A migration that adds `seen_at` to `executions`, and a query for unseen failed and stopped runs. |
| 4. Application | `server/internal/app/` | `Runs.Unseen`. It calls the store and nothing above it. |
| 5. HTTP | `server/internal/api/` | A Gin handler. It reads `unseen`, takes the user from the session, calls `Runs.Unseen`, and returns JSON. |
| 6. Clients | `web/src/api/`, `mobile/lib/api/` | Regenerate the clients from `openapi.yaml`, then call the new function from the screens. Never edit generated files ([ADR 0012](docs/decisions/0012-generated-api-clients.md)). |
| 7. Tests | Next to each file, `server/integration/`, `tests/functional/` | A table test for the use case, an `httptest` test for the handler, an integration row, and a Hurl file for the flow. |
| 8. Docs | `docs/architecture/flows.md`, `docs/decisions/` | Update the flow if the behaviour changes. Write an ADR if the choice is new. |

Rules that apply to every step:

- A handler never calls the store. The `depguard` rules fail the build when an import breaks the layers ([ADR 0007](docs/decisions/0007-github-actions-ci.md)).
- A test fails when `openapi.yaml` and the routes Gin registers disagree.
- CI regenerates the clients and fails when the committed code differs.
- Work on a `feature/<short-name>` branch, and open one pull request into `dev` (section 7).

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
