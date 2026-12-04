# UC-A3. Sign in with a username and a password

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
| Clients | Web, mobile |
| Goal | Open a session on a local account. |
| Preconditions | The visitor has a local account. |
| Trigger | The visitor submits the sign-in form. |
| Postconditions | A session is open. Its token authenticates every request of the client. |
| Traces to | [B4](../../requirements/constraints.md#b4), [MO5](../../requirements/constraints.md#mo5), [X12](../../requirements/constraints.md#x12) |

## Inputs

```json
{
  "username": "jmk",
  "password": "********"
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
  }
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

Wrong password, too many attempts (alternatives 2a, 2b):

```json
{
  "updated": {
    "sign_in_throttle": {
      "key": "jmk",
      "failures": 5,
      "blocked_until": "2026-12-04T10:20:00Z"
    }
  }
}
```

## Main flow

1. The visitor enters their username and password.
2. The server finds the account and checks the password.
3. The server checks that the account is confirmed, enabled and not banned.
4. The server opens a session and returns its token.
5. The client keeps the token and shows the user's workflows ([UC-W5](uc-w5-list-workflows.md)).

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 2a | The username is unknown, or the password is wrong | The same message for both: "Wrong username or password". No session is opened. |
| 2b | Too many failed attempts | Further attempts for that account or address are slowed down for a while. |
| 3a | The account is not confirmed | No session is opened. The message offers a new confirmation email ([UC-A2](uc-a2-confirm-account.md)). |
| 3b | The account is disabled or banned | No session is opened, and the message says the account is not available. |

## Open questions

- How long a session lasts, and whether it is extended while the user is active.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
