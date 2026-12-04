# Architecture questions

Each member identifies at least one significant technical question to investigate. Each question is linked to the member's additional feature. When the team decides an answer, the decision is recorded as an ADR in [decisions/](../decisions/). Each question has a brief in [questions/](questions/), with the options, a recommendation, and the evidence that will settle it.

## Liam Lequet: release and secrets

**Question:** Can a release roll back to the previous image after a migration has changed the database?

**Why it matters:** [SYS-RELEASE](../requirements/features.md#sys-release) requires a rollback when a post-deploy check fails. Migrations run on startup, so the previous image may not understand the new schema.

**Options to investigate:**

- Expand-and-contract migrations: each release only adds to the schema, and removals happen in a later release.
- Migrations as a separate step, with a database backup taken before each deployment.

**Status:** open.

## Jean-Marc Guigonon KOTTIN: health

**Question:** How do we report the state of the hooks and the auth providers within one second, without adding load to them?

**Why it matters:** [SYS-HEALTH](../requirements/features.md#sys-health) sets a one-second bound and forbids exposing secrets. Calling each external provider on every health request would break the bound and add load to the providers.

**Options to investigate:**

- Cache each provider's last known state, refreshed in the background.
- Report only local state, such as whether each hook is running and when it last received an event. Check providers on a schedule.

**Status:** open.

## Lucas Boucher: admin

**Question:** Where does the audit log live, so that an admin cannot change the record of their own actions?

**Why it matters:** [ENG-ADMIN](../requirements/features.md#eng-admin) requires an audit log of admin actions. Anyone with write access to the database could edit the log.

**Options to investigate:**

- An append-only table, where the application's database user can insert but not update or delete.
- Hash-chained entries, where each entry includes the hash of the previous one, so any edit breaks the chain.

**Status:** open.

## Edouard Silvestre: templates

**Question:** How do we version the workflow JSON, so that a template shared today still imports after the node types change?

**Why it matters:** [ENG-TEMPLATES](../requirements/features.md#eng-templates) requires a documented, versioned format. Node types will change during the project, and each workflow is stored as one JSON document ([ADR 0003](../decisions/0003-one-json-document-per-workflow.md)).

**Options to investigate:**

- A `version` field in the JSON, with a conversion step for each older version.
- Store the node types the template was built with, and reject unknown ones with a clear error.

**Status:** open.
