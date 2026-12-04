# UC-M1. Inspect users and their workflows

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-04 |
| **Owner** | Jean-Marc |
| **Group** | [Administration](README.md#administration) |
| **Requirements** | [constraints](../../requirements/constraints.md), [features](../../requirements/features.md) |

## Summary

| Field | Content |
|---|---|
| Actor | Admin |
| Clients | Web |
| Goal | Understand a user's situation, for support or moderation. |
| Preconditions | The admin is signed in with the admin role. |
| Trigger | The admin opens the admin area. |
| Postconditions | Nothing changes. Delegated tokens are never shown, even to an admin. |
| Traces to | X11, X13 |

## Main flow

1. The admin opens the admin area.
2. They search the users by username or email.
3. They open a user, and see their account state, linked identities, connected services with their status, and workflows with their runs.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 1a | A user without the admin role opens the admin area | They are refused. |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
