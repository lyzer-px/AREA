# Question: audit log that an admin cannot change

- **Owner:** Lucas Boucher (admin)
- **Feature:** [ENG-ADMIN](../../requirements/features.md#eng-admin), admin area (roadmap [B17](../roadmap.md#task-b17))
- **Status:** open. Recommendation below, to confirm.
- **Brief:** [architecture questions](../architecture-questions.md)

## Question

Where does the audit log live, so that an admin cannot change the record of their own actions?

## Why it matters

[ENG-ADMIN](../../requirements/features.md#eng-admin) requires an audit log of admin actions. The log is worth little if the person it records can edit it. Anyone with write access to the database could edit the log, and an admin with that access is the case to defend against.

## Options

| Option | How it works | Trade-off |
| --- | --- | --- |
| Append-only table | The `admin_audit` table is writable only by the application's database role, which has insert and select rights, and no update or delete. Migrations use a separate role. | The app cannot edit the log. A database owner can still change it. |
| Hash-chained entries | Each entry stores the hash of the previous entry together with its own content. A check recomputes the chain. | Detects an edit after the fact. It does not prevent one. Needs a verification job. |
| External sink | Each entry is also written to a store the database cannot reach. | Strongest. Adds a service to run, which is out of scope for the MVP. |

## Recommendation

Use the append-only table with a restricted role now. Add hash chaining as a verification step when time allows. Keep the external sink as a documented option, not a delivered feature.

The admin area shows the log read-only, and it never offers an edit or delete action.

## Evidence to collect

| Check | Expect |
| --- | --- |
| Run UPDATE and DELETE on `admin_audit` with the application's role | Both are refused by the database. |
| Insert an entry, then change its content as the database owner | The hash check reports a broken chain at that entry. |
| Perform an admin action in the app | An entry appears, linked to the execution it concerns. |

## Decision

When the owner confirms, record the decision as an ADR, and link it from this brief.
