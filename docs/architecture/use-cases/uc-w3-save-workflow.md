# UC-W3. Save a workflow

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
| Goal | Keep the workflow, ready to be enabled if it is complete. |
| Preconditions | The user is editing a workflow in the builder, and it has a trigger. |
| Trigger | The user chooses "Save". |
| Postconditions | The workflow is stored, with the status `complete`, `draft` or `invalid`. Only a complete workflow can be enabled. |
| Traces to | [B10](../../requirements/constraints.md#b10), [D2](../../requirements/constraints.md#d2) |

## Inputs

```json
{
  "workflow": {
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
}
```

## Outputs

Complete:

```json
{
  "workflow": {
    "id": "wf_7",
    "name": "Bug issues to Discord",
    "status": "complete",
    "enabled": false,
    "missing": [],
    "errors": [],
    "updated_at": "2026-12-04T10:15:00Z"
  }
}
```

Draft (alternative 4a):

```json
{
  "workflow": {
    "id": "wf_7",
    "name": "Bug issues to Discord",
    "status": "draft",
    "enabled": false,
    "missing": [
      {
        "node": "notify",
        "field": "text"
      },
      {
        "service": "discord",
        "reason": "not connected"
      }
    ],
    "errors": [],
    "updated_at": "2026-12-04T10:15:00Z"
  }
}
```

Invalid (alternatives 2a, 3a, 3b), stored but cannot be enabled:

```json
{
  "workflow": {
    "id": "wf_7",
    "name": "Bug issues to Discord",
    "status": "invalid",
    "enabled": false,
    "missing": [],
    "errors": [
      {
        "error": "unknown_key",
        "node": "notify",
        "field": "text",
        "key": "issue.titel"
      }
    ],
    "updated_at": "2026-12-04T10:15:00Z"
  }
}
```

Refused (alternative 2b), nothing is stored:

```json
{
  "error": "unreadable_workflow",
  "reason": "unknown node type",
  "node": "notify"
}
```

## Main flow

1. The user chooses "Save".
2. The server checks that it can read the document, then checks the structure against the [structure rules](#structure-rules).
3. The server checks each key path: it must name a key published by an earlier node on the same path. A default, if any, must be text in quotes after `??` ([missing value rules](uc-w2-map-data.md#missing-value-rules)).
4. The server checks that every required field is filled and every service used is connected.
5. The server stores the workflow with the status **complete**, and returns it. The server sets the status at every save; the client never sends it (see [statuses](#statuses)).
6. The user can enable it ([UC-W6](uc-w6-enable-disable-workflow.md)).

## Structure rules

The format can describe any graph of nodes ([ADR 0016](../../decisions/0016-workflows-as-graphs.md)). These rules are checked here, when the workflow is saved. They allow more than the subject asks ([B9](../../requirements/constraints.md#b9)), whose workflow stays valid:

| Rule | Value | Before AREA-316 |
|---|---|---|
| Trigger | Exactly one node of type `trigger`, with no connection leading to it | Same |
| Connections | Each connection joins two existing nodes, and nothing loops back (`loop`) | Same |
| Next nodes | Any number after the trigger, a reaction, or each output of a condition (`then`, `else`): they run side by side | At most one |
| Conditions | Any number, at any depth, including in the branch of another condition | At most one |
| Branches | Branches never join again: one connection at most leads to a node (`branches_join`) | Same |
| Tests | A condition has at least one test, and `match` is `all` or `any` ([condition rules](uc-w1-create-workflow.md#condition-rules)) | Same |
| Unreachable nodes | Every node can be reached from the trigger | Same |

AREA-316 only loosened these checks: the workflows saved before stay valid. One stored as `invalid` for a rule that is gone becomes `complete` at its next save.

## Statuses

| Status | When | Can be enabled |
|---|---|---|
| `complete` | No problem found | Yes ([UC-W6](uc-w6-enable-disable-workflow.md)) |
| `draft` | Something is **missing**: a required field is empty, or a service is not connected. Listed in `missing` | No |
| `invalid` | Something is **wrong**: the structure breaks a rule, a key path names an unknown key, or a default is badly written. Listed in `errors` | No |

When a workflow has both kinds of problem, its status is `invalid`, and both lists are filled. `enabled` is separate from the status: it says whether the user switched the workflow on.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 2a | The structure breaks a [structure rule](#structure-rules) | The workflow is stored as **invalid**. The error names the rule and the node. |
| 2b | The document cannot be read: not JSON (400), another `version`, an unknown node type, an unknown property, a value of the wrong JSON type, a node id that is not 1 to 32 letters, digits, `_` or `-`, an empty name or one over 100 characters (422 `invalid_input`), too large (413), or a workflow of another user (404) | The save is refused, and nothing is stored. The builder keeps the user's changes on screen. A field value of a type the catalogue does not expect, such as a number for a text, is not 2b: it is stored as **invalid**, error `wrong_type`. |
| 3a | A key path names an unknown key, for example `{{ issue.titel }}` | The workflow is stored as **invalid**. The error names the node, the field and the key. |
| 3b | A default is badly written, for example `{{ issue.assignee ?? nobody }}` without quotes | The workflow is stored as **invalid**. The error names the node and the field. |
| 4a | A required field is empty, or a service is not connected | The workflow is stored as a **draft**. The missing fields and services are listed. |
| 4b | The workflow was enabled, and the change makes it a draft or invalid | It is stored with that status and disabled, and the user is told. |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-06 | The example condition holds two tests; the structure check covers the tests. | Jean-Marc |
| 2026-12-06 | The workflow is written as a list of nodes and the connections between them ([ADR 0016](../../decisions/0016-workflows-as-graphs.md)). | Jean-Marc |
| 2026-12-06 | Defaults after `??` are checked at save. | Jean-Marc |
| 2026-12-07 | A workflow with errors is stored as `invalid` instead of being rejected. Only unreadable documents are refused. `state` renamed `status`; problems are listed in `missing` and `errors`. | Jean-Marc |
| 2026-12-07 | Validated. | Jean-Marc |
| 2026-12-10 | Discord's `send_message` has no `channel` field: it posts in the channel picked when connecting ([discord.md](../../services/discord.md)). | Liam |
| 2026-12-10 | 2b lists what the document's format refuses, with each status; a field of the wrong type for the catalogue is stored invalid (AREA-307). | Liam |
| 2026-12-23 | A node may lead to several nodes, and conditions may nest: `two_next`, `condition_count` and `condition_after_condition` are gone (AREA-316). | Liam |
