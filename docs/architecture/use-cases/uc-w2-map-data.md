# UC-W2. Map data between nodes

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
5. The builder inserts a key path, such as `{{ gmail.subject }}`. The user can add a default after `??`, such as `{{ issue.assignee ?? "nobody" }}`.
6. When the workflow runs, the key path is replaced by the value as data. It is never evaluated as code.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 3a | No earlier node publishes anything | The list is empty. |
| 4a | The user types a key path by hand | It is checked when the workflow is saved ([UC-W3](uc-w3-save-workflow.md)). |
| 6a | The value is missing when the workflow runs | Handled by the [missing value rules](#missing-value-rules). |

## Missing value rules

A value is **missing** when the key is absent from the data of the earlier node, or is `null`. The engine then applies the first case that matches:

| Case | What happens |
|---|---|
| 1. The key path has a default, such as `{{ issue.assignee ?? "nobody" }}` | The default is used. |
| 2. No default, and the field is optional (`"required": false` in the catalogue, [UC-S1](uc-s1-browse-catalogue.md)) | The key path is replaced by nothing. A field holding only that key path is left empty. |
| 3. No default, and the field is required | The node fails, and the run stops there ([UC-X2](uc-x2-run-workflow.md)). |
| 3a. The same, but the node has "continue if it fails" set ([UC-W1](uc-w1-create-workflow.md#node-settings)) | The failure is recorded, and the run goes on to the next node. |

The default is plain text in quotes, written after `??`. It is read by the server, never run as code. The save checks its form ([UC-W3](uc-w3-save-workflow.md)). Inside it, `\"` stands for `"` and `\\` for `\`; it cannot hold `}}`.

## Comparison rules

How a condition's test compares (UC-W1 [condition rules](uc-w1-create-workflow.md#condition-rules)):

| Value | Operators | Rule |
|---|---|---|
| Text | All eight | Exact and case-sensitive. `contains`, `starts_with` and `ends_with` look inside the text; `is_empty` means the empty text |
| A list, such as `{{ issue.labels }}` | `contains`, `does_not_contain`, `is_empty`, `is_not_empty` only | The key path is the test's whole value. `contains` means one element equals `compare_to` exactly. Another operator, or a list inside other text, is an error on save |
| A list in a reaction's text field | | Its elements joined with `, ` |
| A missing value in a test | All | The default after `??`, else the empty text: a test never fails a node |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-06 | "The same path" is defined on the connections between nodes ([ADR 0016](../../decisions/0016-workflows-as-graphs.md)). | Jean-Marc |
| 2026-12-06 | Missing values: a default after `??`, an empty optional field, or a failed node. Open question closed. | Jean-Marc |
| 2026-12-07 | Validated. | Jean-Marc |
| 2026-12-10 | Comparison rules for text and lists; how a default escapes `"` (AREA-307). | Liam |
| 2026-12-10 | A missing value in a condition's test is the empty text (AREA-308). | Liam |
