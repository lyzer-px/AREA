# UC-W9. View one run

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
| Clients | Web, mobile |
| Goal | Understand what happened in one run, step by step. |
| Preconditions | The user is signed in and owns the workflow. |
| Trigger | The user opens a run from the history or from a notice. |
| Postconditions | Nothing changes. Opening a failed or stopped run marks its notice as seen ([UC-W10](uc-w10-failures-warnings.md)). |
| Traces to | [D4](../../requirements/constraints.md#d4), [MO3](../../requirements/constraints.md#mo3) |

## Inputs

```json
{
  "run_id": "run_301"
}
```

## Outputs

```json
{
  "run": {
    "id": "run_301",
    "workflow_id": "wf_7",
    "outcome": "failed",
    "started_at": "2026-12-04T10:15:00Z",
    "finished_at": "2026-12-04T10:15:02Z",
    "steps": [
      {
        "node": "issue",
        "outcome": "succeeded",
        "published": {
          "title": "Login fails",
          "labels": [
            "bug"
          ],
          "url": "https://github.com/area-team/area/issues/12"
        }
      },
      {
        "node": "notify",
        "outcome": "failed",
        "error": "Discord refused the message: missing access to the channel"
      },
      {
        "node": "is_bug",
        "outcome": "not_run"
      },
      {
        "node": "mail",
        "outcome": "not_run"
      }
    ]
  }
}
```

## Data changes

```json
{
  "updated": {
    "notice": {
      "id": "n_5",
      "seen_at": "2026-12-04T10:15:00Z",
      "note": "only if the run had a notice"
    }
  }
}
```

## Main flow

1. The user opens a run.
2. The client shows each node in order: whether it ran, its outcome, the data it published, and the error if it failed.
3. For the condition, it shows which branch was followed.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 2a | The run is in progress | The view updates live as each node finishes. |
| 2b | The run was stopped | The view says why, for example a revoked service, and links to the reconnect action ([UC-S4](uc-s4-reconnect-service.md)). |

## Open questions

- Whether published data that may be sensitive, such as an email body, is shown in full.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
