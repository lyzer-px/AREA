# Persistence technology selection

The database is decided: PostgreSQL ([ADR 0002](../decisions/0002-postgresql.md)). This page compares the options against the team's criteria.

## Criteria

| Criterion | What we check |
| --- | --- |
| Performance | Speed of reads and writes for workflows, subscriptions, and processed events. |
| Easy to write | How much effort the queries, the schema, and the migrations take. |
| Well documented | Quality of the official docs and the Go driver docs. |
| Security | Required by the subject. Roles, TLS, and protection of stored credentials. |

## Options

| Criterion | PostgreSQL | MySQL or MariaDB | SQLite | MongoDB |
| --- | --- | --- | --- | --- |
| Performance | Fast for our load. Indexes on JSON fields. | Fast for our load. | Very fast for one process. Not built for many concurrent writers. | Fast for documents. Joins across collections are slower (to verify). |
| Easy to write | Standard SQL. JSONB needs some extra syntax. | Standard SQL, close to PostgreSQL. | Simplest to start. No server to run. | Document query language. Relations are modelled by hand. |
| Well documented | Excellent official docs. | Good official docs. | Good official docs. | Good official docs. |
| Security | Roles, TLS, and row-level security. | Users, roles, and TLS. | No users or roles. Only file permissions. | Roles and TLS. |

## Decision

PostgreSQL.

- **Performance:** fast enough for our load, with indexes on JSON fields.
- **Well documented:** excellent official docs.
- **Easy to write:** standard SQL. JSONB needs slightly more syntax.
- **Security:** roles, TLS, and row-level security.

The schema also needs what the requirements ask for: JSON documents for workflows, foreign keys between users and their data, and unique constraints so that a duplicate event is rejected. PostgreSQL covers all three.

Trade-off: one more container in Docker Compose, and a migration step on every schema change.

## Evidence

Not done yet. The planned proof of concept is a short Go program that:

1. Stores a workflow as JSON and reads it back, timing the read.
2. Inserts the same event twice for one workflow, and shows that the second insert is rejected.
3. Records the time and line count to write the queries.

Results are added to the table above.

## Libraries and rules

- **Encryption at rest:** AES-256-GCM for each stored credential. The key comes from the `AREA_ENCRYPTION_KEY` environment variable. It never goes into the database or the repository.
- **Migrations:** `golang-migrate`, with the SQL files in `server/migrations/`.

## Open points

- Measured results for the proof of concept, not done yet.
