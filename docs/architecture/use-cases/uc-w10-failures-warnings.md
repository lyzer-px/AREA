# UC-W10. See failures and warnings

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-04 |
| **Owner** | Jean-Marc |
| **Group** | [Workflows](README.md#workflows) |
| **Requirements** | [constraints](../../requirements/constraints.md), [features](../../requirements/features.md) |

## Summary

| Field | Content |
|---|---|
| Actor | User |
| Other actors | Clock (the runs happen without the user) |
| Clients | Web, mobile |
| Goal | Know when a workflow failed or needs attention, without watching it. |
| Preconditions | The user owns workflows. |
| Trigger | A run fails or is stopped, or a service is revoked. |
| Postconditions | No email is sent for failures: they are shown in the app only. |
| Traces to | [D4](../../requirements/constraints.md#d4) |

## Inputs

From the system, when a run fails:

```json
{
  "kind": "run_failed",
  "run_id": "run_301"
}
```

From the user, when a notice is opened or dismissed:

```json
{
  "notice_id": "n_5"
}
```

## Outputs

Notices shown to the user:

```json
{
  "notices": [
    {
      "id": "n_5",
      "kind": "run_failed",
      "workflow": {
        "id": "wf_7",
        "name": "Bug issues to Discord"
      },
      "run_id": "run_301",
      "at": "2026-12-04T10:15:00Z",
      "seen": false
    },
    {
      "id": "n_6",
      "kind": "reconnect",
      "service": "spotify",
      "at": "2026-12-04T07:00:00Z",
      "seen": false
    }
  ]
}
```

## Data changes

When a run fails (steps 1 to 3):

```json
{
  "created": {
    "notice": {
      "id": "n_5",
      "account_id": "u_42",
      "kind": "run_failed",
      "workflow_id": "wf_7",
      "run_id": "run_301",
      "created_at": "2026-12-04T10:15:00Z",
      "seen_at": null
    }
  }
}
```

When the user opens or dismisses it (step 5):

```json
{
  "updated": {
    "notice": {
      "id": "n_5",
      "seen_at": "2026-12-04T10:15:00Z"
    }
  }
}
```

## Main flow

1. A run fails or is stopped, or access to a service is revoked.
2. If the app is open, a notice appears at once.
3. Otherwise, the notices not yet seen are shown at the next sign-in.
4. The user opens a notice, which leads to the run ([UC-W9](uc-w9-view-run.md)) or to the reconnect action ([UC-S4](uc-s4-reconnect-service.md)).
5. The notice is marked as seen.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 4a | The user dismisses the notice | It is marked as seen, and the run stays in the history. |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
