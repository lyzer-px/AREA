# UC-W11. Run a workflow now

| | |
|---|---|
| **Status** | Written on 2026-12-10, not yet validated |
| **Last updated** | 2026-12-10 |
| **Owner** | Liam |
| **Group** | [Workflows](README.md#workflows) |
| **Requirements** | [constraints](../../requirements/constraints.md), [features](../../requirements/features.md) |

## Summary

| Field | Content |
|---|---|
| Actor | User |
| Clients | Web |
| Goal | See a workflow work without waiting for its trigger, such as to test it before switching it on. |
| Preconditions | The user is signed in and owns the workflow. |
| Trigger | The user clicks "Run now". |
| Postconditions | A run of the workflow is queued, then runs as any other ([UC-X2](uc-x2-run-workflow.md)). The workflow stays on or off as it was. |
| Traces to | [B9](../../requirements/constraints.md#b9) |

## Inputs

```json
{
  "workflow_id": "wf_7"
}
```

## Outputs

```json
{
  "run_id": "run_302"
}
```

The answer comes at once, before the run starts (`202 Accepted`). The run record is the one of [UC-W9](uc-w9-view-run.md), with `triggered_by` set to `Run by hand` and no event id.

## Main flow

1. The user clicks "Run now", in the workflow list or next to the workflow's Save button.
2. The server checks the workflow as an enable does ([UC-W6](uc-w6-enable-disable-workflow.md) 2): its status is `complete`, and its services are connected and not disabled. It may be on or off.
3. The server checks that no run of this workflow is waiting or running.
4. The server queues the run and answers its id. The trigger's keys are those of this moment: for a time block, the time, date and weekday now, in its time zone.
5. The client opens the run ([UC-W9](uc-w9-view-run.md)).

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 2a | The status is `draft` or `invalid` | No run. The missing items and errors are listed, as in UC-W6 2a. |
| 2b | A service is revoked or disabled | No run. The answer says which service, as in UC-W6 2b. |
| 3a | A run of this workflow is waiting or running, by hand or from its trigger | No run. The user is told to wait for it to end (`409 run_in_progress`). This keeps a user from queuing many runs. |
| 4a | The server stops before the run starts | The queued run is dropped with the others ([3.5](../backend/runtime-flows.md#stopping-the-server)): its id is never found. |

A run by hand is not an event: it is not recorded as processed ([RG25](../data-model/business-rules.md#rg25)), so the trigger's own next event still runs.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-10 | First version: open question 1 answered for the manual run; on or off, one at a time (AREA-312). | Liam |
