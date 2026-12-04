# UC-A4. Sign in with Google

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-04 |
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

## Data changes

```json
{
  "created": {
    "session": {
      "id": "ses_91",
      "account_id": "u_42",
      "token_hash": "(sha256)",
      "created_at": "2026-12-04T10:15:00Z",
      "expires_at": "2026-12-11T10:15:00Z"
    }
  },
  "updated": {
    "account": {
      "id": "u_42",
      "last_sign_in_at": "2026-12-04T10:15:00Z"
    }
  }
}
```

First sign-in with this Google account (alternative 6a):

```json
{
  "created": {
    "account": {
      "id": "u_57",
      "username": "jm.google",
      "email": "jm@example.com",
      "password_hash": null,
      "status": "confirmed",
      "role": "user",
      "created_at": "2026-12-04T10:15:00Z"
    },
    "external_identity": {
      "account_id": "u_57",
      "provider": "google",
      "subject": "109876543210",
      "email": "jm@example.com"
    },
    "session": {
      "id": "ses_91",
      "account_id": "u_57",
      "token_hash": "(sha256)",
      "created_at": "2026-12-04T10:15:00Z",
      "expires_at": "2026-12-11T10:15:00Z"
    }
  }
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
| 6a | No account is linked to this Google identity | The server creates an account linked to it, already confirmed because Google has verified the email, and opens a session. |
| 6b | No account is linked, but a local account uses the same email | The accounts are not merged automatically. The visitor is asked to sign in with their password and link Google from there ([UC-A9](uc-a9-link-google.md)). |
| 7a | The account is disabled or banned | No session is opened, as in [UC-A3](uc-a3-sign-in-local.md). |

## Open questions

- Alternative 6b: refuse and ask to link, as written, or merge the accounts automatically because Google verified the email.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
