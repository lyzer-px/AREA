# Question: rollback after a migration

- **Owner:** Liam Lequet (release and secrets)
- **Feature:** [SYS-RELEASE](../../requirements/features.md#sys-release), rollback
- **Status:** open. Recommendation below, to confirm.
- **Brief:** [architecture questions](../architecture-questions.md)

## Question

Can a release roll back to the previous image after a migration has changed the database?

## Why it matters

[SYS-RELEASE](../../requirements/features.md#sys-release) requires a rollback when a post-deploy check fails. Migrations run on startup, so the previous image may not understand the new schema. Without a plan, a rollback can leave the app unable to start.

## Options

| Option | How it works | Trade-off |
| --- | --- | --- |
| Expand-and-contract | Each release only adds to the schema. A removal or rename happens in a later release, once no running image reads the old column. | Two releases for a rename or removal. The previous image keeps working. |
| Separate migration step, with a backup | Migrations run as their own step. A database backup is taken before each deployment. A rollback restores the backup. | A rollback loses writes made after the backup. The restore must be tested. |

## Recommendation

Use expand-and-contract for every schema change. Take a backup before each deployment as a safety net. The migration tool is Goose, as the [backend chapter](../../architecture/backend/project-structure.md) records.

Rule for the project: a migration must not break the image of the previous release.

## Evidence to collect

| Check | Expect |
| --- | --- |
| Apply a migration that adds a column, then run the previous image on the new schema | The previous image starts and serves its routes. |
| Rename a column over two releases, with expand-and-contract | Each release's image works against the schema it was built for. |
| Restore the backup taken before a deployment, then run the previous image | The image starts. The data matches the backup. |

## Decision

When the owner confirms, record the decision as an ADR, and link it from this brief.
