# UC-T5. Create my own template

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
| Goal | Keep a workflow as a starting point, to build other workflows from it later. |
| Preconditions | The user is signed in and owns the workflow. |
| Trigger | The user chooses "Save as template" on a workflow, from the list or the builder. |
| Postconditions | A new template exists, visible only to the user. It does not depend on the workflow. |
| Traces to | [ENG-TEMPLATES](../../requirements/features.md#eng-templates), [X15](../../requirements/constraints.md#x15) |

## Inputs

```json
{
  "workflow_id": "wf_9",
  "name": "Daily playlist",
  "description": "Adds the day's top tracks to a Spotify playlist"
}
```

## Outputs

```json
{
  "template": {
    "id": "tpl_31",
    "kind": "mine",
    "name": "Daily playlist",
    "description": "Adds the day's top tracks to a Spotify playlist",
    "services": [
      {
        "id": "spotify",
        "connected": true
      }
    ]
  }
}
```

## Main flow

1. The user chooses "Save as template" on a workflow.
2. They give the template a name and a description.
3. The server copies the workflow's nodes and connections into a new template, in the same format as [UC-T3](uc-t3-copy-json.md): services are named, and credentials, tokens and account details are left out.
4. The template appears in the user's templates ([UC-T1](uc-t1-browse-templates.md)), marked as theirs.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 2a | The name is empty | The template is not created, and a name is asked for. |
| 3a | The workflow's status is `invalid` ([UC-W3](uc-w3-save-workflow.md#statuses)) | The template is not created: the errors must be fixed first. A `draft` workflow can be a template. |

## Template rules

| Rule | Value |
|---|---|
| Who sees a user's template | Only that user. Sharing with others goes through JSON ([UC-T3](uc-t3-copy-json.md), [UC-T4](uc-t4-import-json.md)) |
| Link with the workflow | None: the template is a copy. Changing or deleting the workflow does not change the template |
| Using it | Like any template ([UC-T2](uc-t2-add-template.md)) |
| Deleting it | From the templates page ([UC-T1](uc-t1-browse-templates.md), 4a) |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-07 | First version. | Jean-Marc |
| 2026-12-07 | Validated. | Jean-Marc |
