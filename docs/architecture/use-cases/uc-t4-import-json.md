# UC-T4. Import a workflow from JSON

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-04 |
| **Owner** | Jean-Marc |
| **Group** | [Templates](README.md#templates) |
| **Requirements** | [constraints](../../requirements/constraints.md), [features](../../requirements/features.md) |

## Summary

| Field | Content |
|---|---|
| Actor | User |
| Clients | Web |
| Goal | Create a workflow from JSON someone shared. |
| Preconditions | The user is signed in. |
| Trigger | The user chooses "Import" and pastes JSON. |
| Postconditions | Either a new workflow exists, or nothing was created: the import is all or nothing. |
| Traces to | X16, X17, X18 |

## Main flow

1. The user chooses "Import" and pastes JSON.
2. The server checks that it is valid JSON in a supported version of the format.
3. The server checks the workflow as a save would ([UC-W3](uc-w3-save-workflow.md)), and that it was not tampered with.
4. The server checks that every service it names is connected.
5. The server creates the workflow, bound to the user's own subscriptions, and disabled.
6. The builder opens it.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 2a | Not JSON, or not the format | Rejected with the reason. Nothing is created. |
| 2b | An older version of the format | Handled according to the documented version policy. |
| 3a | Invalid structure, or tampered content | Rejected with the reason. Nothing is created. |
| 4a | A service is not connected | The missing services are named. Nothing is created. |

## Open questions

- How tampering is detected, for example with a checksum in the file.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
