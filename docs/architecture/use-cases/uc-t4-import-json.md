# UC-T4. Import a workflow from JSON

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-07 |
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
| Traces to | [X16](../../requirements/constraints.md#x16), [X17](../../requirements/constraints.md#x17), [X18](../../requirements/constraints.md#x18) |

## Inputs

Pasted by the user:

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
        "channel": "dev",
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
  ],
  "checksum": "sha256:9b1f..."
}
```

## Outputs

```json
{
  "workflow": {
    "id": "wf_13",
    "name": "Bug issues to Discord",
    "status": "complete",
    "enabled": false,
    "missing": []
  }
}
```

Refused (alternative 4a), nothing is created:

```json
{
  "error": "services_not_connected",
  "services": [
    "discord"
  ]
}
```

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
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-06 | The example uses the graph format ([ADR 0016](../../decisions/0016-workflows-as-graphs.md)). | Jean-Marc |
| 2026-12-07 | `state` renamed `status`. Unlike a save, an import with errors still creates nothing. | Jean-Marc |
