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
| Traces to | [B10](../../requirements/constraints.md#b10), [D2](../../requirements/constraints.md#d2) |

## Inputs

```json
{
  "workflow_id": "wf_7",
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

The same as [UC-W3](uc-w3-save-workflow.md):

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

## Data changes

```json
{
  "updated": {
    "workflow": {
      "id": "wf_7",
      "definition": "(the new JSON)",
      "version": 2,
      "updated_at": "2026-12-04T10:15:00Z"
    }
  }
}
```

Trigger changed (alternative 4b):

```json
{
  "deleted": {
    "hook_state": {
      "workflow_id": "wf_7"
    }
  },
  "created": {
    "hook_state": {
      "workflow_id": "wf_7",
      "cursor": null,
      "since": "2026-12-04T10:15:00Z"
    }
  }
}
```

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
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
