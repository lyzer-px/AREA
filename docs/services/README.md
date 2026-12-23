# Adding a service

This guide shows how to add a service to AREA. Each service is one package, in `server/internal/services/<id>/`, that implements `catalog.Service`. The contract is in [3.4 Catalogue and services](../architecture/backend/class-model.md#catalogue-and-services); how its Actions are detected and its REActions run is in [3.5 Runtime flows](../architecture/backend/runtime-flows.md).

A service has five parts: the package, its event detection, the tests, the registry line, and its service page.

## Before you start

- Read the [service contract](../architecture/backend/class-model.md#catalogue-and-services), [detecting an Action](../architecture/backend/runtime-flows.md#detecting-an-action) and [tokens during a run](../architecture/backend/runtime-flows.md#tokens-during-a-run).
- List the Actions (events the service can detect) and the REActions (tasks it can carry out), with the fields the user fills in and the keys each one publishes.
- Check the auth method: none (`OAuth()` returns `nil`, as `timeblock` does), or OAuth 2.0.
- Check how each Action is detected: `webhook` (the service calls AREA), `push` (Gmail and Calendar, through a watch), or `polling` (AREA asks). `clock` is only for the time block ([UC-X1](../architecture/use-cases/uc-x1-detect-action.md#how-each-service-is-watched)).

## 1. Write the package

Layout:

```text
server/internal/services/example/
├── service.go       ID, Name, Description, OAuth, Actions, Reactions, and each REAction's Run
├── client.go        calls to the service API
├── hook.go          event detection: WebhookSource or Poller. Not needed for a service with REActions only
└── service_test.go  tests
```

`service.go` for a service with one Action and one REAction:

```go
package example

import (
    "context"
    "fmt"

    "github.com/lyzer-px/AREA/server/internal/catalog"
)

// Service is the adapter for the example service.
type Service struct {
    clientID, clientSecret string // from EXAMPLE_CLIENT_ID and EXAMPLE_CLIENT_SECRET
    api                    *client // client.go
}

func (Service) ID() string          { return "example" } // fixed: workflows store it
func (Service) Name() string        { return "Example" }
func (Service) Description() string { return "Items and channels" }

// OAuth returns nil for a service with no account, such as timeblock.
func (s Service) OAuth() *catalog.OAuthSettings {
    return &catalog.OAuthSettings{
        ClientID:     s.clientID, // empty: the service shows disabled
        ClientSecret: s.clientSecret,
        AuthURL:      "https://example.com/oauth/authorize",
        TokenURL:     "https://example.com/oauth/token",
        Scopes:       []string{"items:read", "messages:write"},
        Account:      s.account, // who connected, and the credential to keep
        Revoke:       s.api.revoke,
    }
}

// account reads who connected. Credential is what Run later gets as token: here
// the access token; Discord keeps its webhook instead (discord.md).
func (s Service) account(ctx context.Context, tok catalog.TokenResponse) (catalog.Account, error) {
    me, err := s.api.me(ctx, tok.AccessToken)
    if err != nil {
        return catalog.Account{}, err
    }
    return catalog.Account{ID: me.ID, Name: me.Login, Credential: tok.AccessToken}, nil
}

func (Service) Actions() []catalog.ActionSpec {
    return []catalog.ActionSpec{{
        ID:          "new_item", // fixed: workflows store it
        Name:        "New item",
        Description: "A new item is published in a project",
        Detection:   catalog.Webhook,
        Fields:      []catalog.FieldSpec{{Name: "project", Type: catalog.String, Required: true}},
        Publishes: []catalog.KeySpec{
            {Key: "title", Type: catalog.String},
            {Key: "url", Type: catalog.String},
        },
    }}
}

func (s Service) Reactions() []catalog.ReactionSpec {
    return []catalog.ReactionSpec{{
        ID:          "post_message",
        Name:        "Post a message",
        Description: "Posts a message in a channel",
        Fields: []catalog.FieldSpec{
            {Name: "channel", Type: catalog.String, Required: true},
            {Name: "text", Type: catalog.String, Required: true},
        },
        Publishes: []catalog.KeySpec{{Key: "message_id", Type: catalog.String}},
        Run:       s.postMessage,
    }}
}

// postMessage is a catalog.ReactionFunc. in holds the node's fields, with every
// {{ … }} already replaced; a required field is never missing here.
func (s Service) postMessage(ctx context.Context, token string, in catalog.Values) (catalog.Values, error) {
    channel, _ := in["channel"].(string)
    text, _ := in["text"].(string)
    id, err := s.api.postMessage(ctx, token, channel, text)
    if err != nil {
        return nil, fmt.Errorf("post_message: %w", err)
    }
    return catalog.Values{"message_id": id}, nil
}
```

Points to know:

- **IDs are fixed.** The service's `ID` and each Action's and REAction's `ID` are stored in workflows. Never rename one; add a new one instead.
- **`Fields` is what the user fills in** in the editor, and what the save checks ([UC-W3](../architecture/use-cases/uc-w3-save-workflow.md)): an empty required field makes the workflow a draft.
- **`Check` refuses what types cannot.** An Action can set `Check(fields)`, called on save once its fields are filled and typed, to refuse values such as a time zone that does not exist with a `*catalog.FieldError`. The time block sets it to its own `Parse`. A REAction has no `Check`: the service itself refuses its values when it runs.
- **`Publishes` is the contract.** A workflow can reference `{{ issue.title }}` only if the node `issue` publishes `title`; any other key is rejected on save. `Run` returns exactly the keys its `ReactionSpec` publishes.
- **`Description` is one sentence.** It appears in the catalogue and in `GET /about.json`.
- **`Run` gets everything it needs as arguments.** The engine resolves the fields, asks `Connections.Token` for the token (empty for a service with no account), and gives `Run` a context with a 30-second deadline. The package never reads the database.
- **`Wait` replaces `Run` for a REAction that only lets time pass**, such as the time block's `sleep`. It turns the fields into a duration, and the engine waits, with no deadline. Its `*catalog.FieldError` refuses the fields on save.
- **The token is a secret.** Never log it, and never put it, or a URL that carries it, in an error: the error is stored on the run's step and shown to the user. Go's `*url.Error` prints the whole URL: return its cause instead. A refusal by the service is a `*catalog.ServiceError`, a field the service refuses a `*catalog.FieldError`.
- **The base URL is a constant** of the package, passed to `New` so the tests can give an `httptest` server. Path values go through `url.PathEscape`, and the client refuses redirects (3.7 Outgoing requests).

## 2. Detect the Actions

The package turns what the service sends, or answers, into events (`engine.Event`). `triggers.Triggers` does the rest: it finds the workflows that watch the Action, drops the events already handled, and hands each new one to the engine ([from an event to a finished run](../architecture/backend/runtime-flows.md#from-an-event-to-a-finished-run)). A service never starts a run itself, and never runs a loop or a ticker.

Each `Event` carries the service, the Action, a **stable `ID` taken from the service** (such as GitHub's `X-GitHub-Delivery`), its time, and `Values`: exactly the keys the `ActionSpec` publishes. The ID is how a webhook delivered twice starts one run ([RG25](../architecture/data-model/business-rules.md#rg25)).

| Detection | Implement | What AREA calls |
|---|---|---|
| `webhook` | `catalog.WebhookSource` | `Register(token, fields)` when a workflow is enabled: register the hook at the service, pointing at `AREA_SERVER_URL/hooks/<id>`, and return its id. `Unregister(token, hookID)` when it is disabled, deleted or saved with another trigger; a failure is logged and ignored. `Parse(request)` for each delivery to `POST /hooks/<id>`: check the signature **first** (a wrong one is an error, and the route answers 401), then return the events |
| `push` | `catalog.WebhookSource` | The same `Parse`. The watch belongs to the subscription: it starts when the user connects the service and `Connections.RenewWatches` renews it, so `Register` has nothing to do. The notification only says that something changed: `Parse` calls the service's API to fetch what |
| `polling` | `catalog.Poller` | `Poll(token, fields, cursor)` at the workflow's [poll times](../architecture/use-cases/uc-x1-detect-action.md#poll-times): return the events after `cursor`, and the new cursor. With an empty cursor, return no event, only the current position: this is how a trigger starts from now |

## 3. Add the environment variables

A service with OAuth adds its client ID and secret to `.env.example`, with an empty value and a comment. Never add a real value.

```text
# Example service: OAuth client ID, from the developer console
EXAMPLE_CLIENT_ID=
# Example service: OAuth client secret, from the developer console
EXAMPLE_CLIENT_SECRET=
```

## 4. Write the tests

- Test each Action and each REAction, as table tests.
- Replace the real service with a fake HTTP server (`httptest`). Tests never call the real service.
- Test the failure paths: an error from the service, a delivery with a wrong signature, a poll with an empty cursor.
- Test that no error and no log line contains the token.
- Test that `GET /services/<id>` lists every Action and REAction, with its fields and published keys.

## 5. Register the service

Add one line to `newRegistry` in `server/cmd/serve.go`, passing the service its variables from `config.Config`. Nothing else lists the services: the catalogue, `GET /about.json`, the editor and the save checks read the registry, and `Registry.SyncStates` adds the service's row to `SERVICES` at the next start.

## 6. Write the service page

Create `docs/services/<id>.md` with these sections:

- **Actions:** what each one detects, how (webhook, push or polling), its fields and its published keys.
- **REActions:** what each one does, its fields and its published keys.
- **Scopes:** the OAuth scopes requested, and why each is needed, and the credential `Account` keeps.
- **Credentials:** how to create the OAuth client in the service's developer console.

## Checklist

- [ ] The package is in `server/internal/services/<id>/`, and no engine, trigger or catalogue code changed.
- [ ] The service is registered once, in `newRegistry` (`server/cmd/serve.go`).
- [ ] Every variable is in `.env.example`, with an empty value and a comment.
- [ ] Tests cover each Action and REAction, and the failure paths.
- [ ] `GET /services/<id>` and `GET /about.json` list the service.
- [ ] `docs/services/<id>.md` is written.
- [ ] The linter and the tests pass.
- [ ] No token or secret appears in code, logs, errors, or workflow JSON.

## Rules

- Clients never call a service API. They use the HTTP API only.
- Credentials are encrypted at rest, and never stored in the workflow JSON.
- Adding a service takes less than one hour, for a service with one Action and one REAction. No sixth service is committed.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-10 | Matches 3.4 and 3.5: the `catalog.Service` contract (`OAuth`, `Reactions`, each REAction's `Run`), `WebhookSource` and `Poller` instead of a hook with `Start` and `Stop`, the registry in `cmd/serve.go`. | Liam |
| 2026-12-10 | The sample shows `ClientID`, `ClientSecret` and `Account`; errors without the URL; the registry is `newRegistry` in `cmd/serve.go` (AREA-305). | Liam |
| 2026-12-10 | `ActionSpec.Check` refuses fields on save (AREA-307). | Liam |
| 2026-12-10 | Events are `engine.Event` (AREA-308). | Liam |
