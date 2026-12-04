# UC-X2. Run a workflow

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-04 |
| **Owner** | Jean-Marc |
| **Group** | [System](README.md#system) |
| **Requirements** | [constraints](../../requirements/constraints.md), [features](../../requirements/features.md) |

## Summary

| Field | Content |
|---|---|
| Actor | Clock, External service |
| Other actors | The services of the reactions |
| Clients | Server |
| Goal | Do what the workflow says, and record what happened. |
| Preconditions | The trigger fired ([UC-X1](uc-x1-detect-action.md)), and the workflow is enabled. |
| Trigger | A hook starts a run. |
| Postconditions | The run is recorded with every node's outcome. The user can read it ([UC-W8](uc-w8-run-history.md), [UC-W9](uc-w9-view-run.md)). |
| Traces to | B9, B11, D4 |

## Main flow

1. The engine creates a run record.
2. It checks access to every service the workflow uses, refreshing tokens where needed ([UC-X3](uc-x3-refresh-token.md)).
3. For each node in order, it replaces the key paths with values from earlier nodes, performs the REAction, and records the outcome and the published data.
4. At the condition, it evaluates it and follows one branch.
5. When the last node of the path is done, it marks the run **succeeded**.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 2a | Access to a service was revoked | The run is **stopped** before any reaction runs ([UC-X4](uc-x4-mark-revoked.md)). |
| 2b | A token refresh fails for a temporary reason | The run fails with a warning, and is not retried. |
| 3a | A reaction fails | The run is marked **failed**. The next nodes do not run. The user is told ([UC-W10](uc-w10-failures-warnings.md)). |
| 3b | A value is missing for a key path | Handled according to the documented model (see [UC-W2](uc-w2-map-data.md)). |

## Open questions

- Whether two runs of the same workflow may overlap.
- Whether failed runs are ever retried.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
