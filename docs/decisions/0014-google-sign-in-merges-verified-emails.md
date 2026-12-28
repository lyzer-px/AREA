# ADR 0014: Google sign-in merges accounts when both sides verified the email

- **Status:** accepted. Supersedes [ADR 0011](0011-google-sign-in-without-email-linking.md).
- **Date:** 2026-12-05

## Context

[ADR 0011](0011-google-sign-in-without-email-linking.md) refused every Google sign-in whose email an existing account already used. The user had to sign in with their password first, then link Google by hand. The reason was a takeover: someone can register a local account with an address they do not own, and with a password they know. If Google sign-in then merged by email, the real owner of the address would end up working in an account whose password the attacker knows.

That rule protects the user, but it also blocks the common honest case: a user who registered with a password, confirmed their email, and later clicks "Sign in with Google" with the same address. They get an error and an extra procedure, although they have proven twice that the address is theirs.

The takeover only works when the local account was never confirmed: confirming it requires opening a link sent to the address, which the attacker cannot do. Google, for its part, says in its proof of identity whether it has verified the email (the `email_verified` claim).

The use case is [UC-A4](../architecture/use-cases/uc-a4-sign-in-google.md).

## Decision

- Sign-in uses OpenID Connect with the authorization code flow and PKCE, as in [ADR 0011](0011-google-sign-in-without-email-linking.md).
- A Google identity that is already linked signs its user in.
- A new Google identity whose email no account uses creates a confirmed account, without a password.
- A new Google identity whose email a **confirmed** account uses, with `email_verified` true, is **linked to that account automatically**. AREA then emails the account's address to say that Google sign-in was linked.
- A new Google identity whose email an **unconfirmed** account uses deletes that account, with its password and its confirmation link, then creates an account as above. Nobody ever signed in to an unconfirmed account, so nothing is lost.
- A new Google identity with `email_verified` false is never merged. The user signs in with their password, then links Google by hand ([UC-A9](../architecture/use-cases/uc-a9-link-google.md)).
- A signed-in user can still link Google by hand. Linking is refused when the Google identity already belongs to another account.

## Alternatives considered

- **Refuse, as in [ADR 0011](0011-google-sign-in-without-email-linking.md).** Safe, but it makes honest users follow a manual procedure for the most common case. Rejected because the two verifications below make merging just as safe.
- **Merge on the email alone.** Rejected: an attacker's unconfirmed account with the victim's email would be merged, which is the takeover ADR 0011 describes.
- **Merge after asking for the account's password.** Safe, but it brings back the manual step for users who forgot their password, which is often why they choose Google.

## Consequences

- An account can be reached through Google only once its email has been proven twice: by the confirmation link, and by Google.
- An unconfirmed account can be taken over by whoever proves the address with Google. This is intended: that person owns the address.
- The linking email warns the owner of a link they did not expect.
- A Google identity stays unique: it belongs to at most one account.
- Remaining risk: whoever controls the Google account can reach the AREA account. This is already true for accounts created with Google. For addresses on a company domain, the domain's administrator can recreate an address and so reach the account; we accept this risk.
