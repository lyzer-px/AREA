# UC-M4. Send a user an account email

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-04 |
| **Owner** | Jean-Marc |
| **Group** | [Administration](README.md#administration) |
| **Requirements** | [constraints](../../requirements/constraints.md), [features](../../requirements/features.md) |

## Summary

| Field | Content |
|---|---|
| Actor | Admin |
| Other actors | Mail server |
| Clients | Web |
| Goal | Help a user who lost access to their account. |
| Preconditions | The admin is signed in with the admin role. |
| Trigger | The admin chooses to send an email to a user. |
| Postconditions | The admin never sees or sets the password. |
| Traces to | [ENG-ADMIN](../../requirements/features.md#eng-admin), [X14](../../requirements/constraints.md#x14) |

## Inputs

```json
{
  "user_id": "u_42",
  "email": "password_reset"
}
```

## Outputs

```json
{
  "sent": true,
  "audit_entry_id": "aud_90"
}
```

## Data changes

```json
{
  "created": {
    "reset_token": {
      "account_id": "u_42",
      "token_hash": "(sha256)",
      "expires_at": "2026-12-04T10:45:00Z"
    },
    "audit_entry": {
      "id": "aud_90",
      "admin_id": "u_1",
      "action": "send_password_reset",
      "target_account_id": "u_42",
      "at": "2026-12-04T10:15:00Z"
    }
  }
}
```

Username email:

```json
{
  "created": {
    "audit_entry": {
      "id": "aud_91",
      "admin_id": "u_1",
      "action": "send_username",
      "target_account_id": "u_42",
      "at": "2026-12-04T10:15:00Z"
    }
  }
}
```

## Main flow

1. The admin opens a user ([UC-M1](uc-m1-inspect-users.md)).
2. They choose to send a password reset email, or an email with the username.
3. They confirm.
4. The server sends the email to the user's address. A reset email continues as [UC-A6](uc-a6-reset-password.md), from step 5.
5. The action is recorded in the audit log.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 4a | The email cannot be sent | The admin sees the error. The attempt is recorded. |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
