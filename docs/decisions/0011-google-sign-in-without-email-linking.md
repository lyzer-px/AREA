# ADR 0011: Google sign-in without linking by email

- **Status:** superseded by [ADR 0014](0014-google-sign-in-merges-verified-emails.md), on 2026-12-05
- **Date:** 2026-11-30

## Context

An account made with a password is not confirmed until its email address is. Someone can therefore register an address they do not own. If Google sign-in linked accounts by email, the owner of that address would later sign in with Google into the attacker's account, and the attacker's password would still open it.

## Decision

- Sign-in uses OpenID Connect with the authorization code flow and PKCE. `GET /auth/google` starts it, and `GET /auth/google/callback` completes it.
- A Google subject that is already linked signs its user in.
- A new Google subject whose email no account uses creates a confirmed account, without a password hash.
- A new Google subject whose email an existing account uses is refused. The user signs in with the password, then links Google.
- A signed-in user links Google with `GET /auth/google?link=true`. Linking is refused when the subject already belongs to another account.

## Alternatives considered

- **Link by email automatically.** Rejected for the takeover reason above.

## Consequences

- The `oidc_identities` table holds one row for each linked subject. The subject is unique.
- The refusal message names the next step: sign in with the password, then link Google.
