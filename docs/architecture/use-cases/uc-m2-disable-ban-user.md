# UC-M2. Disable or ban a user

| | |
|---|---|
| **Status** | Validated on 2026-12-07 |
| **Last updated** | 2026-12-07 |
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

## Main flow

1. The admin opens a user ([UC-M1](uc-m1-inspect-users.md)).
2. They choose "Disable" or "Ban", and give a reason.
3. They confirm.
4. The server changes the account state, ends every session of the user at once, and stops their workflows from triggering. A ban also removes the user's connected services, revoking the tokens where the service allows it, as in [UC-S3](uc-s3-disconnect-service.md).
5. The action is recorded in the audit log.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 2a | The admin targets their own account | Refused. |
| 2b | The admin re-enables a disabled user | The user can sign in again, and their workflows trigger again from now. The action is recorded. |
| 2c | The admin lifts a ban, for example after a mistake | The user can sign in and register again. Their services must be reconnected ([UC-S2](uc-s2-connect-service.md)), then the user turns their workflows back on ([UC-W6](uc-w6-enable-disable-workflow.md)). The action is recorded. |

## Disable and ban rules

| | **Disable** | **Ban** |
|---|---|---|
| Meaning | "Pause this account" | "This person is not welcome" |
| Typical reasons | A suspicious account under review, a compromised account, the user's own request, a workflow flooding a service | Spam, abuse through the reactions (for example mass Discord messages), breaking the rules |
| Meant to be | Temporary | Permanent |
| Can be undone | Yes, by any admin, at any time (2b) | Only by an admin, deliberately, in case of a mistake (2c) |
| The user's data | Kept as is: workflows, templates, connected services | Workflows stopped, and connected services removed (tokens revoked), so AREA no longer holds access to their accounts |
| Registering again | Not relevant: the account still exists | Blocked for that email and that Google identity ([UC-A1](uc-a1-register.md), [UC-A4](uc-a4-sign-in-google.md)) |
| What the user sees at sign-in | "This account is not available" | The same message, so the screen does not reveal the reason |
| After undoing | Workflows trigger again from now (2b) | Services must be reconnected, then workflows turned back on by the user (2c) |

The subject only requires disabling ([X12](../../requirements/constraints.md#x12)). Banning is an addition, for abuse.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-07 | Validated. Disable and ban rules: a disable is a reversible pause; a ban removes the connected services and blocks registering again, and only an admin can lift it. | Jean-Marc |
