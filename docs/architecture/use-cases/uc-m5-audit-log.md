# UC-M5. Read the audit log

| | |
|---|---|
| **Status** | Validated on 2026-12-07 |
| **Last updated** | 2026-12-07 |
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
| Traces to | [X14](../../requirements/constraints.md#x14) |

## Inputs

```json
{
  "filters": {
    "admin": "u_1",
    "user": "u_42",
    "action": "ban_user"
  },
  "page": 1
}
```

## Outputs

```json
{
  "entries": [
    {
      "id": "aud_88",
      "at": "2026-12-04T10:15:00Z",
      "admin": {
        "id": "u_1",
        "username": "admin"
      },
      "action": "ban_user",
      "target": {
        "id": "u_42",
        "username": "jmk"
      },
      "reason": "Spam through Discord reactions",
      "run_ids": [
        "run_301"
      ]
    }
  ],
  "next_page": null
}
```

## Main flow

1. The admin opens the audit log.
2. They see every state-changing admin action, most recent first: who did it, what, to whom, and when.
3. They can filter by admin, by user and by action.
4. An entry links to the related run records, where there are some. Those run records are kept as long as the entry, past the usual 15 days ([UC-W8](uc-w8-run-history.md#retention)), because they are the evidence for the action.

## Alternative flows

| Step | When | What happens |
|---|---|---|
| 4a | A linked run record no longer exists, because the user's account was deleted | The entry stays, with the run id and the copied usernames. The link says the run is no longer available. |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | First version. | Jean-Marc |
| 2026-12-04 | Inputs and outputs added. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-04 | Data changes added. | Jean-Marc |
| 2026-12-05 | Data changes removed: the pages keep inputs and outputs only. | Jean-Marc |
| 2026-12-07 | Validated. Run records linked from an audit entry are kept as long as the entry. | Jean-Marc |
