# UC-A6. Reset a forgotten password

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
| Other actors | Mail server |
| Clients | Web, mobile (request); web (new password) |
| Goal | Choose a new password when the old one is forgotten. |
| Preconditions | The visitor has a local account. |
| Trigger | The visitor chooses "Forgot password", or an admin sends a reset email ([UC-M4](uc-m4-send-account-email.md)). |
| Postconditions | The password is changed, and every previous session is closed. |
| Traces to | [B4](../../requirements/constraints.md#b4) |

## Inputs

Request (steps 1 to 4):

```json
{
  "email": "jm@example.com"
}
```

New password (steps 5 to 7):

```json
{
  "token": "7d0b2a...",
  "new_password": "********"
}
```

## Outputs

After the request (the same whether or not an account matched):

```json
{
  "status": "reset_email_sent"
}
```

After the new password:

```json
{
  "status": "password_changed",
  "sessions_closed": 2
}
```

## Data changes

After the request (steps 1 to 4):

```json
{
  "created": {
    "reset_token": {
      "account_id": "u_42",
      "token_hash": "(sha256)",
      "expires_at": "2026-12-04T10:45:00Z"
    }
  }
}
```

After the new password (steps 5 to 7):

```json
{
  "updated": {
    "account": {
      "id": "u_42",
      "password_hash": "(argon2id)",
      "password_changed_at": "2026-12-04T10:15:00Z"
    }
  },
  "deleted": {
    "reset_token": {
      "account_id": "u_42"
    },
    "session": {
      "account_id": "u_42",
      "note": "every session of the account"
    }
  }
}
```

No account uses this email (alternative 3a):

NA

## Main flow

1. The visitor chooses "Forgot password".
2. They enter their email address.
3. If a confirmed account uses it, the server sends a single-use reset link.
4. The client shows the same message whether or not an account matched.
5. The visitor opens the link, which opens the web client.
6. They choose a new password.
7. The server checks the token, sets the new password, invalidates the token, and ends every open session of the account.
8. The visitor can sign in with the new password ([UC-A3](uc-a3-sign-in-local.md)).

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 3a | No account uses this email | No email is sent. Step 4 shows the same message. |
| 3b | The account only signs in with Google | Open question, see below. |
| 7a | The token has expired or was already used | The reset is refused, and the visitor can start again from step 1. |
| 7b | The new password breaks the [password rules](uc-a1-register.md#password-rules) | The form says which rule. The token stays valid until it expires. |

## Open questions

- How long a reset link stays valid.
- Alternative 3b: send nothing, send an email saying to use Google, or let the user add a password this way.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-04 | The new password follows the password rules of UC-A1. | Jean-Marc |
