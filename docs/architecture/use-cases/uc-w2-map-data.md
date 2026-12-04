# UC-W2. Map data between nodes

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
| Goal | Use a value from an earlier node in a reaction, such as the subject of the email that triggered the workflow. |
| Preconditions | The user is editing a workflow in the builder. |
| Trigger | The user wants to insert a value in a field. |
| Postconditions | The field holds a key path that the save checks, and the run replaces. |
| Traces to | B11, B12 |

## Main flow

1. The user focuses a field of a node.
2. They open the list of available data.
3. The builder lists the keys published by the trigger and by the earlier nodes on the same path, with their type and an example.
4. The user picks one.
5. The builder inserts a key path, such as `{{ gmail.subject }}`.
6. When the workflow runs, the key path is replaced by the value as data. It is never evaluated as code.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 3a | No earlier node publishes anything | The list is empty. |
| 4a | The user types a key path by hand | It is checked when the workflow is saved ([UC-W3](uc-w3-save-workflow.md)). |
| 6a | The value is missing when the workflow runs | Handled the same way every time, according to a documented model. Open question, see below. |

## Open questions

- What happens when a value is missing at run time: empty text, a default, or a failed run.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
