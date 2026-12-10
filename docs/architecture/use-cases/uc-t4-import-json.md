# UC-T4. Import a workflow from JSON

| | |
|---|---|
| **Status** | Validated on 2026-12-07 |
| **Last updated** | 2026-12-07 |
| **Owner** | Jean-Marc |
| **Group** | [Templates](README.md#templates) |
| **Requirements** | [constraints](../../requirements/constraints.md), [features](../../requirements/features.md) |

## Summary

| Field | Content |
|---|---|
| Actor | User |
| Clients | Web |
| Goal | Build a workflow from JSON someone shared. |
| Preconditions | The user is signed in. |
| Trigger | The user chooses "Import" and pastes JSON. |
| Postconditions | Valid JSON opens in the builder; invalid JSON is rejected. Nothing is stored until the user saves. |
| Traces to | [X16](../../requirements/constraints.md#x16), [X17](../../requirements/constraints.md#x17), [X18](../../requirements/constraints.md#x18) |

## Inputs

Pasted by the user, as produced by [UC-T3](uc-t3-copy-json.md):

```json
{
  "format": "area-workflow",
  "version": 1,
  "name": "Bug issues to Discord",
  "services": [
    "github",
    "discord",
    "gmail"
  ],
  "nodes": [
    {
      "id": "issue",
      "type": "trigger",
      "service": "github",
      "action": "new_issue",
      "fields": {
        "repository": "area-team/area"
      }
    },
    {
      "id": "notify",
      "type": "reaction",
      "service": "discord",
      "reaction": "send_message",
      "fields": {
        "text": "New issue: {{ issue.title }}"
      }
    },
    {
      "id": "is_bug",
      "type": "condition",
      "match": "all",
      "tests": [
        {
          "value": "{{ issue.labels }}",
          "operator": "contains",
          "compare_to": "bug"
        },
        {
          "value": "{{ issue.labels }}",
          "operator": "does_not_contain",
          "compare_to": "wontfix"
        }
      ]
    },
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
  "connections": [
    {
      "from": "issue",
      "to": "notify"
    },
    {
      "from": "notify",
      "to": "is_bug"
    },
    {
      "from": "is_bug",
      "output": "then",
      "to": "mail"
    }
  ]
}
```

## Outputs

Loaded into the builder, not stored:

```json
{
  "workflow": {
    "name": "Bug issues to Discord",
    "nodes": [
      {
        "id": "issue",
        "type": "trigger",
        "service": "github",
        "action": "new_issue",
        "fields": {
          "repository": "area-team/area"
        }
      },
      {
        "id": "notify",
        "type": "reaction",
        "service": "discord",
        "reaction": "send_message",
        "fields": {
          "text": "New issue: {{ issue.title }}"
        }
      },
      {
        "id": "is_bug",
        "type": "condition",
        "match": "all",
        "tests": [
          {
            "value": "{{ issue.labels }}",
            "operator": "contains",
            "compare_to": "bug"
          },
          {
            "value": "{{ issue.labels }}",
            "operator": "does_not_contain",
            "compare_to": "wontfix"
          }
        ]
      },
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
    "connections": [
      {
        "from": "issue",
        "to": "notify"
      },
      {
        "from": "notify",
        "to": "is_bug"
      },
      {
        "from": "is_bug",
        "output": "then",
        "to": "mail"
      }
    ]
  },
  "services": [
    {
      "id": "github",
      "connected": true
    },
    {
      "id": "discord",
      "connected": false
    },
    {
      "id": "gmail",
      "connected": true
    }
  ]
}
```

Rejected (alternatives 2a, 3a), nothing is loaded:

```json
{
  "error": "invalid_workflow",
  "errors": [
    {
      "error": "unknown_key",
      "node": "notify",
      "field": "text",
      "key": "issue.titel"
    }
  ]
}
```

## Main flow

1. The user chooses "Import" and pastes JSON.
2. The client sends it to the server to be checked. Nothing is stored.
3. The server checks it as a save would ([UC-W3](uc-w3-save-workflow.md)): JSON in a supported version of the format, known node types, services, Actions and REActions, the [structure rules](uc-w3-save-workflow.md#structure-rules), the key paths and the defaults.
4. The builder opens, filled with the workflow. The name comes from the JSON, and the user can change it before saving. The builder names the services that are not connected, with a way to connect them ([UC-S2](uc-s2-connect-service.md)).
5. The user can change it, then saves it ([UC-W3](uc-w3-save-workflow.md)). It is stored disabled.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 2a | Not JSON, or not the format | Rejected with the reason. Nothing is loaded. |
| 3a | The workflow breaks a rule, or names an unknown key, service, Action or REAction | Rejected, with the list of errors. Nothing is loaded. Unlike a save, an import with errors is never kept as **invalid** ([X17](../../requirements/constraints.md#x17)). |
| 3b | An older version of the format | Read according to the documented version policy ([X18](../../requirements/constraints.md#x18)). |
| 4a | A service is not connected | It is named in the builder. Saving without connecting it gives a **draft** ([UC-W3](uc-w3-save-workflow.md#statuses)). |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-06 | The example uses the graph format ([ADR 0016](../../decisions/0016-workflows-as-graphs.md)). | Jean-Marc |
| 2026-12-07 | `state` renamed `status`. Unlike a save, an import with errors still creates nothing. | Jean-Marc |
| 2026-12-07 | The pasted JSON is checked like a save and opens in the builder; invalid JSON is rejected. No checksum. Nothing is stored until the user saves. | Jean-Marc |
| 2026-12-07 | Validated. The imported workflow keeps its name, which the user can change. | Jean-Marc |
| 2026-12-10 | Discord's `send_message` has no `channel` field: it posts in the channel picked when connecting ([discord.md](../../services/discord.md)). | Liam |
