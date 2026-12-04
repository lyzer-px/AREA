# UC-W4. Edit a workflow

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
| Goal | Change an existing workflow. |
| Preconditions | The user is signed in and owns the workflow. |
| Trigger | The user opens a workflow from their list. |
| Postconditions | The new version is stored. The run history is kept. |
| Traces to | B10, D2 |

## Main flow

1. The user opens the workflow from their list ([UC-W5](uc-w5-list-workflows.md)).
2. The builder shows it.
3. The user changes it, as in [UC-W1](uc-w1-create-workflow.md) and [UC-W2](uc-w2-map-data.md).
4. They save it ([UC-W3](uc-w3-save-workflow.md)).

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 4a | A run is in progress | It finishes with the version it started with. The next run uses the new version. |
| 4b | The trigger was changed | The state kept by the old trigger is dropped. The new trigger only reacts to events from now on. |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
