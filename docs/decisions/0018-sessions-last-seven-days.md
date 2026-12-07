# ADR 0018: Sessions last 7 days from sign-in

- **Status:** proposed, to be reviewed by the team. Supersedes the session lifetime of [ADR 0010](0010-server-side-sessions.md); the rest of ADR 0010 stands.
- **Date:** 2026-12-07

## Context

[ADR 0010](0010-server-side-sessions.md) made sessions expire 30 days after their last use: each request extended the session. [UC-A3](../architecture/use-cases/uc-a3-sign-in-local.md#session-rules) was validated later with a different rule, after comparing with n8n, whose sessions last 7 days by default.

A session that extends itself with each use never ends for an active user. A stolen token then stays valid as long as someone uses it.

## Decision

- A session lasts **7 days from sign-in**, on web and mobile.
- Activity does not extend it. After 7 days, the user signs in again.
- Signing out, a password change, and an admin disabling or banning the account end it earlier, as in [UC-A3](../architecture/use-cases/uc-a3-sign-in-local.md#session-rules).
- Everything else in [ADR 0010](0010-server-side-sessions.md) is unchanged: random 256-bit tokens, stored as SHA-256 hashes, an httpOnly cookie on the web and secure storage on mobile.

## Alternatives considered

- **30 days after last use, as in ADR 0010.** Comfortable, but an active session never expires. Rejected.
- **A short session with a refresh token.** Safer, but adds a second token and its renewal to both clients, for little gain with server-side sessions that can be ended at once. Rejected.

## Consequences

- `SESSIONS` needs no `last_used_at`: `expires_at` is set once, at sign-in ([data dictionary](../architecture/data-model/data-dictionary.md#sessions)).
- A session check is one lookup, with no write.
- Users sign in once a week on each device.
