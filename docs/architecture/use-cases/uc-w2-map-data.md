# UC-W2. Map data between nodes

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
| Clients | Web |
| Goal | Use a value from an earlier node in a reaction, such as the subject of the email that triggered the workflow. |
| Preconditions | The user is editing a workflow in the builder. |
| Trigger | The user wants to insert a value in a field. |
| Postconditions | The field holds a key path that the save checks, and the run replaces. |
| Traces to | [B11](../../requirements/constraints.md#b11), [B12](../../requirements/constraints.md#b12) |

## Inputs

The field being edited:

```json
{
  "node": "notify",
  "field": "text"
}
```

The key chosen:

```json
{
  "path": "issue.title"
}
```

## Outputs

Keys offered for that field:

```json
{
  "available": [
    {
      "path": "issue.title",
      "type": "string",
      "example": "Login fails"
    },
    {
      "path": "issue.labels",
      "type": "list of strings",
      "example": [
        "bug"
      ]
    },
    {
      "path": "issue.url",
      "type": "string",
      "example": "https://github.com/area-team/area/issues/12"
    }
  ]
}
```

The field after insertion:

```json
{
  "node": "notify",
  "field": "text",
  "value": "New issue: {{ issue.title }}"
}
```

## Main flow

1. The user focuses a field of a node.
2. They open the list of available data.
3. The builder lists the keys published by the trigger and by the earlier nodes on the same path, that is the nodes the connections pass through before this one. Each key comes with its type and an example.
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
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-06 | "The same path" is defined on the connections between nodes ([ADR 0016](../../decisions/0016-workflows-as-graphs.md)). | Jean-Marc |
