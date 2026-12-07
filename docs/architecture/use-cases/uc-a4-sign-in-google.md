# UC-A4. Sign in with Google

| | |
|---|---|
| **Status** | Validated on 2026-12-05 |
| **Last updated** | 2026-12-07 |
| **Owner** | Jean-Marc |
| **Group** | [Account](README.md#account) |
| **Requirements** | [constraints](../../requirements/constraints.md), [features](../../requirements/features.md) |

## Summary

| Field | Content |
|---|---|
| Actor | Visitor |
| Other actors | Identity provider (Google) |
| Clients | Web, mobile |
| Goal | Open a session without a local password, with a Google account (single sign-on). |
| Preconditions | The visitor has a Google account. |
| Trigger | The visitor chooses "Sign in with Google". |
| Postconditions | A session is open. AREA never saw the Google password. |
| Traces to | [B5](../../requirements/constraints.md#b5), [MO5](../../requirements/constraints.md#mo5), [D1](../../requirements/constraints.md#d1) |

## Inputs

From the identity provider, after the visitor accepts:

```json
{
  "code": "4/0AeaYSH...",
  "state": "f3a9c1..."
}
```

## Outputs

```json
{
  "session": {
    "token": "eyJhbGciOi...",
    "expires_at": "2026-12-11T10:15:00Z"
  },
  "user": {
    "id": "u_42",
    "username": "jmk",
    "role": "user",
    "language": "fr"
  },
  "account_created": false
}
```

## Main flow

1. The visitor chooses "Sign in with Google".
2. AREA sends them to Google. On mobile, this opens the browser and then returns to the app.
3. The visitor signs in to Google, and accepts to share their identity with AREA.
4. Google sends them back to AREA with a signed proof of identity (OpenID Connect).
5. The server checks the proof: its signature, its audience, and that it answers this sign-in request.
6. The server finds the account linked to this Google identity.
7. The server opens a session and returns its token, as in [UC-A3](uc-a3-sign-in-local.md).

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 3a | The visitor cancels at Google | They come back to the sign-in screen. Nothing changes. |
| 5a | The proof is invalid or expired | No session is opened. |
| 6a | No account is linked to this Google identity | The server creates an account linked to it, already confirmed because Google has verified the email, and opens a session. The account has no password. Its username is made from the part of the email before the `@`, without the characters the [username rules](uc-a1-register.md#username-rules) do not allow and anything after a `+`, cut to 30 characters, with a number added if it is taken (for example `jmk` or `jmk2`; `jean.marc+area@gmail.com` gives `jean.marc`). |
| 6b | No account is linked, a **confirmed** local account uses the same email, and Google says the email is verified | The server links the Google identity to that account automatically, and opens a session. It emails the account's address: "Google sign-in was linked to your account". See [merging by email](#merging-by-email). |
| 6c | No account is linked, and an **unconfirmed** local account uses the same email | The unconfirmed account is deleted, with its password and its confirmation link, then the server continues as in 6a. Nobody ever signed in to it, so nothing is lost. |
| 6d | No account is linked, a local account uses the same email, and Google says the email is **not** verified | Nothing is merged. The visitor is asked to sign in with their password and link Google from there ([UC-A9](uc-a9-link-google.md)). |
| 6e | No account is linked, and a **banned** account uses the same email | Nothing is created or linked. The visitor sees the same message as in 7a ([UC-M2](uc-m2-disable-ban-user.md#disable-and-ban-rules)). |
| 7a | The account is disabled or banned | No session is opened, as in [UC-A3](uc-a3-sign-in-local.md). |

## Merging by email

A Google sign-in is merged into an existing account only when **both sides have proven they own the email**:

- the local account is **confirmed**: its owner opened the link sent to that address ([UC-A2](uc-a2-confirm-account.md));
- Google's proof of identity says the email is **verified** (its `email_verified` field).

Both conditions block the attack that [ADR 0011](../../decisions/0011-google-sign-in-without-email-linking.md) was written against:

1. An attacker registers a local account with the victim's email, and a password they know. They cannot confirm it, because the link goes to the victim.
2. Later, the victim signs in with Google.
3. If the accounts were merged, the victim would work in an account whose password the attacker knows.

With the rules above, step 3 cannot happen: the attacker's account is unconfirmed, so it is deleted (6c) rather than merged. The email sent in 6b also warns the owner if a link happens that they did not expect.

This reverses the "refuse" rule of [ADR 0011](../../decisions/0011-google-sign-in-without-email-linking.md). The decision is recorded in [ADR 0014](../../decisions/0014-google-sign-in-merges-verified-emails.md), which supersedes it.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-05 | Validated. A Google sign-in is merged by email into a confirmed account when Google verified the email; an unconfirmed account with that email is replaced. | Jean-Marc |
| 2026-12-05 | Links to ADR 0014, which records the merging rule. | Jean-Marc |
| 2026-12-05 | An account created with Google gets a username made from its email, and no password. | Jean-Marc |
| 2026-12-07 | A new Google identity whose email belongs to a banned account creates nothing (6e). | Jean-Marc |
| 2026-12-07 | The generated username follows the username rules of UC-A1. | Jean-Marc |
