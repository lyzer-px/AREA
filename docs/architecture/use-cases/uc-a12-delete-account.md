# UC-A12. Delete my account

| | |
|---|---|
| **Status** | Validated on 2026-12-07 |
| **Last updated** | 2026-12-07 |
| **Owner** | Jean-Marc |
| **Group** | [Account](README.md#account) |
| **Requirements** | [constraints](../../requirements/constraints.md), [features](../../requirements/features.md) |

## Summary

| Field | Content |
|---|---|
| Actor | User |
| Other actors | External service, Mail server |
| Clients | Web, mobile |
| Goal | Leave AREA, and have my data deleted. |
| Preconditions | The user is signed in. |
| Trigger | The user chooses "Delete my account" in their account settings. |
| Postconditions | The account and everything it owns are deleted. Only the audit entries remain, with the names they copied. |
| Traces to | [D1](../../requirements/constraints.md#d1) |

## Inputs

```json
{
  "confirmation": {
    "method": "password",
    "password": "********"
  }
}
```

## Outputs

```json
{
  "status": "account_deleted",
  "services_revoked": 3,
  "workflows_deleted": 4
}
```

## Main flow

1. The user chooses "Delete my account".
2. The client lists what will be deleted: workflows, templates, connected services, run history, passkeys.
3. The user proves it is them again: with their password, with Google, or with a passkey, whichever the account has.
4. The server revokes the service tokens at each service, where the service allows it, and removes the webhooks it registered, as in [UC-S3](uc-s3-disconnect-service.md).
5. The server deletes the account and everything it owns ([what is deleted](#what-is-deleted)).
6. The server sends a last email to the address: "Your AREA account was deleted".
7. The client signs out and shows the welcome screen.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 3a | The confirmation fails | Nothing is deleted. Failed passwords count towards the [lockout](uc-a3-sign-in-local.md#lockout-rules). |
| 3b | The user cancels | Nothing changes. |
| 4a | A service cannot be reached to revoke a token | The token is deleted anyway, and the email of step 6 tells the user to remove AREA from that service's settings. |
| 5a | The user is the only admin | Refused: another admin must exist first, so the admin area stays reachable. |

## What is deleted

| Data | What happens |
|---|---|
| Account, sessions, email links, passkeys, Google identity, sign-in locks of the username | Deleted |
| Connected services and their tokens | Revoked where possible (step 4), then deleted |
| Workflows, their trigger states and processed events | Deleted. Runs in progress finish without writing their record |
| Templates the user made | Deleted. Workflows other users built from them are not affected |
| Run records and notices | Deleted, including those linked from the audit log ([UC-M5](uc-m5-audit-log.md), 4a) |
| Audit entries about the user | Kept, with the copied usernames ([UC-M5](uc-m5-audit-log.md)) |

The deletion is immediate: there is no waiting period, and it cannot be undone. The username and the email can be used again afterwards. A banned account cannot sign in, so it cannot delete itself: its ban keeps the email from registering again ([UC-M2](uc-m2-disable-ban-user.md#disable-and-ban-rules)).

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-07 | First version, for the data model's deletion rules. Validated. | Jean-Marc |
