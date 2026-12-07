# UC-M1. Inspect users and their workflows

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
| Goal | Understand a user's situation, for support or moderation. |
| Preconditions | The admin is signed in with the admin role. |
| Trigger | The admin opens the admin area. |
| Postconditions | Nothing changes. Delegated tokens are never shown, even to an admin. |
| Traces to | [X11](../../requirements/constraints.md#x11), [X13](../../requirements/constraints.md#x13) |

## Inputs

Search:

```json
{
  "search": "jmk"
}
```

Open a user:

```json
{
  "user_id": "u_42"
}
```

## Outputs

No token is ever included:

```json
{
  "user": {
    "id": "u_42",
    "username": "jmk",
    "email": "jm@example.com",
    "role": "user",
    "state": "enabled",
    "confirmed": true,
    "identities": [
      "local",
      "google"
    ],
    "services": [
      {
        "name": "github",
        "status": "active"
      },
      {
        "name": "spotify",
        "status": "revoked"
      }
    ],
    "workflows": [
      {
        "id": "wf_7",
        "name": "Bug issues to Discord",
        "enabled": true,
        "last_run_outcome": "failed"
      }
    ]
  }
}
```

## Main flow

1. The admin opens the admin area.
2. They search the users by username or email.
3. They open a user, and see their account state, linked identities, connected services with their status, and workflows with their runs.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 1a | A user without the admin role opens the admin area | They are refused. |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-07 | Validated. | Jean-Marc |
