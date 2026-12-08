# Adding a service

This guide shows how to add a service to AREA. Each service is one module, in `server/internal/services/<name>/`. The contract it implements is in [3.4 Class model](../architecture/backend/class-model.md#catalogue-and-services).

A service has five parts: the module, its hook, the tests, the registry line, and its service page.

## Before you start

- Read the [service contract](../architecture/backend/class-model.md#catalogue-and-services) and [tokens during a run](../architecture/backend/runtime-flows.md#tokens-during-a-run).
- List the Actions (events the service can detect) and the REActions (tasks it can perform) you need.
- Check the auth method: none, or OAuth 2.0.
- Check whether the service sends webhooks. If not, the hook polls.

## 1. Write the module

Layout:

```text
server/internal/services/example/
├── service.go       ID, Auth, Actions, REActions, Run
├── client.go        calls to the service API
├── hook.go          event detection
└── service_test.go  tests
```

`service.go` for a service with one Action and one REAction:

```go
package example

import (
    "context"
    "errors"
    "fmt"
)

// Service is the adapter for the example service.
type Service struct{}

func (Service) ID() string { return "example" }

// AuthMethod values are defined in the domain, for example AuthOAuth2.
func (Service) Auth() AuthMethod { return AuthOAuth2 }

func (Service) Actions() []ActionSpec {
    return []ActionSpec{{
        Name:        "new_item",
        Description: "A new item is published",
        Publishes:   []string{"title", "url"}, // keys that later nodes can reference
    }}
}

func (Service) REActions() []REActionSpec {
    return []REActionSpec{{
        Name:        "post_message",
        Description: "Post a message in a channel",
        Publishes:   []string{"message_id"},
    }}
}

func (Service) Run(ctx context.Context, conn Connection, reaction string, in Values) (Values, error) {
    switch reaction {
    case "post_message":
        text, ok := in["text"].(string)
        if !ok {
            return nil, errors.New("post_message: text is missing")
        }
        id, err := postMessage(ctx, conn.Token, text) // defined in client.go
        if err != nil {
            return nil, fmt.Errorf("post_message: %w", err)
        }
        return Values{"message_id": id}, nil
    default:
        return nil, fmt.Errorf("unknown reaction %q", reaction)
    }
}
```

Points to know:

- `Fields` is left out of the example. It lists what the user configures in the editor.
- `Description` is one sentence. It appears in `GET /about.json`.
- `Publishes` is the contract. A workflow can reference `{{ trigger.title }}` only if the Action publishes `title`. A reference to any other key is rejected on save.
- `conn.Token` is decrypted for one call. Never log it, and never put it in an error message.
- The adapter never reads the database. The engine passes the `Connection`.

## 2. Write the hook

A hook calls `sink.Deliver` once for each new event. It never starts a run itself.

- **Webhook:** register the webhook in `Start`, and remove it in `Stop`.
- **Polling:** loop on a ticker until the context is done. Each new item becomes one `Event`.
- Give each `Event` a stable `ID`, taken from the service. The sink uses it to drop duplicates.

## 3. Add the environment variables

Add each variable to `.env.example` with an empty value and a comment. Never add a real value.

```text
# Example service: OAuth client ID, from the developer console
EXAMPLE_CLIENT_ID=
# Example service: OAuth client secret, from the developer console
EXAMPLE_CLIENT_SECRET=
```

## 4. Write the tests

- Test each Action and each REAction.
- Replace the real service with a fake HTTP server (`httptest`). Tests never call the real service.
- Test the failure paths: a missing input, and an error from the service.
- Test that the discovery endpoint lists the service with its Actions and REActions.

## 5. Register the module

Add one line to the service registry, so the server knows the module exists. The registry is `server/internal/services/registry.go`.

## 6. Write the service page

Create `docs/services/example.md` with these sections:

- **Actions:** what each one detects, and its published keys.
- **REActions:** what each one does, and its published keys.
- **Scopes:** the OAuth scopes requested, and why each is needed.
- **Credentials:** how to create the OAuth client in the service's developer console.

## Checklist

- [ ] The module is in `server/internal/services/<name>/`, and no engine code changed.
- [ ] The service is registered once.
- [ ] Every variable is in `.env.example`, with an empty value and a comment.
- [ ] Tests cover each Action and REAction, and the failure paths.
- [ ] The discovery endpoint lists the service.
- [ ] `docs/services/<name>.md` is written.
- [ ] The linter and the tests pass.
- [ ] No token or secret appears in code, logs, or workflow JSON.

## Rules

- Clients never call a service API. They use the HTTP API only.
- Credentials are encrypted at rest, and never stored in the workflow JSON.
- Adding a service takes less than one hour, for a service with one Action and one REAction. No sixth service is committed.
