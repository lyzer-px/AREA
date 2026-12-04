# UC-W5. List my workflows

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
| Clients | Web, mobile |
| Goal | See all my workflows and their state at a glance. |
| Preconditions | The user is signed in. |
| Trigger | The user opens the workflows page, which is the home page after sign-in. |
| Postconditions | Nothing changes. |
| Traces to | MO3 |

## Main flow

1. The user opens the workflows page.
2. The client asks the server for the user's workflows.
3. The client shows each one with its name, trigger, state (enabled, disabled or draft), last run outcome, and any notice such as "Reconnect GitHub".

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 3a | The user has no workflow | The page explains how to create one, or to start from a template ([UC-T1](uc-t1-browse-templates.md)). On mobile, it says workflows are created on the web. |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
