# UC-M5. Read the audit log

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
| Goal | Know who changed what in the admin area, and when. |
| Preconditions | The admin is signed in with the admin role. |
| Trigger | The admin opens the audit log. |
| Postconditions | Nothing changes. Entries can never be edited or deleted. |
| Traces to | X14 |

## Main flow

1. The admin opens the audit log.
2. They see every state-changing admin action, most recent first: who did it, what, to whom, and when.
3. They can filter by admin, by user and by action.
4. An entry links to the related run records, where there are some.

## Alternative flows

None.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
