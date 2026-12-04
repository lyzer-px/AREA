# UC-W10. See failures and warnings

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-04 |
| **Owner** | Jean-Marc |
| **Group** | [Workflows](README.md#workflows) |
| **Requirements** | [constraints](../../requirements/constraints.md), [features](../../requirements/features.md) |

## Summary

| Field | Content |
|---|---|
| Actor | User |
| Other actors | Clock (the runs happen without the user) |
| Clients | Web, mobile |
| Goal | Know when a workflow failed or needs attention, without watching it. |
| Preconditions | The user owns workflows. |
| Trigger | A run fails or is stopped, or a service is revoked. |
| Postconditions | No email is sent for failures: they are shown in the app only. |
| Traces to | D4 |

## Main flow

1. A run fails or is stopped, or access to a service is revoked.
2. If the app is open, a notice appears at once.
3. Otherwise, the notices not yet seen are shown at the next sign-in.
4. The user opens a notice, which leads to the run ([UC-W9](uc-w9-view-run.md)) or to the reconnect action ([UC-S4](uc-s4-reconnect-service.md)).
5. The notice is marked as seen.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 4a | The user dismisses the notice | It is marked as seen, and the run stays in the history. |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
