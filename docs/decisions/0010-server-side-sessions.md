# ADR 0010: Server-side sessions

- **Status:** accepted. The session lifetime is superseded by [ADR 0018](0018-sessions-last-seven-days.md).
- **Date:** 2026-11-30

## Context

A password reset must end the user's sessions ([UC-A6](../architecture/use-cases/uc-a6-reset-password.md)). The web client and the mobile app both sign in. A token that the server cannot revoke cannot meet that rule before it expires.

## Decision

- Each sign-in creates a session with a random 256-bit token. The server stores only the SHA-256 hash of the token, in the `sessions` table.
- The web client keeps the token in an httpOnly, Secure, SameSite cookie. The mobile app keeps it in platform secure storage and sends it as a bearer token.
- ~~A session expires 30 days after its last use.~~ Superseded by [ADR 0018](0018-sessions-last-seven-days.md): a session lasts 7 days from sign-in. `POST /logout` deletes it.
- A password reset deletes every session of the user.

## Alternatives considered

- **Signed tokens (JWT) with no server state.** Nothing can revoke one before it expires, unless the server keeps a deny list. That deny list is a session table under another name.

## Consequences

- Each request that needs a session looks up its token hash. The auth middleware (layer 6) calls `Sessions.Lookup` in the application layer.
- Password, Google and passkey sign-in all create sessions the same way.
- The `sessions` table is part of the MVP ([data dictionary](../architecture/data-model/data-dictionary.md#sessions)).
