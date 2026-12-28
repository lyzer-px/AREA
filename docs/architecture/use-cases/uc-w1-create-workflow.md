# UC-W1. Create a workflow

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
| Clients | Web |
| Goal | Build a workflow that does something when an event happens. |
| Preconditions | The user is signed in, on the web client. |
| Trigger | The user chooses "New workflow". |
| Postconditions | A workflow exists once it is saved: a trigger, then reactions and conditions, in one or more branches that never rejoin. The structure has no maximum length. |
| Traces to | [B9](../../requirements/constraints.md#b9), [W2](../../requirements/constraints.md#w2) |

## Inputs

The workflow as built in the editor, sent when it is saved. It is a list of nodes, the trigger included, and the connections between them ([ADR 0016](../../decisions/0016-workflows-as-graphs.md)):

```json
{
  "version": 1,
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
      },
      "continue_on_failure": true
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

Nothing is stored until the workflow is saved (see [UC-W3](uc-w3-save-workflow.md)):

NA

## Main flow

1. The user chooses "New workflow" and names it.
2. They pick the trigger: an Action of a service, or a time block.
3. They fill the trigger's fields, which come from the catalogue ([UC-S1](uc-s1-browse-catalogue.md)).
4. They add a reaction after any node: they pick a REAction and fill its fields, mapping data from earlier nodes where needed ([UC-W2](uc-w2-map-data.md)). They can set the [node settings](#node-settings).
5. They repeat step 4 for each reaction. Adding one beside what already follows a node starts a parallel branch.
6. Optionally, they add conditions, anywhere after the trigger, including in the branch of another condition: one or more tests, whether all of them or any of them must pass, and the nodes of its `then` and `else` branches (see [condition rules](#condition-rules)).
7. They save the workflow ([UC-W3](uc-w3-save-workflow.md)).

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 2a | The trigger's service is not connected | The user can still pick it, and is offered to connect it ([UC-S2](uc-s2-connect-service.md)). Until then, the workflow can only be saved as a draft. |
| 6a | The user tries to link two branches to the same node | The link shows in red, and the builder refuses it. |
| 7a | The user leaves without saving | The builder warns them that the changes will be lost. |

## Node settings

| Setting | Nodes | Default | Effect |
|---|---|---|---|
| `continue_on_failure` | Reactions | `false` | When `true`, a failure of this node is recorded, and the run goes on to the next node instead of stopping the branch ([UC-X2](uc-x2-run-workflow.md)). In the example, a failed Discord message does not prevent the email. |
| `poll` | Triggers whose Action is detected by polling | Every minute | When the trigger checks the service: every X minutes or hours, every day at a time, or every week on a day ([poll times](uc-x1-detect-action.md#poll-times)). Not shown for webhook Actions. |

## Condition rules

| Rule | Value |
|---|---|
| Number of conditions | No limit, nested at any depth. The subject asks for one, not nested ([B9](../../requirements/constraints.md#b9)): that workflow stays valid as it is |
| Tests in a condition | One or more. Each test compares a value, usually mapped from an earlier node, with another value |
| Combining the tests | `all`: every test must pass (AND). `any`: one test is enough (OR). A condition uses one or the other, never a mix |
| Branches | `then` runs when the condition passes, `else` when it fails. Each can be empty, split, or lead to another condition; they never rejoin |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-06 | A condition holds one or more tests, combined with all (AND) or any (OR). | Jean-Marc |
| 2026-12-06 | The workflow is written as a list of nodes and the connections between them ([ADR 0016](../../decisions/0016-workflows-as-graphs.md)). | Jean-Marc |
| 2026-12-06 | Reaction nodes have a "continue if it fails" setting, `continue_on_failure`. | Jean-Marc |
| 2026-12-07 | Validated. | Jean-Marc |
| 2026-12-07 | Polling triggers have a `poll` setting (poll times). | Jean-Marc |
| 2026-12-10 | Discord's `send_message` has no `channel` field: it posts in the channel picked when connecting ([discord.md](../../services/discord.md)). | Liam |
| 2026-12-23 | Parallel branches, and any number of conditions, nested or not (AREA-316). | Liam |
