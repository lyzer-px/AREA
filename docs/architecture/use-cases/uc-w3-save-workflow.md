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
| Traces to | [B10](../../requirements/constraints.md#b10), [D2](../../requirements/constraints.md#d2) |

## Inputs

```json
{
  "workflow": {
    "name": "Bug issues to Discord",
    "trigger": {
      "id": "issue",
      "service": "github",
      "action": "new_issue",
      "fields": {
        "repository": "area-team/area"
      }
    },
    "nodes": [
      {
        "id": "notify",
        "type": "reaction",
        "service": "discord",
        "reaction": "send_message",
        "fields": {
          "channel": "dev",
          "text": "New issue: {{ issue.title }}"
        }
      },
      {
        "id": "is_bug",
        "type": "condition",
        "if": {
          "value": "{{ issue.labels }}",
          "operator": "contains",
          "compare_to": "bug"
        },
        "then": [
          {
            "id": "mail",
            "type": "reaction",
            "service": "gmail",
            "reaction": "send_email",
            "fields": {
              "to": "team@example.com",
              "subject": "Bug: {{ issue.title }}",
              "body": "{{ issue.url }}"
            }
          }
        ],
        "else": []
      }
    ]
  }
}
```

## Outputs

Complete:

```json
{
  "workflow": {
    "id": "wf_7",
    "name": "Bug issues to Discord",
    "state": "complete",
    "enabled": false,
    "missing": [],
    "updated_at": "2026-12-04T10:15:00Z"
  }
}
```

Draft (alternative 4a):

```json
{
  "workflow": {
    "id": "wf_7",
    "name": "Bug issues to Discord",
    "state": "draft",
    "enabled": false,
    "missing": [
      {
        "node": "notify",
        "field": "channel"
      },
      {
        "service": "discord",
        "reason": "not connected"
      }
    ],
    "updated_at": "2026-12-04T10:15:00Z"
  }
}
```

Rejected (alternative 3a), nothing is stored:

```json
{
  "error": "unknown_key",
  "node": "notify",
  "field": "text",
  "key": "issue.titel"
}
```

## Data changes

First save:

```json
{
  "created": {
    "workflow": {
      "id": "wf_7",
      "account_id": "u_42",
      "name": "Bug issues to Discord",
      "definition": "(the workflow JSON of the input)",
      "state": "complete",
      "enabled": false,
      "version": 1,
      "created_at": "2026-12-04T10:15:00Z",
      "updated_at": "2026-12-04T10:15:00Z"
    }
  }
}
```

Later saves:

```json
{
  "updated": {
    "workflow": {
      "id": "wf_7",
      "definition": "(the new JSON)",
      "state": "complete",
      "version": 2,
      "updated_at": "2026-12-04T10:15:00Z"
    }
  }
}
```

Enabled workflow that becomes a draft (alternative 4b):

```json
{
  "updated": {
    "workflow": {
      "id": "wf_7",
      "state": "draft",
      "enabled": false
    }
  }
}
```

Rejected (alternatives 2a, 3a):

NA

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
| 3a | A key path names an unknown key, for example `{{ issue.titel }}` | The save is rejected and nothing is stored. The error names the node, the field and the key. |
| 4a | A required field is empty, or a service is not connected | The workflow is stored as a **draft**, which cannot be enabled. The missing fields and services are listed. |
| 4b | The workflow was enabled, and the change makes it a draft | It is stored as a draft and disabled, and the user is told. |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
