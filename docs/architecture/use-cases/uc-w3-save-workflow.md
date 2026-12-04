# UC-W3. Save a workflow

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
| Goal | Keep the workflow, ready to be enabled if it is complete. |
| Preconditions | The user is editing a workflow in the builder, and it has a trigger. |
| Trigger | The user chooses "Save". |
| Postconditions | The workflow is stored, as complete or as a draft. |
| Traces to | B10, D2 |

## Main flow

1. The user chooses "Save".
2. The server checks the structure: one trigger, a linear chain, at most one condition with two branches that end the workflow.
3. The server checks each key path: it must name a key published by an earlier node on the same path.
4. The server checks that every required field is filled and every service used is connected.
5. The server stores the workflow as **complete**, and returns it.
6. The user can enable it ([UC-W6](uc-w6-enable-disable-workflow.md)).

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 2a | The structure is invalid | The save is rejected and nothing is stored. The error names the node. |
| 3a | A key path names an unknown key, for example `{{ gmail.subjet }}` | The save is rejected and nothing is stored. The error names the node, the field and the key. |
| 4a | A required field is empty, or a service is not connected | The workflow is stored as a **draft**, which cannot be enabled. The missing fields and services are listed. |
| 4b | The workflow was enabled, and the change makes it a draft | It is stored as a draft and disabled, and the user is told. |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
