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
    "state": "complete",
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

## Data changes

```json
{
  "created": {
    "workflow": {
      "id": "wf_13",
      "account_id": "u_42",
      "name": "Bug issues to Discord",
      "definition": "(the imported JSON, without the format fields)",
      "imported_format_version": 1,
      "state": "complete",
      "enabled": false,
      "version": 1,
      "created_at": "2026-12-04T10:15:00Z"
    }
  }
}
```

Refused (alternatives 2a, 3a, 4a):

NA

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
