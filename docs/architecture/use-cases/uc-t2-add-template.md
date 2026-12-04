# UC-T2. Add a template to my account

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
| Goal | Get a working workflow from a template, with my own services. |
| Preconditions | The user is signed in. |
| Trigger | The user chooses "Use this template". |
| Postconditions | The user owns a new workflow, independent of the template. |
| Traces to | [X16](../../requirements/constraints.md#x16) |

## Inputs

```json
{
  "template_id": "tpl_issue_discord"
}
```

## Outputs

```json
{
  "workflow": {
    "id": "wf_12",
    "name": "Bug issues to Discord",
    "state": "draft",
    "enabled": false,
    "missing": [
      {
        "node": "notify",
        "field": "channel"
      }
    ]
  }
}
```

Refused (alternative 2a), nothing is created:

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
      "id": "wf_12",
      "account_id": "u_42",
      "name": "Bug issues to Discord",
      "definition": "(the template's JSON)",
      "template_id": "tpl_issue_discord",
      "state": "draft",
      "enabled": false,
      "version": 1,
      "created_at": "2026-12-04T10:15:00Z"
    }
  }
}
```

Refused (alternative 2a):

NA

## Main flow

1. The user chooses a template.
2. The server checks that every service it needs is connected.
3. The server creates a workflow from it, bound to the user's own subscriptions, and disabled.
4. The builder opens it, so the user can fill the fields that are personal, such as a channel or a repository.
5. The user saves it ([UC-W3](uc-w3-save-workflow.md)) and enables it ([UC-W6](uc-w6-enable-disable-workflow.md)).

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 2a | A service is not connected | The missing services are named, with a way to connect them ([UC-S2](uc-s2-connect-service.md)). Nothing is created. |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
