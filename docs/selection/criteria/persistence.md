# Persistence selection criteria

| | |
|---|---|
| **Status** | Draft - to be locked by the whole team before any scoring |
| **Last updated** | 2026-11-30 |
| **Owner** | Jean-Marc |
| **Rules** | See [README](README.md) (weights, scores, locking) |
| **Constraints** | [constraints](../../requirements/constraints.md) |

## Summary

| ID | Criterion | Weight | Traces to |
|---|---|---|---|
| [PC1](#pc1-data-integrity-weight-3) | Data integrity | 3 | [D3](../../requirements/constraints.md#d3), [D5](../../requirements/constraints.md#d5), [X16](../../requirements/constraints.md#x16) |
| [PC2](#pc2-workflow-model-fit-weight-3) | Workflow model fit | 3 | [D2](../../requirements/constraints.md#d2), [B9](../../requirements/constraints.md#b9), [B11](../../requirements/constraints.md#b11) |
| [PC3](#pc3-security-weight-3) | Security | 3 | [G6](../../requirements/constraints.md#g6), [D1](../../requirements/constraints.md#d1), [X13](../../requirements/constraints.md#x13) |
| [PC4](#pc4-concurrency-for-workers-weight-2) | Concurrency for workers | 2 | [B7](../../requirements/constraints.md#b7), [D4](../../requirements/constraints.md#d4) |
| <a id="pc5"></a>PC5 | *Withdrawn* (team experience, see below) | - | - |
| [PC6](#pc6-ecosystem-and-migrations-weight-2) | Ecosystem and migrations | 2 | [D6](../../requirements/constraints.md#d6), [BC4](backend.md#bc4-team-learning-cost-weight-3) |
| [PC7](#pc7-operations-fit-weight-1) | Operations fit | 1 | [D6](../../requirements/constraints.md#d6), T7, [P5](../../requirements/constraints.md#p5) |

Sum of weights: **14**. Maximum weighted total: **70**.

### Deliberately not a criterion

- **Team experience ([PC5](#pc5), withdrawn on 2026-11-30).** The team has used MySQL, PostgreSQL and SQLite (T8). Candidates drawn from these three would score about the same, so the criterion would not separate them. **Condition:** if a candidate nobody in the team has used is added (for example MongoDB), its learning cost is no longer measured anywhere, and this decision must be revisited.
- **Raw performance and scale.** AREA stores a few users, workflows and execution records. Any candidate handles this volume, so throughput would not separate them.

---

## PC1. Data integrity (weight 3)

**Question:** can the database itself guarantee that our data stays correct, even when the application has a bug or crashes mid-operation?

**Traces to:** [D3](../../requirements/constraints.md#d3) (an event must not be processed twice), [D5](../../requirements/constraints.md#d5) (the persistence model is defended), [X16](../../requirements/constraints.md#x16) (template import creates everything or nothing).

**Why weight 3:** duplicate events and half-written workflow runs are exactly the failures the subject asks us to prevent. A database that enforces this removes whole classes of bugs.

Sub-points to consider when scoring:
- ACID transactions, including several tables in one transaction
- foreign keys enforced by default
- unique constraints usable for event deduplication (e.g. unique `(hook_id, external_event_id)`)
- strict typing (a text value cannot silently land in an integer column)

| Score | Anchor |
|---|---|
| 1 | No multi-record transactions or no uniqueness constraints: integrity must be enforced in application code. |
| 3 | Transactions and constraints exist, but some are off by default, weakly typed, or limited (e.g. foreign keys disabled unless configured). |
| 5 | Full ACID transactions, foreign keys and unique constraints enforced by default, strict types. |

**Evidence to collect in the spike:** insert the same `(hook_id, event_id)` twice and record what happens; start a transaction across two tables, fail midway, and check nothing was written.

---

## PC2. Workflow model fit (weight 3)

**Question:** how naturally can we store and query workflows of variable length, their node configurations and their declared output keys?

**Traces to:** [D2](../../requirements/constraints.md#d2) (variable length, no structural maximum), [B9](../../requirements/constraints.md#b9) (trigger, reactions, one optional condition with two branches), [B11](../../requirements/constraints.md#b11) (declared keys per node type).

**Why weight 3:** the workflow model is the heart of the data design and must be defended at every milestone. A poor fit means awkward queries and fragile code for the whole project.

Two common shapes, which a candidate may support one or both of:
- **relational:** a `workflows` table and a `nodes` table (one row per node, with position and branch)
- **document:** one JSON document per workflow
- **hybrid:** relational structure plus JSON columns for node-specific configuration

| Score | Anchor |
|---|---|
| 1 | Only one shape is practical and it fits poorly (e.g. node configurations of different shapes forced into fixed columns). |
| 3 | One shape fits well; the other is possible but awkward (e.g. JSON stored as plain text, not queryable). |
| 5 | Both relational structure and native, indexable JSON columns are supported, so we can choose the shape per need. |

**Evidence to collect in the spike:** store one 4-reaction workflow with a condition; read it back in execution order; query "all workflows using service X".

---

## PC3. Security (weight 3)

**Question:** how well does the database help protect the data it holds, especially third-party tokens?

**Traces to:** [G6](../../requirements/constraints.md#g6) (selection must evaluate security), [D1](../../requirements/constraints.md#d1) (stores credentials and delegated tokens), [X13](../../requirements/constraints.md#x13) (administrators must not learn third-party tokens).

**Why weight 3:** a database dump of an AREA product contains access to users' Google, GitHub and Discord accounts. Security is also required explicitly in every selection document.

Sub-points to consider when scoring:
- users and roles with restricted permissions (the application does not connect as a superuser)
- column-level or extension-based encryption available, in addition to encrypting tokens in the application
- TLS support for client connections
- network exposure: runs as a server that can stay on a private Docker network, or as a file the application opens
- history of known vulnerabilities and patch speed

| Score | Anchor |
|---|---|
| 1 | No user or role model, no encryption support, data readable by anyone with file access. |
| 3 | Basic users and permissions; encryption only at the application level or through third-party tools. |
| 5 | Fine-grained roles and permissions, encryption functions or extensions available, TLS, mature security record. |

**Evidence to collect in the spike:** create a restricted application user and check it cannot drop tables; check what a plain dump of a token column reveals.

---

## PC4. Concurrency for workers (weight 2)

**Question:** can several hook workers and the HTTP server read and write at the same time without blocking each other or corrupting data?

**Traces to:** [B7](../../requirements/constraints.md#b7) (hooks run in the background, next to the API), [D4](../../requirements/constraints.md#d4) (execution history is written continuously).

**Why weight 2:** hooks and API requests will write at the same time from the start. It matters, but our volume is small, so moderate support is enough.

| Score | Anchor |
|---|---|
| 1 | One writer at a time for the whole database; concurrent writes fail or wait. |
| 3 | Concurrent writes work, but there is no built-in way for workers to claim jobs without conflicts. |
| 5 | Row-level locking and a job-claiming pattern (e.g. `SELECT ... FOR UPDATE SKIP LOCKED`), so the database can serve as a simple work queue. |

**Evidence to collect in the spike:** two processes inserting execution records at the same time for a few seconds; record errors or waits.

---

## PC6. Ecosystem and migrations (weight 2)

**Question:** how good are the drivers, query tools and migration tools in the backend languages we are considering?

**Traces to:** [D6](../../requirements/constraints.md#d6) (schema changes applied reproducibly), [BC4](backend.md#bc4-team-learning-cost-weight-3) (team learning cost on the backend side).

**Why weight 2:** migrations run on every deployment and every fresh clone. Good tooling saves time, but most databases have something usable.

| Score | Anchor |
|---|---|
| 1 | Unmaintained drivers in our candidate languages; no migration tool, schema changes applied by hand. |
| 3 | Maintained drivers; migration tools exist but are generic or need extra setup. |
| 5 | Mature drivers in every candidate backend language, several maintained migration tools, migrations run automatically at start-up. |

**Evidence to collect in the spike:** steps and tools needed to set up one migration that creates a table and runs automatically when the stack starts.

---

## PC7. Operations fit (weight 1)

**Question:** how easy is the database to run in our Docker Compose stack and on our small Azure VM?

**Traces to:** [D6](../../requirements/constraints.md#d6) (runs in a container in Docker Compose), T7 (amd64 and arm64), [P5](../../requirements/constraints.md#p5) (small VM on limited student credit).

**Why weight 1:** the common candidates all have official images. This separates close candidates but should never decide alone.

| Score | Anchor |
|---|---|
| 1 | No official image or no arm64 support; high memory use; no standard backup tool. |
| 3 | Official multi-architecture image; moderate memory use; backup possible with some scripting. |
| 5 | Official multi-architecture image, low memory use at idle, standard dump and restore tools usable from one command. |

**Evidence to collect in the spike:** idle memory (`docker stats`); commands needed to dump and restore the spike database.

---

## Scoring sheet template

Copy into `docs/selection/scoring/persistence/<member>.md` and fill alone.

| Criterion | Weight | Candidate A | Candidate B | Candidate C |
|---|---|---|---|---|
| [PC1](#pc1-data-integrity-weight-3) Data integrity | 3 | | | |
| [PC2](#pc2-workflow-model-fit-weight-3) Workflow model fit | 3 | | | |
| [PC3](#pc3-security-weight-3) Security | 3 | | | |
| [PC4](#pc4-concurrency-for-workers-weight-2) Concurrency for workers | 2 | | | |
| [PC6](#pc6-ecosystem-and-migrations-weight-2) Ecosystem and migrations | 2 | | | |
| [PC7](#pc7-operations-fit-weight-1) Operations fit | 1 | | | |
| **Weighted total (/70)** | | | | |

Below the table, one line per score explaining it and pointing to its evidence.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-11-30 | First draft: 7 criteria proposed, PC5 (team experience) withdrawn, weights confirmed by Jean-Marc. | Jean-Marc |
| 2026-12-02 | Scoring sheets moved to `scoring/persistence/<member>.md`. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
