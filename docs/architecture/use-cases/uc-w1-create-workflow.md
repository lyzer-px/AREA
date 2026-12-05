# UC-W1. Create a workflow

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-05 |
| **Owner** | Jean-Marc |
| **Group** | [Workflows](README.md#workflows) |
| **Requirements** | [constraints](../../requirements/constraints.md), [features](../../requirements/features.md) |

## Summary

| Field | Content |
|---|---|
| Actor | User |
| Clients | Web |
| Goal | Build a workflow that does something when an event happens. |
| Preconditions | The user is signed in, on the web client. |
| Trigger | The user chooses "New workflow". |
| Postconditions | A workflow exists once it is saved: a trigger, a linear chain of reactions, and at most one condition whose two branches end the workflow. The structure has no maximum length. |
| Traces to | [B9](../../requirements/constraints.md#b9), [W2](../../requirements/constraints.md#w2) |

## Inputs

The workflow as built in the editor, sent when it is saved:

```json
{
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
```

## Outputs

Nothing is stored until the workflow is saved (see [UC-W3](uc-w3-save-workflow.md)):

NA

## Main flow

1. The user chooses "New workflow" and names it.
2. They pick the trigger: an Action of a service, or a time block.
3. They fill the trigger's fields, which come from the catalogue ([UC-S1](uc-s1-browse-catalogue.md)).
4. They add a reaction: they pick a REAction and fill its fields, mapping data from earlier nodes where needed ([UC-W2](uc-w2-map-data.md)).
5. They repeat step 4 for each reaction of the chain.
6. Optionally, they add one condition: a value to test, a comparison, and the nodes of its `if` and `else` branches.
7. They save the workflow ([UC-W3](uc-w3-save-workflow.md)).

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 2a | The trigger's service is not connected | The user can still pick it, and is offered to connect it ([UC-S2](uc-s2-connect-service.md)). Until then, the workflow can only be saved as a draft. |
| 6a | The user tries to add a second condition, or to nest one | The builder does not allow it. |
| 7a | The user leaves without saving | The builder warns them that the changes will be lost. |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
