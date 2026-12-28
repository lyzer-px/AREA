# UC-T3. Copy a workflow's JSON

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
| Goal | Share a workflow with someone else. |
| Preconditions | The user is signed in and owns the workflow. |
| Trigger | The user chooses "Copy JSON". |
| Postconditions | The clipboard holds a portable workflow with no credentials. The workflow is unchanged. |
| Traces to | [X15](../../requirements/constraints.md#x15), [X18](../../requirements/constraints.md#x18) |

## Inputs

```json
{
  "workflow_id": "wf_7"
}
```

## Outputs

Put in the clipboard, with no credentials or account details:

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

## Main flow

1. The user chooses "Copy JSON" on a workflow.
2. The workflow is written in the documented, versioned format. Services are named; credentials, tokens and account details are left out.
3. The JSON is put in the clipboard.
4. The client confirms it was copied.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 3a | The browser refuses clipboard access | The JSON is shown in a box, ready to select and copy. |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-06 | The example uses the graph format ([ADR 0016](../../decisions/0016-workflows-as-graphs.md)). | Jean-Marc |
| 2026-12-07 | Validated. | Jean-Marc |
| 2026-12-07 | No checksum: an import is checked like a save, and invalid JSON is rejected ([UC-T4](uc-t4-import-json.md)). | Jean-Marc |
| 2026-12-10 | Discord's `send_message` has no `channel` field: it posts in the channel picked when connecting ([discord.md](../../services/discord.md)). | Liam |
