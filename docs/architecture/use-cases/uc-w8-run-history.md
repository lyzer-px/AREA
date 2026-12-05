# UC-W8. View a workflow's run history

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-05 |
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
3. The client shows each run with its time, what triggered it, and its outcome: succeeded, failed or stopped.
4. The user can open a run ([UC-W9](uc-w9-view-run.md)).

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 3a | The workflow has never run | The page says so. |

## Open questions

- How long runs are kept.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
