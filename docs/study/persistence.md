# Persistence technology selection

The database is decided: PostgreSQL ([ADR 0002](../decisions/0002-postgresql.md)). This page records the options compared, the criteria, and the evidence still missing.

## Criteria

| Criterion | Why it matters for AREA |
| --- | --- |
| Workflow documents | Each workflow is one JSON document. |
| Relations | Users, linked identities, passkeys, subscriptions, and processed events reference each other. |
| Unique constraints | `processed_events` must reject a duplicate event for the same workflow. |
| Transactions | Saving a workflow and its status must succeed or fail together. |
| Security | Roles, TLS, and access control protect stored credentials. |
| Container and Go support | The database runs in Docker Compose and is reached from Go. |

## Options

| Criterion | PostgreSQL | MySQL or MariaDB | SQLite | MongoDB |
| --- | --- | --- | --- | --- |
| Workflow documents | JSONB, with indexes on fields. | JSON type, with more limited indexing (to verify). | JSON functions in a single file. | Native documents. |
| Relations | Strong, with foreign keys. | Strong, with foreign keys. | Strong, with foreign keys. | Weak. References are modelled by hand. |
| Unique constraints | Unique and partial unique indexes. | Unique indexes. | Unique indexes. | Unique indexes. |
| Transactions | Full ACID. | ACID with InnoDB. | ACID, one writer at a time. | Multi-document transactions on replica sets (to verify). |
| Several services at once | Built for many clients. | Built for many clients. | Not built for many concurrent writers. | Built for many clients. |
| Go support | Mature drivers. | Mature drivers. | Available. | Official driver. |
| Container | Official image. | Official image. | No server. Runs inside the app. | Official image. |
| Security | Roles, TLS, and row-level security. | Users, roles, and TLS. | No users or roles. Only file permissions. | Roles and TLS. |

## Decision

PostgreSQL. The reasons:

- JSONB stores each workflow document and still allows indexes.
- Relations and foreign keys hold users, subscriptions, and events together.
- Unique constraints give the idempotency that `processed_events` needs.

The trade-off is one more container in Docker Compose, and a migration step on every schema change.

## Evidence

Not done yet. The planned proof of concept is a short Go program that:

1. Stores a workflow as JSON.
2. Inserts the same event twice for one workflow, and shows that the second insert is rejected.

## Open points

- Encryption at rest, and where the encryption key lives.
- Migration tool.
