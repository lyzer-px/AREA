# UC-W9. View one run

| | |
|---|---|
| **Status** | Validated on 2026-12-07 |
| **Last updated** | 2026-12-07 |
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
    "workflow_name": "Bug issues to Discord",
    "triggered_by": "Issue #12 opened",
    "outcome": "failed",
    "started_at": "2026-12-04T10:15:00Z",
    "finished_at": "2026-12-04T10:15:02Z",
    "steps": [
      {
        "node": "issue",
        "service": "github",
        "action": "new_issue",
        "outcome": "succeeded",
        "started_at": "2026-12-04T10:15:00Z",
        "finished_at": "2026-12-04T10:15:01Z"
      },
      {
        "node": "notify",
        "service": "discord",
        "reaction": "send_message",
        "outcome": "failed",
        "started_at": "2026-12-04T10:15:01Z",
        "finished_at": "2026-12-04T10:15:02Z",
        "error": "Discord refused the message: missing access to the channel"
      },
      {
        "node": "is_bug",
        "type": "condition",
        "outcome": "not_run"
      },
      {
        "node": "mail",
        "service": "gmail",
        "reaction": "send_email",
        "outcome": "not_run"
      }
    ]
  }
}
```

## Main flow

1. The user opens a run.
2. The client shows each node in order: its service and Action or REAction, whether it ran, its outcome, its times, and the error if it failed. The data published by the nodes is **not** shown, and not kept in the run record ([UC-X2](uc-x2-run-workflow.md)).
3. For the condition, it shows which branch was followed.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 2a | The run is in progress | The view updates live as each node finishes. |
| 2b | The run was stopped | The view says why, for example a revoked service, and links to the reconnect action ([UC-S4](uc-s4-reconnect-service.md)). |
| 2c | The run is partial | The failed nodes are marked, and the view shows that the run went on after them ([UC-W1](uc-w1-create-workflow.md#node-settings)). |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-07 | Validated. Published data is not shown: only what triggered the run, and each step's outcome, times and error. | Jean-Marc |
