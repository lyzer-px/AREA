# UC-X2. Run a workflow

| | |
|---|---|
| **Status** | Validated on 2026-12-07 |
| **Last updated** | 2026-12-07 |
| **Owner** | Jean-Marc |
| **Group** | [System](README.md#system) |
| **Requirements** | [constraints](../../requirements/constraints.md), [features](../../requirements/features.md) |

## Summary

| Field | Content |
|---|---|
| Actor | Clock, External service, User ([UC-W11](uc-w11-run-now.md)) |
| Other actors | The services of the reactions |
| Clients | Server |
| Goal | Do what the workflow says, and record what happened. |
| Preconditions | The trigger fired ([UC-X1](uc-x1-detect-action.md)) and the workflow is enabled, or the user ran it by hand ([UC-W11](uc-w11-run-now.md)), on or off. |
| Trigger | A hook starts a run. |
| Postconditions | The run is recorded with every node's outcome. The user can read it ([UC-W8](uc-w8-run-history.md), [UC-W9](uc-w9-view-run.md)). |
| Traces to | [B9](../../requirements/constraints.md#b9), [B11](../../requirements/constraints.md#b11), [D4](../../requirements/constraints.md#d4) |

## Inputs

From the hook. A run by hand ([UC-W11](uc-w11-run-now.md)) has no event id, and the trigger's keys of the moment it is run.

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
    "workflow_name": "Bug issues to Discord",
    "triggered_by": "Issue #12 opened",
    "outcome": "failed",
    "started_at": "2026-12-04T10:15:00Z",
    "finished_at": "2026-12-04T10:15:02Z",
    "steps": [
      {
        "node": "issue",
        "service": "github",
        "action": "new_issue",
        "outcome": "succeeded"
      },
      {
        "node": "notify",
        "service": "discord",
        "reaction": "send_message",
        "outcome": "failed",
        "error": "Discord refused the message: missing access to the channel"
      },
      {
        "node": "is_bug",
        "type": "condition",
        "outcome": "not_run"
      },
      {
        "node": "mail",
        "service": "gmail",
        "reaction": "send_email",
        "outcome": "not_run"
      }
    ]
  }
}
```

## Main flow

1. The engine creates a run record.
2. It checks access to every service the workflow uses, refreshing tokens where needed ([UC-X3](uc-x3-refresh-token.md)).
3. It follows the connections from the trigger. For each node, it replaces the key paths with values from earlier nodes, performs the REAction, and records the outcome. The published data is passed to the next nodes of the same branch during the run, but not kept in the run record.
4. At a condition, it evaluates it and follows one output. Where the path splits, each branch runs at the same time as the others, and reads only the nodes before it on its own path.
5. When every branch is done, it marks the run **succeeded**, or **partial** if a node failed and the run went on (3c).

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 2a | Access to a service was revoked | The run is **stopped** before any reaction runs ([UC-X4](uc-x4-mark-revoked.md)). |
| 2b | A token refresh fails for a temporary reason | The run fails with a warning, and is not retried. |
| 3a | A reaction fails | Its branch stops there: the next nodes of that branch do not run. The other branches go on to their end, then the run is marked **failed**. It is never retried. The user is told ([UC-W10](uc-w10-failures-warnings.md)). |
| 3b | A value is missing for a key path | Handled by the [missing value rules](uc-w2-map-data.md#missing-value-rules): the default, an empty optional field, or a failure of the node (3a or 3c). |
| 3c | A reaction fails, and it has `continue_on_failure` set ([UC-W1](uc-w1-create-workflow.md#node-settings)) | The failure is recorded on the step, and the run goes on to the next node. The run ends as **partial**, unless another branch failed (3a), and the user is told ([UC-W10](uc-w10-failures-warnings.md)). |
| 3d | A node is a [sleep](../../services/timeblock.md#reactions) | Its branch waits for the time set, then goes on. The access to the services is checked again before each call, so one lost meanwhile fails the node that uses it (3a or 3c). |

## Concurrent runs

| Rule | Value |
|---|---|
| Runs of the same workflow | Each event starts its own run at once, even while an earlier run of the same workflow is still going. Runs never share data: each has its own event |
| Order | Not guaranteed: the run of a later event can finish first, for example two Discord messages arriving in the reverse order of the issues |
| Limit for the whole server | At most **20** runs at the same time, all workflows together. The branches of a run count as one run. A run whose branches all [sleep](../../services/timeblock.md#reactions) does not count until one wakes up. Further runs wait their turn, in the order of their events, then start |
| Order of the steps | The order in which they end, so it can change from one run to the next between two branches. The nodes that did not run come last |
| Tokens | Runs that need the same subscription share its token. A refresh happens once at a time per subscription ([UC-X3](uc-x3-refresh-token.md)) |
| Retries | None: a failed run is never retried (3a) |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-06 | Runs follow the connections. Missing values follow the UC-W2 rules. A node with `continue_on_failure` lets the run go on, which ends as partial. | Jean-Marc |
| 2026-12-07 | The run record copies the workflow name, so it stays readable after the workflow is deleted ([UC-W7](uc-w7-delete-workflow.md#run-records-after-deletion)). | Jean-Marc |
| 2026-12-07 | The run record keeps what triggered the run, and no published data ([UC-W9](uc-w9-view-run.md)). | Jean-Marc |
| 2026-12-07 | Failed runs are never retried. | Jean-Marc |
| 2026-12-07 | Runs of the same workflow may overlap, as in n8n. At most 20 runs at once on the server; the others wait. | Jean-Marc |
| 2026-12-07 | Validated. | Jean-Marc |
| 2026-12-10 | A run can also start by hand, with no event id ([UC-W11](uc-w11-run-now.md), AREA-312). | Liam |
| 2026-12-23 | Parallel branches run at the same time, and a failure stops only its branch. Conditions may nest (AREA-316). | Liam |
| 2026-12-23 | A branch can sleep (3d). A run whose branches all sleep leaves its place among the 20. | Liam |
