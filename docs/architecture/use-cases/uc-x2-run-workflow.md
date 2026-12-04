# UC-X2. Run a workflow

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-04 |
| **Owner** | Jean-Marc |
| **Group** | [System](README.md#system) |
| **Requirements** | [constraints](../../requirements/constraints.md), [features](../../requirements/features.md) |

## Summary

| Field | Content |
|---|---|
| Actor | Clock, External service |
| Other actors | The services of the reactions |
| Clients | Server |
| Goal | Do what the workflow says, and record what happened. |
| Preconditions | The trigger fired ([UC-X1](uc-x1-detect-action.md)), and the workflow is enabled. |
| Trigger | A hook starts a run. |
| Postconditions | The run is recorded with every node's outcome. The user can read it ([UC-W8](uc-w8-run-history.md), [UC-W9](uc-w9-view-run.md)). |
| Traces to | [B9](../../requirements/constraints.md#b9), [B11](../../requirements/constraints.md#b11), [D4](../../requirements/constraints.md#d4) |

## Inputs

From the hook:

```json
{
  "workflow_id": "wf_7",
  "event": {
    "id": "gh_issue_12",
    "data": {
      "title": "Login fails",
      "labels": [
        "bug"
      ],
      "url": "https://github.com/area-team/area/issues/12"
    }
  }
}
```

## Outputs

The run record, read by [UC-W9](uc-w9-view-run.md):

```json
{
  "run": {
    "id": "run_301",
    "workflow_id": "wf_7",
    "outcome": "failed",
    "started_at": "2026-12-04T10:15:00Z",
    "finished_at": "2026-12-04T10:15:02Z",
    "steps": [
      {
        "node": "issue",
        "outcome": "succeeded",
        "published": {
          "title": "Login fails",
          "labels": [
            "bug"
          ],
          "url": "https://github.com/area-team/area/issues/12"
        }
      },
      {
        "node": "notify",
        "outcome": "failed",
        "error": "Discord refused the message: missing access to the channel"
      },
      {
        "node": "is_bug",
        "outcome": "not_run"
      },
      {
        "node": "mail",
        "outcome": "not_run"
      }
    ]
  }
}
```

## Data changes

At the start (step 1):

```json
{
  "created": {
    "run": {
      "id": "run_301",
      "workflow_id": "wf_7",
      "workflow_version": 2,
      "event_id": "gh_issue_12",
      "outcome": "running",
      "started_at": "2026-12-04T10:15:00Z"
    }
  }
}
```

After each node (steps 3, 4):

```json
{
  "created": {
    "run_step": {
      "run_id": "run_301",
      "node": "notify",
      "position": 2,
      "outcome": "failed",
      "published": null,
      "error": "Discord refused the message: missing access to the channel"
    }
  }
}
```

At the end (step 5, alternative 3a):

```json
{
  "updated": {
    "run": {
      "id": "run_301",
      "outcome": "failed",
      "finished_at": "2026-12-04T10:15:02Z"
    }
  },
  "created": {
    "notice": {
      "id": "n_5",
      "kind": "run_failed",
      "run_id": "run_301"
    }
  }
}
```

## Main flow

1. The engine creates a run record.
2. It checks access to every service the workflow uses, refreshing tokens where needed ([UC-X3](uc-x3-refresh-token.md)).
3. For each node in order, it replaces the key paths with values from earlier nodes, performs the REAction, and records the outcome and the published data.
4. At the condition, it evaluates it and follows one branch.
5. When the last node of the path is done, it marks the run **succeeded**.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 2a | Access to a service was revoked | The run is **stopped** before any reaction runs ([UC-X4](uc-x4-mark-revoked.md)). |
| 2b | A token refresh fails for a temporary reason | The run fails with a warning, and is not retried. |
| 3a | A reaction fails | The run is marked **failed**. The next nodes do not run. The user is told ([UC-W10](uc-w10-failures-warnings.md)). |
| 3b | A value is missing for a key path | Handled according to the documented model (see [UC-W2](uc-w2-map-data.md)). |

## Open questions

- Whether two runs of the same workflow may overlap.
- Whether failed runs are ever retried.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
