# UC-W6. Enable or disable a workflow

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
| Goal | Start or stop a workflow without deleting it. |
| Preconditions | The user is signed in and owns the workflow. |
| Trigger | The user switches the workflow on or off. |
| Postconditions | The workflow is enabled or disabled. |
| Traces to | [MO3](../../requirements/constraints.md#mo3), [B7](../../requirements/constraints.md#b7) |

## Inputs

```json
{
  "workflow_id": "wf_7",
  "enabled": true
}
```

## Outputs

```json
{
  "workflow_id": "wf_7",
  "enabled": true,
  "watching_since": "2026-12-04T10:15:00Z"
}
```

The server answers the whole workflow, as when it is saved, rather than the shape above ([3.6](../backend/http-api.md#workflows-and-templates)).

## Main flow

1. The user switches the workflow on.
2. The server checks that its status is `complete` ([statuses](uc-w3-save-workflow.md#statuses)), that its services are active, and that none is disabled by an admin.
3. The server enables it. Its trigger starts watching for events **from now**: past events do not start it.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 1a | The user switches the workflow off | Its trigger stops watching. A run in progress finishes. |
| 2a | The status is `draft` or `invalid` | It is not enabled. The missing items and errors are listed. |
| 2b | A service is revoked or disabled | It is not enabled. The notice says which service. |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-07 | Only a workflow with the status `complete` can be enabled; `draft` and `invalid` are refused. | Jean-Marc |
| 2026-12-07 | Validated. | Jean-Marc |
| 2026-12-10 | The answer is the workflow (AREA-309). | Liam |
