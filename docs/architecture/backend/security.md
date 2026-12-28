# 3.7 Security

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-09 |
| **Owner** | Jean-Marc |
| **Chapter** | [3. Backend](README.md) |

## Purpose

What the server protects, from whom, and how. The rules of the use cases and the business rules are not repeated: this page says how the server carries them out, and fills the gaps the other pages left to it.

## What is protected

| Asset | Why it matters | Where it lives |
|---|---|---|
| **Service tokens** | The most sensitive data: they act on the users' GitHub, Gmail, Calendar, Discord and Spotify accounts while they are away ([B6](../../requirements/constraints.md#b6)) | `SUBSCRIPTIONS`, encrypted |
| Passwords | Often reused on other sites | `USERS`, as Argon2id hashes |
| Session tokens, email links, passkey challenges | Each one is a way into an account | Hashes in `SESSIONS`, `ACCOUNT_TOKENS`; `PASSKEY_CHALLENGES` |
| The users' workflows and run history | Private to their owner ([RG19](../data-model/business-rules.md#rg19)) | `WORKFLOWS`, `RUNS`, `RUN_STEPS` |
| The audit log | The record of what admins did ([X14](../../requirements/constraints.md#x14)) | `AUDIT_ENTRIES` |
| The server's secrets | `AREA_ENCRYPTION_KEY` opens every service token | The environment only ([3.8](configuration-and-deployment.md#environment-variables)) |

## Trust boundaries

```mermaid
flowchart LR
    subgraph Internet["Untrusted: the internet"]
        U["Browsers, mobile app"]
        EXT["External services<br/>(their webhooks)"]
        ATT["Anyone else"]
    end
    subgraph VM["The VM"]
        PX["Reverse proxy<br/>HTTPS ends here"]
        subgraph Net["Compose network: no published port but the proxy's"]
            SRV["server<br/>checks every request"]
            DB[("db")]
        end
        ENV["Environment<br/>secrets"]
    end
    OUT["Service APIs, Google, SMTP"]

    U -- "HTTPS: session token" --> PX
    EXT -- "HTTPS: signed delivery" --> PX
    ATT -. "same door, no session" .-> PX
    PX --> SRV
    SRV --> DB
    ENV -. "read at start" .-> SRV
    SRV -- "HTTPS, fixed hosts" --> OUT
```

- **Everything that crosses the proxy is untrusted** until the server has checked it: a session for a user, a signature for a service. The proxy adds HTTPS and nothing else; the server never trusts a header from outside except `X-Forwarded-For`, and only from the proxy.
- **The database is reached only by the server**, on the Compose network ([P2](README.md#principles)). In production it publishes no port.
- **The server only calls fixed hosts**: each service's API, Google, the SMTP server. No user input ever chooses where the server sends a request (see [Outgoing requests](#outgoing-requests)).

## Threats and answers

| # | Threat | Answer | Section |
|---|---|---|---|
| TH1 | Guessing passwords, or trying passwords leaked elsewhere | Lockout after 5 failures per username; long passwords, common ones refused; Argon2id | [Passwords](#passwords) |
| TH2 | Learning whether an account exists | The same answer for a wrong username and a wrong password, for any email at reset and registration; a dummy hash for unknown usernames, so the time is the same; the account's state shown only after the right password | [Passwords](#passwords) |
| TH3 | Stealing a session | Random 256-bit tokens, stored as hashes; `HttpOnly` cookie; 7 days at most; ended by sign-out, password change, disable, ban | [Tokens](#tokens) |
| TH4 | Another site acting through the user's browser (CSRF) | `SameSite=Lax` and the `Origin` check on every cookie request that changes data | [Sessions in the browser](#sessions-in-the-browser) |
| TH5 | Reading or changing another user's data by changing an id | Every query is scoped to the signed-in user; someone else's object is answered as not found | [Authorization](#authorization) |
| TH6 | A database dump leaking the service tokens | AES-256-GCM with a key that is not in the database; each token bound to its row | [Service tokens at rest](#service-tokens-at-rest) |
| TH7 | A forged webhook starting runs | Each delivery's signature is checked before anything else; a secret per hook | [Hooks](#hooks) |
| TH8 | A replayed webhook running twice | Each event id is handled once per workflow ([RG25](../data-model/business-rules.md#rg25)) | [Hooks](#hooks) |
| TH9 | Hijacking an OAuth flow (sign-in, linking, connecting a service) | `state` and PKCE in a signed cookie, the flow bound to the user who started it | [OAuth flows](#oauth-flows) |
| TH10 | Running code through a workflow | Key paths are replaced as text only, by a small parser; no template engine ([B12](../../requirements/constraints.md#b12)) | [Input](#input) |
| TH11 | An admin abusing their role, or hiding it | Admins never see a token ([X13](../../requirements/constraints.md#x13)); every action is audited; the server cannot change or delete an audit entry | [Administration](#administration) |
| TH12 | Secrets in the repository, the image or the logs | Environment only; redacted logs; generic errors; secret scanning in CI | [Secrets and logs](#secrets-and-logs) |
| TH13 | Exhausting the server | Body limit, time limits, 20 run workers, a limit on concurrent password hashing | [Limits](#limits) |
| TH14 | A known flaw in a dependency | `govulncheck` in CI | [Dependencies](#dependencies) |

## Passwords

The rules are in [UC-A1](../use-cases/uc-a1-register.md#password-rules) ([RG3](../data-model/business-rules.md#rg3)). How the server applies them:

| Topic | Choice |
|---|---|
| Hash | Argon2id, `golang.org/x/crypto/argon2`, with a random 16-byte salt per password |
| Parameters | Memory 64 MiB, 3 passes, 1 thread, 32-byte output: the second recommended setting of RFC 9106. To be measured on the VM: one hash should take about 100 ms there |
| Stored as | The PHC string: `$argon2id$v=19$m=65536,t=3,p=1$<salt>$<hash>`. The parameters travel with the hash, so they can be raised later |
| Raising the parameters | At the next successful sign-in, a hash with older parameters is computed again with the new ones, and replaced |
| Comparing | `subtle.ConstantTimeCompare` on the derived keys |
| Unknown username | The password is checked against a fixed dummy hash, so a wrong username takes as long as a wrong password (TH2) |
| Common passwords | A list of the 100,000 most common passwords, embedded in the binary with `embed`, compared without regard to case |
| Length | 12 to 128 characters, counted in Unicode characters. The 128 limit is checked before hashing |
| Concurrent hashing | At most 4 hashes at once, with a semaphore: each one takes 64 MiB, and the VM is small ([P5](../../requirements/constraints.md#p5)). Others wait, within the request's time limit |
| Lockout | 5 failures in 15 minutes per username, stored in `SIGN_IN_LOCKS`, so a restart does not clear it ([RG40](../data-model/business-rules.md#rg40)) |

## Tokens

Every secret the server hands out is made the same way: 32 bytes from `crypto/rand`, sent as base64url (43 characters). The server keeps only its SHA-256 hash ([RG9](../data-model/business-rules.md#rg9)). A token is found by its hash, so a database dump gives no usable token, and no comparison of secrets happens in code.

```go
// auth/tokens.go
func NewToken() (token string, hash []byte) {
    b := make([]byte, 32)
    rand.Read(b) // crypto/rand: never fails on supported platforms
    token = base64.RawURLEncoding.EncodeToString(b)
    sum := sha256.Sum256([]byte(token))
    return token, sum[:]
}
```

SHA-256 is enough here, unlike for passwords: a 256-bit random token cannot be guessed, so a slow hash adds nothing.

| Token | Lifetime | Use | Ended by |
|---|---|---|---|
| Session | 7 days from sign-in, no extension ([RG10](../data-model/business-rules.md#rg10)) | Every signed-in request | Sign-out, password change, disable, ban, account deletion ([RG11](../data-model/business-rules.md#rg11)) |
| Confirmation link | 24 hours, once ([RG12](../data-model/business-rules.md#rg12), [RG13](../data-model/business-rules.md#rg13)) | `POST /account/confirm` | Use, a newer link for the same account |
| Reset link | 1 hour, once | `POST /password-reset/confirm` | Use, a newer link for the same account |
| Passkey challenge | 5 minutes, once ([RG39](../data-model/business-rules.md#rg39)) | Passkey sign-in or registration | Use, even a failed one ([3.5](runtime-flows.md#with-a-passkey)) |
| Mobile hand-off code | 60 seconds, once, in memory | `POST /auth/google/exchange` ([3.6](http-api.md#signing-in-with-google-on-mobile)) | Use |

Email links open the **web client** (`AREA_PUBLIC_URL/confirm?token=…`), which posts the token to the API. The API never accepts these tokens in a `GET`, so a link opened by an email scanner does nothing.

### Sessions in the browser

| Attribute of `area_session` | Value | Why |
|---|---|---|
| `HttpOnly` | Yes | Scripts cannot read it, even after an XSS in the web client |
| `Secure` | Yes | Never sent over plain HTTP. Browsers accept it on `http://localhost`, so development works |
| `SameSite` | `Lax` | Not sent on requests started by another site, except top-level navigations |
| `Path` | `/` | |
| `Expires` | The session's end | The browser drops it with the session |
| `Domain` | Not set | Sent only to the API's host |

`SameSite=Lax` still lets another site's page navigate the browser to the API with a `GET`. Two rules close what is left (TH4):

- **No `GET` changes anything.** The only `GET` routes that act are the OAuth starts and callbacks, which are protected by `state` ([OAuth flows](#oauth-flows)).
- **Every `POST`, `PUT`, `PATCH` and `DELETE` with the cookie** must carry an `Origin` header equal to `AREA_PUBLIC_URL`, or is refused with 403 ([3.6](http-api.md#authentication)). Browsers always send `Origin` on these requests.

CORS allows `AREA_PUBLIC_URL` alone, with credentials, and the methods and headers the API uses. It exposes `Retry-After` to that origin, so the sign-in page can say how long a lock lasts. A bearer token (mobile) is never sent by a browser on its own, so it needs neither check.

## OAuth flows

Three flows use the authorization code: Google sign-in, linking Google ([UC-A9](../use-cases/uc-a9-link-google.md)), and connecting a service ([UC-S2](../use-cases/uc-s2-connect-service.md)). Between the redirect and the callback, the server keeps nothing in the database: the flow's data is in a cookie the server signs. This settles the open point of [3.5](runtime-flows.md#open-points).

| Cookie `area_oauth` | Value |
|---|---|
| Content | `state` (32 random bytes), the PKCE verifier, the `nonce` (Google), the flow (`signin`, `link`, `connect`), the service, the user id for `link` and `connect`, the client (`web`, `mobile`), the expiry |
| Protection | Encrypted and authenticated with AES-256-GCM and the cookie key ([keys](#keys)): the browser can neither read the state, the verifier and the nonce, nor change them |
| Lifetime | 10 minutes, then refused |
| Attributes | `HttpOnly`, `Secure`, `SameSite=Lax` (the callback is a top-level navigation from the provider, which `Lax` allows), `Path=/` |
| Deleted | At the callback, whatever the result |

At the callback, before exchanging the code, the server checks, in order:

```mermaid
flowchart TD
    CB(("Callback: code, state")) --> C1{"area_oauth present,<br/>decrypts, not expired?"}
    C1 -- No --> R(("Refused, nothing stored"))
    C1 -- Yes --> C2{"state equals the cookie's,<br/>compared in constant time?"}
    C2 -- No --> R
    C2 -- Yes --> C3{"The provider sent an error<br/>(consent refused)?"}
    C3 -- Yes --> BACK(("Back to the client,<br/>nothing stored"))
    C3 -- No --> C4{"Flow link or connect:<br/>signed in as the cookie's user?"}
    C4 -- No --> R
    C4 -- Yes --> EX["Exchange the code with the PKCE verifier"]
    EX --> ID{"Google: ID token valid?<br/>signature, iss, aud, exp, nonce"}
    ID -- No --> R
    ID -- Yes --> GO(("Continue the flow (3.5)"))
```

- **PKCE** (`S256`) is used with every provider that supports it, Google included ([ADR 0014](../../decisions/0014-google-sign-in-merges-verified-emails.md)).
- **The ID token** is checked with `github.com/coreos/go-oidc/v3`, which fetches and caches Google's keys: signature, `iss`, `aud` equal to `GOOGLE_CLIENT_ID`, expiry, and a `nonce` that was in the cookie. `email_verified` decides the merge ([RG7](../data-model/business-rules.md#rg7)).
- **Binding to the user** (step C4) stops an attacker from making a victim's browser finish the attacker's flow, which would link the attacker's GitHub account, or Google identity, to the victim's AREA account.
- **Redirect targets are fixed**: after the callback, the server redirects only to `AREA_PUBLIC_URL` paths or to `area://auth`. No redirect URL is taken from the request.

## Service tokens at rest

Service tokens are encrypted with AES-256-GCM before they are written, and decrypted only by `Connections.Token`, just before a call ([RG15](../data-model/business-rules.md#rg15)).

| Topic | Choice |
|---|---|
| Algorithm | AES-256-GCM, from the standard library (`crypto/aes`, `crypto/cipher`) |
| Key | The token key, derived from `AREA_ENCRYPTION_KEY` ([keys](#keys)) |
| Nonce | 12 random bytes per encryption. Each refresh writes a new nonce |
| Bound to its row | The additional data is the subscription id and the column (`access_token` or `refresh_token`). A token copied into another row, or into the other column, fails to decrypt |
| Stored as | `bytea`: one version byte, the nonce, the ciphertext with its tag |
| Version byte | `1` today. It names the key, so a new key can be introduced later without decrypting everything at once |

```go
// auth/cipher.go
func (c *Cipher) Seal(plain []byte, subscriptionID uuid.UUID, column string) []byte {
    nonce := make([]byte, c.aead.NonceSize())
    rand.Read(nonce)
    ad := append(subscriptionID[:], column...)
    out := append([]byte{keyVersion}, nonce...)
    return c.aead.Seal(out, nonce, plain, ad)
}
```

- **Never returned**: no response type has a token field ([L6](layers.md#rules)). The admin pages show a service's name and status, never its tokens ([X13](../../requirements/constraints.md#x13)).
- **Never logged**, and never in an error message: a failed call to a service is logged with its status code and the service's error code only.
- **Losing or changing the key** makes every stored token unreadable. The server then treats each subscription as revoked ([UC-X4](../use-cases/uc-x4-mark-revoked.md)), and the users reconnect. It is a recovery path, not a data loss.
- **Revoked at the service** when they are no longer needed: on disconnection ([UC-S3](../use-cases/uc-s3-disconnect-service.md)), a ban ([RG33](../data-model/business-rules.md#rg33)) and account deletion ([RG42](../data-model/business-rules.md#rg42)).
- **Scopes**: each service asks only for the scopes its Actions and REActions need, listed in its `OAuthSettings` ([3.4](class-model.md#catalogue-and-services)).

## Keys

One secret, `AREA_ENCRYPTION_KEY`, gives every key the server needs, each for one purpose, with HKDF-SHA-256 (`crypto/hkdf`, `auth.DeriveKey`). A key used for one purpose can never be used for another, and the operator has one secret to keep.

```mermaid
flowchart LR
    K["AREA_ENCRYPTION_KEY<br/>32 random bytes"] --> H{"HKDF-SHA-256"}
    H -- "info: area/tokens/v1" --> T["Token key<br/>AES-256-GCM, service tokens"]
    H -- "info: area/cookies/v1" --> C["Cookie key<br/>AES-256-GCM, area_oauth"]
    H -- "info: area/hooks/v1" --> W["Hook key<br/>HMAC, one secret per hook"]
```

The key is read from the environment at start ([3.8](configuration-and-deployment.md#environment-variables)), checked for length, and kept in memory only. It is never written, logged, or part of the health report.

## Hooks

`POST /hooks/{service}` is public: anyone can call it. Each service proves its deliveries, and the server checks the proof **before reading anything else** from the body ([UC-X1](../use-cases/uc-x1-detect-action.md), 2a).

| Service | Proof | Secret |
|---|---|---|
| GitHub | `X-Hub-Signature-256`: HMAC-SHA-256 of the raw body | One per hook, derived when the hook is registered: `HMAC(hook key, workflow id)`. Nothing to store, and a secret that leaks opens one hook only |
| Gmail (Pub/Sub push) | A Google-signed OIDC token in `Authorization`, with the audience `AREA_SERVER_URL/hooks/gmail` | None on AREA's side: the token is checked like an ID token |
| Google Calendar | `X-Goog-Channel-Token`, set when the watch starts | Derived like GitHub's, from the subscription id |

```go
// services/github/hooks.go
func (s *GitHub) Verify(body []byte, header string, secret []byte) bool {
    mac := hmac.New(sha256.New, secret)
    mac.Write(body)
    want := "sha256=" + hex.EncodeToString(mac.Sum(nil))
    return hmac.Equal([]byte(want), []byte(header)) // constant time
}
```

- The body is read once, at most 1 MiB, and the signature is computed on those exact bytes.
- A delivery with a bad signature gets 401, and is logged with the service and the hook id only, never the body.
- **Replays** are harmless: an event id already handled for a workflow is dropped (TH8). A replayed delivery of an event older than 15 days, after its record is purged, could run again; services sign deliveries but GitHub's carry no timestamp. Accepted: an attacker needs a valid, captured delivery, and the effect is one more run of the user's own workflow.

## Authorization

| Rule | How |
|---|---|
| A user reaches only their own objects ([RG19](../data-model/business-rules.md#rg19)) | Every repository function that reads a user's object takes the user id and puts it in the `WHERE` clause ([3.2](layers.md#one-use-case-through-the-layers)). There is no "get by id" without a user, except in `Admin` |
| Someone else's object looks absent | The answer is 404, the same as for an id that does not exist, so ids cannot be probed (TH5) |
| Ids cannot be guessed | UUIDs, version 4 |
| Admin routes | The session middleware checks `role = admin` from the database at each request, so a demoted admin loses access at once ([X11](../../requirements/constraints.md#x11)) |
| Disabled and banned accounts | `SignIn.Lookup` checks the state at each request, and their sessions are deleted anyway ([X12](../../requirements/constraints.md#x12), [RG11](../data-model/business-rules.md#rg11)) |
| Sensitive actions ask again | Deleting the account asks for the password, Google or a passkey again ([UC-A12](../use-cases/uc-a12-delete-account.md)). Failed passwords there count towards the lockout |
| Admins on themselves | An admin cannot disable or ban themselves ([RG34](../data-model/business-rules.md#rg34)); the last admin cannot delete their account ([RG43](../data-model/business-rules.md#rg43)) |

## Administration

The [audit log brief](../../planning/questions/audit-log.md) recommends an append-only table with a restricted role, which this page follows:

- **Two database roles.** The migrations run as the owner of the schema. The server runs as `area_app`, which has `SELECT` and `INSERT` on `AUDIT_ENTRIES` and `AUDIT_ENTRY_RUNS`, and no `UPDATE` or `DELETE`. Even a bug or an SQL injection in the server cannot change the log ([RG35](../data-model/business-rules.md#rg35)). A migration creates the grants; [3.8](configuration-and-deployment.md#environment-variables) then needs a second connection string for `migrate`.
- **Written in the same transaction** as the action it records: an action without its entry cannot happen.
- **Admins see no token** and no password hash: the admin response types do not have those fields ([X13](../../requirements/constraints.md#x13)).
- **Hash chaining** of the entries, to detect edits made directly in the database by its owner, is left for later, as the brief says.

## Input

| Rule | How |
|---|---|
| Every input has a type | Huma checks paths, queries and bodies against the operation's structs before the handler runs, and answers 422 when they do not match ([3.6](http-api.md#errors)) |
| Business rules in the use cases | Usernames, emails and passwords are checked in `usecases/validate.go`, never only in the clients ([G3](../../requirements/constraints.md#g3)) |
| No SQL is built from strings | Every query goes through GORM with parameters. Raw SQL, where needed, uses `?` placeholders only. Checked in review, and by `gosec` in golangci-lint |
| Key paths are text substitution only | `{{ node.key }}` and `{{ node.key ?? "default" }}` are read by a small parser in `graph/` (`graph.KeyPaths`), used by the save checks and by the engine, which looks the key up in the run's values and inserts the text. No template engine, no expressions, no function calls ([B12](../../requirements/constraints.md#b12)). The default is a quoted literal |
| Condition tests are fixed operators | The eight text operators of [3.4](class-model.md#workflows-and-templates), nothing evaluated |
| Imported JSON is untrusted | An import is checked as a save, and refused as a whole on any error ([X17](../../requirements/constraints.md#x17)). It never carries a credential ([X15](../../requirements/constraints.md#x15)) |
| Email content | User-supplied values (a username) are escaped by `html/template` in the email templates |

### Outgoing requests

The server calls external services with user-supplied values, such as a repository name or a Discord channel. These values never choose the host, and never escape their place in the request:

- Each service's client has its **base URL as a constant**; a user value never becomes a URL.
- Values in a path are escaped with `url.PathEscape`; values in a body are JSON-encoded. `owner/repo` is checked against GitHub's allowed characters before use.
- Every HTTP client has a 30-second time limit, and does not follow a redirect to another host.

So no user can make the server send a request to an address of their choosing (SSRF), such as the database or the VM's metadata service.

## Secrets and logs

| Rule | How |
|---|---|
| Secrets come from the environment ([X8](../../requirements/constraints.md#x8)) | `config.Load` is the only reader. `.env` is in `.gitignore`; the image contains no `.env` |
| Secrets never reach a log | `logger/` drops any attribute named like `token`, `password`, `secret`, `key`, `authorization` or `cookie`, and the request logger never logs bodies or headers ([3.8](configuration-and-deployment.md#logs)) |
| Errors reveal nothing | A 500 says "internal error" and the request id; the details go to the log. No stack trace, query or connection string in a response ([X10](../../requirements/constraints.md#x10)) |
| `/health` reveals nothing | States and times only ([3.6](http-api.md#health)) |
| Secret scanning ([X6](../../requirements/constraints.md#x6)) | **Not in CI yet.** Proposed: a `gitleaks` job on every pull request, and once over the whole history |

## Limits

| Limit | Value | Against |
|---|---|---|
| Request body | 1 MiB | Large bodies |
| Request time | 30 s for a normal route; the event stream has no limit but ends with the run | Slow requests |
| Password hashing | 4 at once | Memory exhaustion |
| Password sign-in | 5 failures per username in 15 minutes | TH1 |
| Emails sent on request (confirmation, reset) | One per address and per kind per minute, in memory: a confirmation or "account exists" email never holds a reset email back | Using AREA to flood someone's inbox |
| Runs | 20 at once, server-wide ([UC-X2](../use-cases/uc-x2-run-workflow.md#concurrent-runs)) | A flood of events |
| Sleep | 7 days, without a place among the 20 runs | Runs that wait piling up in memory |
| REAction call | 30 s | A service that hangs |

There is no general rate limit per address in the MVP. The reverse proxy can add one without changing the server.

## Dependencies

| Check | Where | State |
|---|---|---|
| `govulncheck ./...`: known flaws in the code paths actually used | CI, `lint_job` | **To add** |
| `gosec` rules in golangci-lint | `.golangci.yml` | To enable with the server code |
| Dependabot for Go modules, the npm packages and the Docker images | `.github/dependabot.yml` | **To add** |
| Pinned images | `postgres:19-alpine`, `axllent/mailpit:v1.27`, distroless | Done for Compose |

## Open points

| # | Point | Proposal |
|---|---|---|
| 1 | Secret scanning ([X6](../../requirements/constraints.md#x6)), `govulncheck` and Dependabot are not in CI | Add the three; owner of the CI to decide ([SYS-SECRETS](../../requirements/features.md#sys-secrets)) |
| 2 | Two database roles change the Compose file and `.env.example` | `DATABASE_URL` for the server (`area_app`), `MIGRATE_DATABASE_URL` for `migrate` (owner). To update in [3.8](configuration-and-deployment.md) once agreed |
| 3 | `go-oidc` is a new dependency | Small, maintained by CoreOS/Red Hat, and the usual choice with `x/oauth2`. To add to the tech stack |
| 4 | The Argon2id parameters | Measure on the VM; lower the memory if one hash takes much more than 100 ms |
| 5 | A new encryption key, while keeping the old tokens readable | The version byte allows it. The procedure (a second variable, a job that re-encrypts) is written when it is needed |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-08 | First version: assets, trust boundaries, threats, passwords, tokens, sessions, OAuth, service tokens, keys, hooks, authorization, administration, input, outgoing requests, secrets, limits, dependencies. | Jean-Marc |
| 2026-12-09 | The email limit counts each kind on its own (confirmation, reset), so a reset asked for right after another account email still arrives (AREA-294). | Liam |
| 2026-12-10 | `area_oauth` is encrypted with AES-256-GCM, not only signed, and carries the nonce; HKDF from the standard library (AREA-296). | Liam |
| 2026-12-10 | The key-path parser is `graph.KeyPaths`, shared by the save checks and the engine (AREA-307). | Liam |
| 2026-12-10 | CORS exposes `Retry-After` to the web client (AREA-311). | Liam |
