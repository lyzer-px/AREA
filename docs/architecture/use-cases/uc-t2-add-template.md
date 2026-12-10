# UC-T2. Start a workflow from a template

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
| Goal | Start a workflow from a template, then adapt it before saving it. |
| Preconditions | The user is signed in. |
| Trigger | The user chooses "Use this template". |
| Postconditions | Nothing is stored until the user saves. The saved workflow belongs to the user and does not depend on the template. |
| Traces to | [X16](../../requirements/constraints.md#x16), [ENG-TEMPLATES](../../requirements/features.md#eng-templates) |

## Inputs

```json
{
  "template_id": "tpl_issue_discord"
}
```

## Outputs

Loaded into the builder, not stored. The name is left empty, and the services the template needs are listed with whether they are connected:

```json
{
  "workflow": {
    "name": "",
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

## Main flow

1. The user chooses "Use this template" ([UC-T1](uc-t1-browse-templates.md)).
2. The client opens the builder, filled with the template's nodes and connections. Nothing is stored yet.
3. The name field is empty, with the template's name shown as a suggestion. The user must give the workflow a name before saving.
4. The builder shows which services are not connected, with a way to connect them ([UC-S2](uc-s2-connect-service.md)).
5. The user can change anything, as in [UC-W1](uc-w1-create-workflow.md): fill personal fields such as a channel, add or remove nodes.
6. The user saves ([UC-W3](uc-w3-save-workflow.md)). The workflow is stored, disabled, with the status the save gives it.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 4a | A service is not connected | It is named in the builder. The user can connect it, or save anyway: the workflow is then a **draft** ([UC-W3](uc-w3-save-workflow.md#statuses)). |
| 6a | The name is still empty | The builder does not save, and asks for a name. |
| 6b | The user leaves without saving | Nothing was stored, so nothing remains. The builder warns them first, as in [UC-W1](uc-w1-create-workflow.md). |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-07 | `state` renamed `status` ([UC-W3](uc-w3-save-workflow.md#statuses)). | Jean-Marc |
| 2026-12-07 | Validated. | Jean-Marc |
| 2026-12-07 | A template opens in the builder; nothing is stored until the user names the workflow and saves it. A missing service no longer blocks: it makes a draft. | Jean-Marc |
| 2026-12-07 | Renamed "Start a workflow from a template". | Jean-Marc |
| 2026-12-10 | Discord's `send_message` has no `channel` field: it posts in the channel picked when connecting ([discord.md](../../services/discord.md)). | Liam |
