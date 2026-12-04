# UC-W7. Delete a workflow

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

## Data changes

```json
{
  "deleted": {
    "workflow": {
      "id": "wf_7"
    },
    "hook_state": {
      "workflow_id": "wf_7"
    },
    "runs": "open question: deleted too, or kept"
  }
}
```

## Main flow

1. The user chooses "Delete".
2. The client asks for confirmation.
3. The user confirms.
4. The server deletes the workflow and the state kept by its trigger.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 3a | The user cancels | Nothing changes. |
| 4a | A run is in progress | It finishes, then the workflow is gone. |

## Open questions

- Whether the run history of a deleted workflow is deleted too, or kept for the admin audit links.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
