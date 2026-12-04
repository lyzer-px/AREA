# UC-M2. Disable or ban a user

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
| Clients | Web |
| Goal | Stop a user from using AREA. |
| Preconditions | The admin is signed in with the admin role. |
| Trigger | The admin chooses "Disable" or "Ban" on a user. |
| Postconditions | The user cannot sign in, and none of their workflows runs. |
| Traces to | [X12](../../requirements/constraints.md#x12), [X14](../../requirements/constraints.md#x14) |

## Inputs

```json
{
  "user_id": "u_42",
  "action": "ban",
  "reason": "Spam through Discord reactions"
}
```

## Outputs

```json
{
  "user": {
    "id": "u_42",
    "state": "banned"
  },
  "sessions_ended": 2,
  "workflows_stopped": 3,
  "audit_entry_id": "aud_88"
}
```

## Data changes

```json
{
  "updated": {
    "account": {
      "id": "u_42",
      "status": "banned",
      "status_reason": "Spam through Discord reactions",
      "status_changed_at": "2026-12-04T10:15:00Z"
    }
  },
  "deleted": {
    "session": {
      "account_id": "u_42",
      "note": "every session of the account"
    }
  },
  "created": {
    "audit_entry": {
      "id": "aud_88",
      "admin_id": "u_1",
      "action": "ban_user",
      "target_account_id": "u_42",
      "reason": "Spam through Discord reactions",
      "at": "2026-12-04T10:15:00Z"
    }
  }
}
```

## Main flow

1. The admin opens a user ([UC-M1](uc-m1-inspect-users.md)).
2. They choose "Disable" or "Ban", and give a reason.
3. They confirm.
4. The server changes the account state, ends every session of the user at once, and stops their workflows from triggering.
5. The action is recorded in the audit log.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 2a | The admin targets their own account | Refused. |
| 2b | The admin re-enables a disabled user | The user can sign in again, and their workflows trigger again from now. The action is recorded. |

## Open questions

- The difference between disabling and banning: for example, whether a ban can be lifted, and whether a banned email can register again.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
