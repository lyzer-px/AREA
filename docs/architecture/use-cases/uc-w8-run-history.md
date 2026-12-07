# UC-W8. View a workflow's run history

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
| Goal | See what a workflow did. |
| Preconditions | The user is signed in and owns the workflow. |
| Trigger | The user opens a workflow's history. |
| Postconditions | Nothing changes. |
| Traces to | [D4](../../requirements/constraints.md#d4), [MO3](../../requirements/constraints.md#mo3) |

## Inputs

```json
{
  "workflow_id": "wf_7",
  "page": 1
}
```

## Outputs

```json
{
  "runs": [
    {
      "id": "run_301",
      "started_at": "2026-12-04T10:15:00Z",
      "triggered_by": "Issue #12 opened",
      "outcome": "failed"
    },
    {
      "id": "run_297",
      "started_at": "2026-12-03T16:40:00Z",
      "triggered_by": "Issue #11 opened",
      "outcome": "succeeded"
    }
  ],
  "next_page": 2
}
```

## Main flow

1. The user opens the history of a workflow.
2. The client asks the server for its runs, most recent first, a page at a time.
3. The client shows each run with its time, what triggered it, and its outcome: succeeded, partial, failed or stopped.
4. The user can open a run ([UC-W9](uc-w9-view-run.md)).

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 3a | The workflow has never run | The page says so. |

## Retention

| Rule | Value |
|---|---|
| How long a run record is kept | **15 days** after the run ends |
| Removal | The server deletes the expired records once a day. They disappear from the history |
| Deleted workflows | Their run records follow the same rule ([UC-W7](uc-w7-delete-workflow.md#run-records-after-deletion)) |
| Deleted accounts | All their run records are deleted with the account |
| Linked from the audit log | Kept as long as the audit entry, as evidence for the admin action ([UC-M5](uc-m5-audit-log.md)), unless the account is deleted |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-07 | Validated. Run records are kept 15 days after the run ends. Runs can also be partial. | Jean-Marc |
| 2026-12-07 | Run records linked from an audit entry are kept past 15 days (UC-M5). | Jean-Marc |
