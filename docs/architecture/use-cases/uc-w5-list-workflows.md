# UC-W5. List my workflows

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
| Clients | Web, mobile |
| Goal | See all my workflows and their state at a glance. |
| Preconditions | The user is signed in. |
| Trigger | The user opens the workflows page, which is the home page after sign-in. |
| Postconditions | Nothing changes. |
| Traces to | [MO3](../../requirements/constraints.md#mo3) |

## Inputs

NA

## Outputs

```json
{
  "workflows": [
    {
      "id": "wf_7",
      "name": "Bug issues to Discord",
      "trigger": "github.new_issue",
      "status": "complete",
      "enabled": true,
      "last_run": {
        "id": "run_301",
        "outcome": "failed",
        "at": "2026-12-04T10:15:00Z"
      },
      "notices": []
    },
    {
      "id": "wf_9",
      "name": "Daily playlist",
      "trigger": "time.every_day",
      "status": "complete",
      "enabled": true,
      "last_run": {
        "id": "run_288",
        "outcome": "stopped",
        "at": "2026-12-04T07:00:00Z"
      },
      "notices": [
        {
          "kind": "reconnect",
          "service": "spotify"
        }
      ]
    }
  ]
}
```

## Main flow

1. The user opens the workflows page.
2. The client asks the server for the user's workflows.
3. The client shows each one with its name, trigger, status (`complete`, `draft` or `invalid`), whether it is enabled, last run outcome, and any notice such as "Reconnect GitHub".

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 3a | The user has no workflow | The page explains how to create one, or to start from a template ([UC-T1](uc-t1-browse-templates.md)). On mobile, it says workflows are created on the web. |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-07 | `state` renamed `status`, which can also be `invalid`; whether it is enabled is shown separately. | Jean-Marc |
| 2026-12-07 | Validated. | Jean-Marc |
