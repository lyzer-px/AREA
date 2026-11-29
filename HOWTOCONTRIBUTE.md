# How to contribute

> Draft. Items marked TBD are not decided yet.

## 1. Start the project

The app must be started with Docker Compose.

```bash
cp .env.example .env   # fill in the secrets
docker compose up --build
```

- Server: `http://localhost:TBD`
- Web client: `http://localhost:TBD`
- Secrets live in `.env`, never in git. `.env.example` lists every variable with an empty value.

## 2. Project layout

- `server/`: Go API, workflow engine, hooks
- `web/`: web client and workflow builder
- `mobile/`: Flutter client (Android first, iOS for the final product)
- `docs/`: technical documents and decisions

## 3. Add a service

Each service is one module with its actions, reactions and auth type.

1. Create `server/services/<name>/`.
2. Define the service: name, logo, auth type (none or OAuth 2.0), actions and reactions.
3. Add the module to the service registry (one line, file TBD).
4. Add its environment variables to `.env.example` with empty values and a comment.
5. Write tests for each action and reaction.
6. Check that the service appears on the service discovery endpoint (path TBD).
7. Write `docs/services/<name>.md`: what each action and reaction does, required scopes, how to get credentials.
8. Run the tests and the linter.

## 4. Change the API

- Update the OpenAPI description served by the server.
- A test fails if the code and the OpenAPI description disagree.

## 5. Tests and lint

- Tests: `TBD`
- Lint: `TBD`
- CI runs both on every contribution. A failing check blocks the merge.

## 6. Documentation

Write a document when needed: any decision, security claim or acceptance criterion that needs written proof. Put it in `docs/`.

## 7. Branches and pull requests

- Branch naming: TBD
- One pull request per Jira ticket. Put the ticket key (`AREA-n`) in the title.

## 8. Before you open a pull request

- [ ] Tests pass
- [ ] Linter passes
- [ ] No secret in code or logs
- [ ] `.env.example` updated if you added a variable
- [ ] Docs updated (service, API, decisions)
