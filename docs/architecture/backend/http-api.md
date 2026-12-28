# 3.6 HTTP API

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-09 |
| **Owner** | Jean-Marc |
| **Chapter** | [3. Backend](README.md) |

## Purpose

The HTTP API is the only way into the server ([P1, P2](README.md#principles)): the web client, the mobile client, the external services and the health checks all use it. This page gives:

- the conventions every route follows;
- how a caller is authenticated;
- every route, by group, with the use case it carries out;
- the error format;
- how the OpenAPI description is produced, and what clients do with it;
- `/about.json` and `/health`;
- the steps to add an endpoint.

The OpenAPI description served by the server is the reference for the bodies ([ADR 0019](../../decisions/0019-openapi-generated-with-huma.md)). This page does not repeat them: the use cases show them as inputs and outputs.

## Conventions

| Topic | Rule |
|---|---|
| Style | REST: one URL per resource, HTTP methods for the operations, status codes for the outcome ([ADR 0015](../../decisions/0015-rest-api-with-openapi.md)) |
| Base URL | The server's root, port 8080. No `/api` or version prefix: there is one version of the API, and the clients are generated from it ([ADR 0012](../../decisions/0012-generated-api-clients.md)) |
| Bodies | JSON, UTF-8. At most 1 MiB, Huma's default; a larger body gets 413 ([UC-W3](../use-cases/uc-w3-save-workflow.md), 2b) |
| Names | `snake_case` fields, plural nouns for collections (`/workflows`), kebab-case for multi-word paths (`/password-reset`) |
| Ids | UUIDs, except services, Actions and REActions, which keep their fixed keys (`github`, `new_issue`) |
| Times | RFC 3339, in UTC: `2026-12-07T10:15:00Z` |
| Lists | A summary of each item; the full item comes from its own URL ([ADR 0015](../../decisions/0015-rest-api-with-openapi.md)). Long lists are paged: `?page=1`, 20 items a page, and the answer carries `next_page`, or `null` on the last one |
| State changes with rules | A sub-resource with `POST`, such as `POST /workflows/{id}/enable`, rather than `PATCH` on a field. Enabling is not "set `enabled` to true": it runs the checks of [RG21](../data-model/business-rules.md#rg21), and the route says so |
| Success statuses | `200` with a body, `201` for a creation (with `Location`), `202` when the work goes on after the answer, `204` with no body, `302` for the OAuth redirects |
| Errors | Problem details, [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457), with an AREA `code` ([Errors](#errors)) |

## Authentication

Each route declares who may call it. There are four kinds of caller:

| Kind | Proof | Routes |
|---|---|---|
| **Public** | None | Registration, sign-in, password reset, the Google callback, `/about.json`, `/health`, the OpenAPI description and `/docs` |
| **Signed in** | A session token, from a cookie or a bearer header | Everything about the user's own data |
| **Admin** | A session token, and `role = admin` ([X11](../../requirements/constraints.md#x11)) | `/admin/…` |
| **Service** | The service's signature on the request, no session | `POST /hooks/{service}` |

The two clients carry the session token differently ([ADR 0010](../../decisions/0010-server-side-sessions.md)):

| Client | Sends the token as | Gets it from the sign-in as |
|---|---|---|
| Web | Cookie `area_session`: `HttpOnly`, `Secure`, `SameSite=Lax`, `Path=/`, expires with the session | `Set-Cookie`. The body has the user but not the token |
| Mobile | `Authorization: Bearer <token>` | The body: `session.token` and `session.expires_at` ([UC-A4](../use-cases/uc-a4-sign-in-google.md#outputs)). The app keeps it in the platform's secure storage |

The client says which one it is with `"client": "web"` or `"mobile"` in the sign-in body; the web client is the default.

How the session middleware treats a request ([3.2](layers.md#how-a-request-crosses-the-server)):

```mermaid
flowchart TD
    IN(("Request")) --> OP{"The operation's<br/>Security?"}
    OP -- "none (public)" --> H(("Handler"))
    OP -- "hook signature" --> H
    OP -- "session or admin" --> TOK{"Authorization: Bearer?"}
    TOK -- Yes --> LOOK
    TOK -- No --> CK{"area_session cookie?"}
    CK -- No --> R401(("401"))
    CK -- Yes --> ORI{"Unsafe method<br/>(POST, PUT, PATCH, DELETE)?"}
    ORI -- No --> LOOK
    ORI -- Yes --> OK{"Origin is AREA_PUBLIC_URL?"}
    OK -- No --> R403(("403, cross-site request"))
    OK -- Yes --> LOOK["SignIn.Lookup(token):<br/>hash, find the session,<br/>not expired, account active"]
    LOOK -- "Not found" --> R401
    LOOK -- Found --> ADM{"Admin route?"}
    ADM -- No --> CTX["User in the context"] --> H
    ADM -- Yes --> ROLE{"role = admin?"}
    ROLE -- No --> R403B(("403"))
    ROLE -- Yes --> CTX
```

- **The `Origin` check** applies only to the cookie, the one a browser sends on its own: a page on another site cannot make the user's browser change their data. A bearer token is never sent by a browser on its own, so it needs no such check. The details are in [3.7](security.md#sessions-in-the-browser).
- **CORS** allows `AREA_PUBLIC_URL` only, with credentials. The mobile app is not a browser and is not concerned.
- **The route declares its security, not a list in the middleware.** Each Huma operation has a `Security` field; the middleware reads it. The same field puts the lock icons in `/docs`, so the description and the check cannot disagree:

```go
// handlers/router.go
config := huma.DefaultConfig("AREA", version)
config.CreateHooks = nil // no "$schema" field in responses (ADR 0019)
config.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
    "session": {Type: "apiKey", In: "cookie", Name: "area_session"},
    "bearer":  {Type: "http", Scheme: "bearer"},
}
api := humagin.New(engine, config)
api.UseMiddleware(middleware.Session(api, signIn, cfg.PublicURL)) // before any route is registered

// handlers/workflows.go: a signed-in route
huma.Register(api, huma.Operation{
    OperationID: "enable-workflow",
    Method:      http.MethodPost,
    Path:        "/workflows/{id}/enable",
    Security:    handlers.SignedIn, // {{"session": {}}, {"bearer": {}}}
    Errors:      []int{http.StatusNotFound, http.StatusUnprocessableEntity},
}, h.enable)
```

- **An admin route lists the role `admin`** in its security requirements: `handlers.AdminOnly` (defined as `middleware.AdminOnly`, in `middleware/admin.go`) is `{{"session": {"admin"}}, {"bearer": {"admin"}}}`. OpenAPI 3.1 allows role names there for schemes other than OAuth, so `/docs` shows the role, and the middleware reads the same field. The role is checked against the database at each request ([3.7](security.md#authorization)).

## Routes

Every route the server answers, by group. Each group is one file of `handlers/` ([3.1](project-structure.md#the-server-folder)). **Auth**: P public, S signed in, A admin, H hook signature. **Mobile**: whether the mobile client calls it; every route is used by the web client, except the hooks.

### Account

`handlers/account.go`, `handlers/sessions.go`.

| Method and path | Auth | Does | Success | Mobile | Use case |
|---|---|---|---|---|---|
| `POST /account` | P | Registers. Sends the confirmation email. The same answer when the email is taken ([RG2](../data-model/business-rules.md#rg2)) | 202 | Yes | [UC-A1](../use-cases/uc-a1-register.md) |
| `POST /account/confirm` | P | Confirms, with the token from the link | 204 | | [UC-A2](../use-cases/uc-a2-confirm-account.md) |
| `POST /account/confirm/resend` | P | Sends a new confirmation email. The same answer for any email | 202 | Yes | [UC-A2](../use-cases/uc-a2-confirm-account.md) |
| `GET /account` | S | The signed-in user: id, username, email, role, language, Google linked, has a password | 200 | Yes | |
| `PATCH /account` | S | Changes the language | 200 | Yes | [UC-A7](../use-cases/uc-a7-choose-language.md) |
| `DELETE /account` | S | Deletes the account, with the confirmation in the body | 204 | Yes | [UC-A12](../use-cases/uc-a12-delete-account.md) |
| `POST /password-reset` | P | Sends a reset link. The same answer for any email | 202 | Yes | [UC-A6](../use-cases/uc-a6-reset-password.md) |
| `POST /password-reset/confirm` | P | Sets the new password, with the token from the link. Ends every session ([RG11](../data-model/business-rules.md#rg11)) | 204 | | [UC-A6](../use-cases/uc-a6-reset-password.md) |
| `POST /sessions` | P | Signs in with a username and a password | 201 | Yes | [UC-A3](../use-cases/uc-a3-sign-in-local.md) |
| `DELETE /sessions/current` | S | Signs out: deletes this session | 204 | Yes | [UC-A5](../use-cases/uc-a5-sign-out.md) |

### Google and passkeys

`handlers/google.go`, `handlers/passkeys.go`.

| Method and path | Auth | Does | Success | Mobile | Use case |
|---|---|---|---|---|---|
| `GET /auth/google` | P | Starts Google sign-in. `?client=mobile` makes the callback return to the app ([below](#signing-in-with-google-on-mobile)) | 302 | Yes | [UC-A4](../use-cases/uc-a4-sign-in-google.md) |
| `GET /auth/google/callback` | P | Google's return: signs in, or links when the flow started from `/account/google/link` | 302 | Yes | [UC-A4](../use-cases/uc-a4-sign-in-google.md), [A9](../use-cases/uc-a9-link-google.md) |
| `POST /auth/google/exchange` | P | Mobile only: trades the one-time code of the callback for a session | 201 | Yes | [UC-A4](../use-cases/uc-a4-sign-in-google.md) |
| `GET /account/google/link` | S | Starts linking Google to the signed-in account | 302 | | [UC-A9](../use-cases/uc-a9-link-google.md) |
| `POST /auth/passkey/begin` | P | A sign-in challenge | 200 | | [UC-A11](../use-cases/uc-a11-sign-in-passkey.md) |
| `POST /auth/passkey/finish` | P | Checks the signed challenge, signs in | 201 | | [UC-A11](../use-cases/uc-a11-sign-in-passkey.md) |
| `GET /account/passkeys` | S | The user's passkeys: name, added, last used | 200 | | [UC-A10](../use-cases/uc-a10-add-passkey.md) |
| `POST /account/passkeys/begin` | S | A registration challenge | 200 | | [UC-A10](../use-cases/uc-a10-add-passkey.md) |
| `POST /account/passkeys/finish` | S | Stores the new passkey, emails the owner ([RG37](../data-model/business-rules.md#rg37)) | 201 | | [UC-A10](../use-cases/uc-a10-add-passkey.md) |
| `DELETE /account/passkeys/{id}` | S | Removes a passkey | 204 | | [UC-A10](../use-cases/uc-a10-add-passkey.md) |

### Services and connections

`handlers/catalog.go`, `handlers/connections.go`.

| Method and path | Auth | Does | Success | Mobile | Use case |
|---|---|---|---|---|---|
| `GET /services` | S | The catalogue: each service with its Actions and REActions, whether it is enabled, and the user's connection: `none`, `active` or `revoked`, with the account name at the service | 200 | Yes | [UC-S1](../use-cases/uc-s1-browse-catalogue.md) |
| `GET /services/{id}` | S | One service, with the fields and published keys of each Action and REAction | 200 | | [UC-S1](../use-cases/uc-s1-browse-catalogue.md) |
| `GET /services/{id}/connect` | S | Starts OAuth with the service. Also reconnects a revoked one | 302 | | [UC-S2](../use-cases/uc-s2-connect-service.md), [S4](../use-cases/uc-s4-reconnect-service.md) |
| `GET /services/{id}/callback` | P | The service's return: stores the subscription, back to the web client. Reads `area_session` itself: the user who started the flow must finish it | 302 | | [UC-S2](../use-cases/uc-s2-connect-service.md), [S4](../use-cases/uc-s4-reconnect-service.md) |
| `DELETE /services/{id}/connection` | S | Disconnects: revokes, deletes the subscription, disables the workflows using it. Answers `service`, `disconnected`, `disabled_workflows` and `revoke_failed` (UC-S3 4a) | 200 | | [UC-S3](../use-cases/uc-s3-disconnect-service.md) |

### Workflows and templates

`handlers/workflows.go`, `handlers/templates.go`.

| Method and path | Auth | Does | Success | Mobile | Use case |
|---|---|---|---|---|---|
| `GET /workflows` | S | The user's workflows: name, status, `missing`, enabled, paused and why, last run | 200 | Yes | [UC-W5](../use-cases/uc-w5-list-workflows.md) |
| `POST /workflows` | S | Creates a workflow from a graph, empty or from a template. Checked as a save | 201 | | [UC-W1](../use-cases/uc-w1-create-workflow.md), [W3](../use-cases/uc-w3-save-workflow.md), [T2](../use-cases/uc-t2-add-template.md) |
| `GET /workflows/{id}` | S | One workflow: name, graph, status, `missing`, `errors`, enabled | 200 | | [UC-W4](../use-cases/uc-w4-edit-workflow.md) |
| `PUT /workflows/{id}` | S | Saves the whole workflow. The server sets the status ([RG20](../data-model/business-rules.md#rg20)) | 200 | | [UC-W3](../use-cases/uc-w3-save-workflow.md), [W4](../use-cases/uc-w4-edit-workflow.md) |
| `DELETE /workflows/{id}` | S | Deletes it. Its run records stay ([RG26](../data-model/business-rules.md#rg26)) | 204 | | [UC-W7](../use-cases/uc-w7-delete-workflow.md) |
| `POST /workflows/{id}/enable` | S | Enables it, if `complete` and its services usable: else 422 `workflow_not_complete` (the missing items and errors in `errors`), `service_disabled` or `service_revoked`. Answers the workflow, as `PUT` does | 200 | Yes | [UC-W6](../use-cases/uc-w6-enable-disable-workflow.md) |
| `POST /workflows/{id}/disable` | S | Disables it. A run in progress finishes. Answers the workflow | 200 | Yes | [UC-W6](../use-cases/uc-w6-enable-disable-workflow.md) |
| `POST /workflows/{id}/run` | S | Starts a run by hand, on or off, with the trigger's keys of this moment; answers `{run_id}` at once. Refused as an enable is (422), and with 409 `run_in_progress` while a run of it is queued or running | 202 | Yes | [UC-W11](../use-cases/uc-w11-run-now.md) |
| `GET /workflows/{id}/export` | S | The portable JSON document, with no credential ([X15](../../requirements/constraints.md#x15)) | 200 | | [UC-T3](../use-cases/uc-t3-copy-json.md) |
| `POST /workflows/import` | S | Creates a workflow from a pasted document. Refused as a whole on any error ([X16](../../requirements/constraints.md#x16), [X17](../../requirements/constraints.md#x17)) | 201 | | [UC-T4](../use-cases/uc-t4-import-json.md) |
| `GET /templates` | S | Built-in templates and the user's own | 200 | | [UC-T1](../use-cases/uc-t1-browse-templates.md) |
| `GET /templates/{id}` | S | One template, with its graph | 200 | | [UC-T2](../use-cases/uc-t2-add-template.md) |
| `POST /templates` | S | Makes a template from one of the user's workflows | 201 | | [UC-T5](../use-cases/uc-t5-create-template.md) |
| `DELETE /templates/{id}` | S | Deletes one of the user's templates ([RG30](../data-model/business-rules.md#rg30)) | 204 | | [UC-T5](../use-cases/uc-t5-create-template.md) |

`PUT` replaces the whole document: the builder always holds the whole workflow, and the checks of [UC-W3](../use-cases/uc-w3-save-workflow.md) need all of it.

### Runs and notices

`handlers/runs.go`, `handlers/notices.go`.

| Method and path | Auth | Does | Success | Mobile | Use case |
|---|---|---|---|---|---|
| `GET /workflows/{id}/runs` | S | The workflow's runs, most recent first, paged | 200 | Yes | [UC-W8](../use-cases/uc-w8-run-history.md) |
| `GET /runs/{id}` | S | One run, with its steps | 200 | Yes | [UC-W9](../use-cases/uc-w9-view-run.md) |
| `GET /runs/{id}/events` | S | The run's step events, live, as Server-Sent Events ([ADR 0009](../../decisions/0009-run-progress-events.md)) | 200, stream | Yes | [UC-W9](../use-cases/uc-w9-view-run.md) |
| `GET /notices` | S | The user's notices. `?unseen=true` for the new ones only | 200 | Yes | [UC-W10](../use-cases/uc-w10-failures-warnings.md) |
| `POST /notices/{id}/seen` | S | Marks a notice as seen, when opened or dismissed ([RG29](../data-model/business-rules.md#rg29)) | 204 | Yes | [UC-W10](../use-cases/uc-w10-failures-warnings.md) |

`GET /workflows/{id}/runs` keeps working after the workflow is deleted: run records copy the workflow id ([RG26](../data-model/business-rules.md#rg26)). It is paged, 20 runs a page; another user's workflow gives an empty list. In `GET /runs/{id}`, a step shows `action` for the trigger, `reaction` for a REAction, and `type: condition` with `branch` for the condition; `started_at`, `finished_at` and `error` are absent when they are null. `GET /runs/{id}/events` comes with the `ProgressHub`, in a later ticket.

### Administration

`handlers/admin.go`. Every route here is **A**, and every state change writes an audit entry ([RG35](../data-model/business-rules.md#rg35)).

| Method and path | Does | Success | Use case |
|---|---|---|---|
| `GET /admin/users` | Searches users: `?search=jmk&page=1` | 200 | [UC-M1](../use-cases/uc-m1-inspect-users.md) |
| `GET /admin/users/{id}` | One user, their workflows and services, never a token ([X13](../../requirements/constraints.md#x13)) | 200 | [UC-M1](../use-cases/uc-m1-inspect-users.md) |
| `POST /admin/users/{id}/disable` | Disables the account, with a reason. Ends its sessions | 200 | [UC-M2](../use-cases/uc-m2-disable-ban-user.md) |
| `POST /admin/users/{id}/enable` | Enables it again | 200 | [UC-M2](../use-cases/uc-m2-disable-ban-user.md) |
| `POST /admin/users/{id}/ban` | Bans the account, with a reason. Deletes its subscriptions ([RG33](../data-model/business-rules.md#rg33)) | 200 | [UC-M2](../use-cases/uc-m2-disable-ban-user.md) |
| `POST /admin/users/{id}/lift-ban` | Lifts the ban | 200 | [UC-M2](../use-cases/uc-m2-disable-ban-user.md) |
| `POST /admin/users/{id}/emails` | Sends a reset link or a username reminder: `{"email": "password_reset"}` | 202 | [UC-M4](../use-cases/uc-m4-send-account-email.md) |
| `GET /admin/services` | Every service, enabled or not, with the number of workflows using it | 200 | [UC-M3](../use-cases/uc-m3-disable-service.md) |
| `POST /admin/services/{id}/disable` | Disables a service, with a reason | 200 | [UC-M3](../use-cases/uc-m3-disable-service.md) |
| `POST /admin/services/{id}/enable` | Enables it again | 200 | [UC-M3](../use-cases/uc-m3-disable-service.md) |
| `GET /admin/audit` | The audit log: `?admin=&user=&action=&page=` | 200 | [UC-M5](../use-cases/uc-m5-audit-log.md) |

### System

`handlers/hooks.go`, `handlers/health.go`, `handlers/catalog.go`, and Huma itself for the description.

| Method and path | Auth | Does | Success | Use case |
|---|---|---|---|---|
| `POST /hooks/{service}` | H | A webhook or a push notification. Answers before the runs start ([3.5](runtime-flows.md#a-webhook-or-a-push-arrives)) | 204 | [UC-X1](../use-cases/uc-x1-detect-action.md) |
| `GET /health` | P | The state of each dependency, within one second ([X9](../../requirements/constraints.md#x9), [X10](../../requirements/constraints.md#x10)) | 200 or 503 | [UC-X5](../use-cases/uc-x5-report-health.md) |
| `GET /about.json` | P | Service discovery, in the subject's format ([below](#aboutjson)) | 200 | [UC-S1](../use-cases/uc-s1-browse-catalogue.md) |
| `GET /openapi.json`, `GET /openapi.yaml` | P | The OpenAPI 3.1 description ([B2](../../requirements/constraints.md#b2)) | 200 | |
| `GET /docs` | P | The browsable documentation, built from the description | 200 | |

## Signing in with Google on mobile

On the web, the callback sets the cookie and redirects to the web client. The mobile app cannot read a cookie set in the browser, and putting a session token in a URL would expose it to any app that claims the same link. The callback therefore hands the app a **one-time code**, which the app trades for the session over the API ([MO5](../../requirements/constraints.md#mo5)):

```mermaid
sequenceDiagram
    autonumber
    participant APP as Mobile app
    participant BR as Browser
    participant H as handlers.Google
    participant G as Google

    APP->>BR: open SERVER/auth/google?client=mobile
    BR->>H: GET /auth/google?client=mobile
    H-->>BR: 302 to Google, state cookie (client = mobile)
    BR->>G: sign in, consent
    G-->>BR: 302 to /auth/google/callback
    BR->>H: GET /auth/google/callback, code, state
    Note over H: signs in as in 3.5, then keeps the new<br/>session under a one-time code, valid 60 s
    H-->>BR: 302 to area://auth?code=one-time code
    BR-->>APP: the app opens on its link
    APP->>H: POST /auth/google/exchange, code
    H-->>APP: 201, session token, expires_at, user
```

The app reaches the server at the address the user set ([UC-A8](../use-cases/uc-a8-set-server-address.md)), so the `area://` link carries no server name. The code works once, and only for 60 seconds. It is kept in memory: a server restart in those 60 seconds makes the user sign in again.

## Errors

Every error answer has the same body: Huma's problem details ([RFC 9457](https://www.rfc-editor.org/rfc/rfc9457)), with one field added, `code`, which clients use to choose a message in the user's language. `detail` is in English and meant for developers.

```json
{
  "status": 422,
  "title": "Unprocessable Entity",
  "code": "workflow_not_complete",
  "detail": "Finish the workflow before enabling it",
  "errors": [
    {
      "location": "body.nodes[2].fields.channel",
      "message": "A required field is empty"
    }
  ]
}
```

| Field | Content |
|---|---|
| `status` | The HTTP status, repeated |
| `title` | The status's standard text |
| `code` | AREA's code, stable: clients test it. Listed in the OpenAPI description |
| `detail` | A sentence for developers. Never a secret, a query or a stack trace |
| `errors` | For 422: the fields at fault. `location` is a path into the request |

The status comes from the error kind of the use case ([3.2](layers.md#errors)). The codes, by status:

| Status | When | Example codes |
|---|---|---|
| 400 | The request is not JSON | `malformed_request` |
| 401 | No valid session, wrong password, wrong hook signature | `not_signed_in`, `wrong_credentials`, `bad_signature` |
| 403 | Signed in but not allowed; a cross-site request; an account not confirmed or not active | `admin_only`, `cross_site_request`, `account_not_confirmed`, `account_unavailable` |
| 404 | Not found, **or owned by someone else** | `not_found` |
| 409 | The state forbids it, or the value is taken | `username_taken`, `already_confirmed`, `service_already_connected`, `last_admin`, `run_in_progress` |
| 413 | Body over 1 MiB | `request_too_large` |
| 422 | The input breaks a rule | `invalid_input`, `link_invalid`, `link_expired`, `workflow_not_complete`, `service_revoked`, `service_disabled`, `import_invalid` |
| 429 | Too many attempts | `too_many_attempts`, with `Retry-After` |
| 502 | An external service did not answer | `service_unavailable` |
| 503 | A feature whose variables are not set on this server | `google_unavailable`, `service_not_configured` |
| 500 | Anything else, logged with the request id | `internal_error` |

`GET /auth/google/callback` is a page, not a call: on a refusal it redirects to the web client's `/sign-in?error=<code>` instead of answering a problem. The codes:

| Code | When |
|---|---|
| `google_cancelled` | The visitor cancelled at Google (UC-A4 3a) |
| `google_failed` | The `area_oauth` cookie is missing, altered or expired, the `state` differs, Google sent an error, the ID token is refused (5a), or the server failed. Logged with the request id |
| `google_email_unverified` | A local account uses the email, and Google says it is not verified (6d): sign in with the password, then link Google |
| `account_unavailable` | The account is banned (6e), or disabled (7a) |
| `google_unavailable` | Google sign-in is not set up on this server |

`GET /services/{id}/callback` is a page too: it redirects to the web client's `/services?connected=<id>`, or on a refusal to `/services?error=<code>`. The codes:

| Code | When |
|---|---|
| `connect_cancelled` | The user refused on the service's page (UC-S2 3a) |
| `connect_failed` | The `area_oauth` cookie is missing, altered or expired, it was started by another user, the `state` differs, the service sent an error or refused the code (5a), or the server failed (5b). Logged with the request id |
| `not_signed_in` | No valid `area_session`: the session ended during the flow |
| `service_already_connected` | Another flow of the same user connected the service first |
| `service_disabled` | An admin disabled the service during the flow |

A saved workflow lists its problems in `errors`, each with a stable code in `error` and the `node`, `field` and `key` at fault ([UC-W3](../use-cases/uc-w3-save-workflow.md#statuses)):

| Code | When |
|---|---|
| `trigger_count`, `connection_into_trigger`, `unknown_node`, `bad_output`, `loop`, `unreachable`, `branches_join`, `no_tests`, `bad_match`, `bad_operator`, `duplicate_node` | A [structure rule](../use-cases/uc-w3-save-workflow.md#structure-rules) is broken. The other checks wait until the structure is right |
| `unknown_service`, `unknown_action`, `unknown_reaction`, `unknown_field` | The node or field is not in the catalogue |
| `wrong_type`, `unknown_option` | The field's value is not of its catalogue type, or not one of its options |
| `unknown_key`, `bad_key_path`, `list_operator` | A key path names no key published before the node, is not `{{ node.key }}` with an optional quoted default, or uses a list where text is expected ([UC-W2](../use-cases/uc-w2-map-data.md#comparison-rules)) |
| A service's own code, such as `too_small` or `unknown_time_zone` | The service's `Check` refused the field |

`code` is added by replacing Huma's error constructor once, at startup:

```go
// handlers/errors.go
type Problem struct {
    huma.ErrorModel
    Code string `json:"code" doc:"AREA's error code, stable across versions"`
}

func init() {
    humaDefault := huma.NewError // keeps Huma's 422 details
    huma.NewError = func(status int, msg string, errs ...error) huma.StatusError {
        base := humaDefault(status, msg, errs...).(*huma.ErrorModel)
        return &Problem{ErrorModel: *base, Code: defaultCode(status)}
    }
}
```

`toHTTPError` ([3.2](layers.md#one-use-case-through-the-layers)) builds a `Problem` from the use case's error kind, with the code the use case chose.

## The OpenAPI description

The description is generated from the code, never written by hand ([ADR 0019](../../decisions/0019-openapi-generated-with-huma.md)). Each `huma.Register` adds one operation: its path and method, its input struct (path, query, header and body), its output struct, its security and its errors. The `doc` and `example` tags of the structs become the descriptions and examples.

```mermaid
flowchart LR
    subgraph Server["server/"]
        GO["handlers/*.go<br/>huma.Register, typed input and output"]
        CMD["area openapi<br/>no database needed"]
        YAML["openapi.yaml<br/>committed"]
        GO --> CMD --> YAML
        GO --> LIVE["/openapi.json, /openapi.yaml, /docs<br/>served at run time"]
    end
    YAML --> TS["openapi-typescript<br/>web/src/api/"]
    YAML --> DART["OpenAPI Generator dart-dio<br/>mobile/lib/api/"]
    YAML --> CI{"CI: regenerate,<br/>any difference?"}
    CI -- Yes --> FAIL(("Build fails"))
    CI -- No --> PASS(("Build passes"))
```

- **Changing a route** changes the Go struct, then `go run . openapi > openapi.yaml`, then the two clients are regenerated. The pull request carries all three.
- **CI** runs the same command and the two generators, and fails when anything differs from what is committed. That is the check [B3](../../requirements/constraints.md#b3) asks for: the description cannot disagree with the server, because it is made from it; the clients cannot disagree with the description, because they are made from it.
- **Routes that are not JSON** are in the description too, so that it covers every endpoint ([B2](../../requirements/constraints.md#b2)): the `302` redirects with their `Location`, the Server-Sent Events stream (`text/event-stream`, with the event's schema), and the hook (its body is the service's own, described as an object).
- **`/docs`** uses Stoplight Elements, Huma's default.

## `/about.json`

Required by the subject, in a fixed format. Public, and built from the registry at each call, so it always matches the code ([P3](README.md#principles)):

```json
{
  "client": {
    "host": "203.0.113.7"
  },
  "server": {
    "current_time": 1796638500,
    "services": [
      {
        "name": "github",
        "actions": [
          { "name": "new_issue", "description": "An issue is opened in a repository" }
        ],
        "reactions": [
          { "name": "create_comment", "description": "Comment on an issue" }
        ]
      },
      {
        "name": "timeblock",
        "actions": [
          { "name": "every", "description": "Every N minutes, hours, days, months or years, in a time zone" }
        ],
        "reactions": [
          { "name": "sleep", "description": "Waits N seconds, minutes, hours or days (7 days at most), then goes on" }
        ]
      }
    ]
  }
}
```

- `client.host`: the caller's IP address. Behind the reverse proxy, from `X-Forwarded-For`, trusted only from the proxy's address (3.8).
- `server.current_time`: the server's clock, in Unix seconds.
- `name` is the fixed key of the service, Action or REAction ([UC-S1](../use-cases/uc-s1-browse-catalogue.md#identifiers)).
- Services disabled by an admin are left out.

`/about.json` is for the subject's checks. The clients use `GET /services`, which has the fields, the published keys and the user's connections.

## `/health`

[UC-X5](../use-cases/uc-x5-report-health.md), following the [health brief](../../planning/questions/health-reporting.md): the request only reads local state and pings the database. The providers are checked by a background job ([3.5](runtime-flows.md#background-work)), and `/health` gives their last result, so a slow provider cannot slow it down and the health checks add no load to the providers. The database ping has a 500 ms limit, so the answer always comes within one second ([X10](../../requirements/constraints.md#x10)).

| Check | Up when |
|---|---|
| `database` | `SELECT 1` answers within 500 ms, at each request |
| `google_oidc` | Google's discovery document answered at the last check, less than 2 minutes ago. The result carries `checked_at` |
| `hooks` | The scheduler ticked in the last minute, and the engine's workers are running |

| Overall `status` | When | HTTP status |
|---|---|---|
| `up` | Every check is up | 200 |
| `degraded` | The database is up, something else is down | 200 |
| `down` | The database is down | 503 |

`version` is the release, from the build ([X3](../../requirements/constraints.md#x3)). The answer never holds a connection string, a secret or a stack trace. The deployment check calls it ([3.8](configuration-and-deployment.md#deploying-a-release)).

## Adding an endpoint

1. The use case method exists, and returns an error kind ([3.2](layers.md#errors)).
2. In `handlers/<group>.go`, write the input and output structs, with `doc` tags.
3. Call `huma.Register` with `OperationID`, method, path, `Security`, `Errors` and `Tags`.
4. Copy the model into the output struct. Never return a model ([L6](layers.md#rules)).
5. Write a `humatest` test: the success, 401, 404 and 422.
6. Run `go run . openapi > openapi.yaml`, then regenerate both clients.
7. Add the route to this page.

## Open points

| # | Point | Proposal |
|---|---|---|
| 1 | [ADR 0009](../../decisions/0009-run-progress-events.md) names `GET /runs?unseen=true` and `POST /runs/{id}/seen`. Since then, the data model has a `NOTICES` table, which also holds the reconnect notices | `GET /notices` and `POST /notices/{id}/seen`, as above. ADR 0009's routes need a note pointing here. Its `POST /workflows/{id}/run` exists ([UC-W11](../use-cases/uc-w11-run-now.md)), and answers `{run_id}` with 202 as the ADR says |
| 2 | UC-W10 shows a notice "at once" when the app is open | The clients ask `GET /notices?unseen=true` every 30 seconds while open. A per-user event stream can replace this later |
| 3 | The cookie works when the web client and the API share a site (`localhost`, or two subdomains of one domain). Two unrelated domains would need `SameSite=None` | One domain with two subdomains in production ([3.8](configuration-and-deployment.md#production)) |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-08 | First version: conventions, authentication, routes by group, mobile Google sign-in, errors, OpenAPI, `/about.json`, `/health`, adding an endpoint. | Jean-Marc |
| 2026-12-08 | `/health` answers from cached provider results, as the health brief recommends. | Jean-Marc |
| 2026-12-08 | Open point on the former interfaces page removed: that page is deleted. | Jean-Marc |
| 2026-12-08 | Links to 3.7 Security. | Jean-Marc |
| 2026-12-09 | Error codes of the confirmation link (UC-A2): `link_invalid` and `link_expired` (422), `already_confirmed` (409). | Liam |
| 2026-12-09 | Admin routes list the role `admin` in their security requirements; `middleware.Session` takes `AREA_PUBLIC_URL` for the `Origin` check. | Liam |
| 2026-12-09 | Password reset (UC-A6): `POST /password-reset/confirm` answers `link_invalid` or `link_expired` (422) like confirmation, and reports a password that breaks a rule at `body.new_password`. The number of closed sessions is logged, not returned. | Liam |
| 2026-12-10 | The `/about.json` example uses the time block's `every` Action, as built (AREA-305). | Liam |
| 2026-12-10 | Status 503 and the Google callback's error codes (AREA-296). | Liam |
| 2026-12-10 | Connecting a service (AREA-306): the callback is public and checks the session itself, its error codes, `service_not_configured` (503); disconnecting answers 200 with UC-S3's output instead of 204. | Liam |
| 2026-12-10 | The codes of a workflow's `errors` (AREA-307). | Liam |
| 2026-12-10 | Runs (AREA-308): the page size of the history, and the fields of a step. | Liam |
| 2026-12-10 | Enabling and disabling answer the workflow, and their refusals (AREA-309). | Liam |
| 2026-12-10 | `GET /workflows` lists each workflow's `missing`, so a client can say why it cannot be switched on (AREA-312). | Liam |
| 2026-12-10 | `POST /workflows/{id}/run` and `run_in_progress` (409): a run by hand (AREA-312). | Liam |
| 2026-12-23 | `two_next`, `condition_count` and `condition_after_condition` are gone from the codes of `errors` (AREA-316). | Liam |
| 2026-12-23 | The `/about.json` example shows the time block's `sleep`. | Liam |
