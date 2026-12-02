# Persistence technology selection

| | |
|---|---|
| **Status** | Decided - evidence not collected, scoring not done |
| **Last updated** | 2026-12-01 |
| **Owner** | Jean-Marc |
| **Constraints** | [constraints](../../../requirements/constraints.md) |
| **Criteria** | [persistence](../../criteria/persistence.md) |
| **Decision** | [ADR 0002](../../../decisions/0002-postgresql.md) |

The database is decided: PostgreSQL ([ADR 0002](../../../decisions/0002-postgresql.md)). This page compares the options against the team's criteria. It adds the hosted option Supabase, and compares SQL with NoSQL. The decision does not change.

## Criteria

| Criterion | What we check |
| --- | --- |
| 1. Performance | Speed of reads and writes for workflows, subscriptions, and processed events. |
| 2. Relevance to the project | Quality of the official docs and the Go driver docs. How much effort the queries, the schema, and the migrations take for the team. Work to run the database in Docker Compose, as the [overview](../../../architecture/overview.md#goals) requires. Cost. |
| 3. Fit with the project's needs | JSON workflows, links between records, and unique rules for processed events. Required by the subject: roles, TLS, and protection of stored credentials. |

## Options

| Criterion | PostgreSQL, self-hosted | Supabase | MySQL or MariaDB | SQLite | MongoDB |
| --- | --- | --- | --- | --- | --- |
| 1. Performance | Fast for our load. Indexes on JSON fields. | The same PostgreSQL engine, with a connection pooler in front. | Fast for our load. | Very fast for one process. Not built for many concurrent writers. | Fast for documents. Joins across collections are slower (to verify). |
| 2. Relevance: easy to write | Standard SQL. JSONB needs some extra syntax. | Same SQL. Many extra APIs we would not use. | Standard SQL, close to PostgreSQL. | Simplest to start. No server to run. | Document query language. Relations are modelled by hand. |
| 2. Relevance: well documented | Excellent official docs. | Good docs, most of them about the platform. | Good official docs. | Good official docs. | Good official docs. |
| 2. Relevance: operations | One container, run by us. | Self-hosting runs a dozen services. Some managed features are missing when self-hosted. | One container. | No container needed. | One container. |
| 2. Relevance: cost | Free, run by us. | Free to start, then $25 a month in production (hosted). | Not checked. | Free. | Not checked. |
| 3. Needs: JSON, links, unique rules | JSONB for workflows. The database enforces links and unique rules. | The same as PostgreSQL. | Not checked. | Not checked. | Documents fit workflows. The application checks links and unique rules, with unique indexes. |
| 3. Needs: security | Roles, TLS, and row-level security. | Row-level security on PostgreSQL. Its own auth would replace ours. | Users, roles, and TLS. | No users or roles. Only file permissions. | Roles and TLS. |

## SQL versus NoSQL

Two families of databases fit the same data in different ways. The question is which fits AREA's data.

| Question | SQL, as in PostgreSQL | NoSQL, as in MongoDB |
| --- | --- | --- |
| Data shape | Tables with fixed columns, linked by keys. | Documents with their own fields, or key-value pairs. |
| Relations | Foreign keys and joins. The database checks them. | Embedded documents or references. The application checks them. |
| Consistency | Transactions across tables, with ACID rules. | Transactions across documents exist, but the model centres on one document (to verify). |
| Schema changes | Migrations: one SQL file per change. | Flexible. Old and new documents can coexist, so the application must read both. |
| Scaling | One primary server, with read replicas. Sharding needs extra work. | Sharding is part of the product. |
| Query language | SQL, one standard. | A query language of the product, with an aggregation pipeline. |
| Typical fit | Accounts, links between records, and unique rules. | Documents of varying shape, and very large volumes of simple records. |

What it means for AREA:

- Workflows are JSON documents ([ADR 0003](../../../decisions/0003-one-json-document-per-workflow.md)). PostgreSQL stores them in JSONB, so the document side is covered.
- Users, identities, sessions, subscriptions, and processed events need links and unique rules. PostgreSQL enforces them in the database. MongoDB does it with unique indexes and application code.
- The engine loads one workflow per query, so one document per workflow works in both.
- A relational database that also stores JSON covers both sides. This supports the decision.

MongoDB has moved on since the first comparison. MongoDB 9.0 is available, and Atlas offers SQL access through a dedicated cluster. Neither changes the conclusion above.

## Decision

PostgreSQL.

- **1. Performance:** fast enough for our load, with indexes on JSON fields.
- **2. Relevance to the project:** excellent official docs, standard SQL with a little extra syntax for JSONB, and one container in Docker Compose that we run ourselves.
- **3. Fit with the project's needs:** JSON workflows, links between records, unique rules, and roles and TLS for security.

The schema also needs what the requirements ask for: JSON documents for workflows, foreign keys between users and their data, and unique constraints so that a duplicate event is rejected. PostgreSQL covers all three.

Supabase is not chosen, for three reasons:

- Our goal is a full stack that starts with Docker Compose. Self-hosted Supabase runs about a dozen services, and some managed features are missing when it is self-hosted.
- Its auth would replace the sessions and the Google sign-in we design ([ADR 0010](../../../decisions/0010-server-side-sessions.md), [ADR 0011](../../../decisions/0011-google-sign-in-without-email-linking.md)).
- Its hosted plan costs money in production. Our data stays with us either way.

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

## Versions

- **Docker Compose runs PostgreSQL 19**, the latest major version, released on November 19, 2026. PostgreSQL 18 receives fixes, and PostgreSQL 14 reached end of life on November 12, 2026.
- The proof of concept used PostgreSQL 17.9.
- Supabase builds on PostgreSQL. Its self-hosted default image moved from PostgreSQL 15 to 17 in June 2026.

## Sources

- PostgreSQL release notes: <https://www.postgresql.org/docs/release/18.7.0/>
- MongoDB product updates, MongoDB 9.0 and Atlas: <https://www.mongodb.com/products/updates>
- Supabase hosted Postgres pricing: <https://supabase.com/solutions/hosted-postgres>
- Supabase self-hosting, managed features not available: <https://supabase.com/docs/guides/self-hosting>
- Self-hosting Supabase in 2026, a third-party guide: <https://encore.dev/articles/supabase-self-host>
- Supabase changelog, self-hosted default image: <https://supabase.com/changelog?tags=breaking-change>

## Open points

- Measured results for the proof of concept, not done yet.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-11-29 | First version, evaluated against performance, ease of writing and documentation. Open points resolved. | Liam |
| 2026-11-30 | Supabase and SQL versus NoSQL compared, PostgreSQL 19 chosen for Docker Compose, criteria reordered. | Liam |
| 2026-12-01 | Moved from `docs/study/persistence.md`. | Jean-Marc |
