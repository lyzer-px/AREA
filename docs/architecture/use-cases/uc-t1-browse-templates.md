# UC-T1. Browse the templates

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
| Goal | Find a ready-made workflow to start from. |
| Preconditions | The user is signed in. |
| Trigger | The user opens the templates page. |
| Postconditions | Nothing changes. |
| Traces to | [ENG-TEMPLATES](../../requirements/features.md#eng-templates) |

## Inputs

NA

## Outputs

```json
{
  "templates": [
    {
      "id": "tpl_issue_discord",
      "name": "Bug issues to Discord",
      "description": "Posts every new GitHub issue to a Discord channel, and emails the bugs",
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
  ]
}
```

## Main flow

1. The user opens the templates page.
2. The client shows the predefined templates, the same for every user: what each does, and which services it needs.
3. Each template shows which of those services the user has connected.
4. The user can add one to their account ([UC-T2](uc-t2-add-template.md)).

## Alternative flows

None.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-07 | Validated. Services are named by their `id`, as in UC-S1. | Jean-Marc |
