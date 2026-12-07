# UC-W7. Delete a workflow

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
| Clients | Web |
| Goal | Remove a workflow for good. |
| Preconditions | The user is signed in and owns the workflow. |
| Trigger | The user chooses "Delete" on a workflow. |
| Postconditions | The workflow no longer exists and never runs again. |
| Traces to | [D2](../../requirements/constraints.md#d2) |

## Inputs

```json
{
  "workflow_id": "wf_7",
  "confirmed": true
}
```

## Outputs

NA

## Main flow

1. The user chooses "Delete".
2. The client asks for confirmation.
3. The user confirms.
4. The server deletes the workflow and the state kept by its trigger.
5. The run records of the workflow are kept, as [snapshots](#run-records-after-deletion).

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 3a | The user cancels | Nothing changes. |
| 4a | A run is in progress | It finishes, then the workflow is gone. |

## Run records after deletion

A run record is a **snapshot**: it holds a copy of what it needs, taken when the run happened, instead of pointing to the workflow, its nodes or the services ([UC-X2](uc-x2-run-workflow.md)).

| Kept in the run record | Why |
|---|---|
| The workflow id and name, copied | To show which workflow it was, once the workflow is gone |
| The node ids, service ids and REAction ids of each step, copied | To show what each step did, even if the workflow or the catalogue changes |
| What triggered the run, and the outcome, times and error of each step | The trace itself. The data published by the nodes is not kept ([UC-X2](uc-x2-run-workflow.md)) |

- Deleting a workflow does not touch its run records. A run in progress (4a) still writes its record.
- The record never changes after the run ends.
- The records are deleted with the user's account, and 15 days after the run ends ([UC-W8](uc-w8-run-history.md#retention)).

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-07 | The run records of a deleted workflow are kept, as snapshots that do not depend on the workflow. | Jean-Marc |
| 2026-12-07 | Validated. | Jean-Marc |
| 2026-12-07 | The retention limit is 15 days (UC-W8). | Jean-Marc |
| 2026-12-07 | Run records keep no published data. | Jean-Marc |
