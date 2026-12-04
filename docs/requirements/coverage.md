# Coverage

| | |
|---|---|
| **Status** | Draft - to be reviewed by the whole team |
| **Last updated** | 2026-12-01 |
| **Owner** | Jean-Marc |
| **Constraints** | [constraints](constraints.md) |

This page says where each requirement is covered. The **Covered in** column names the page that says how it is met.

A requirement that [constraints](constraints.md) already states appears here by its ID only. The rest are written in full, because no other page lists them.

## Constraints

| Constraint | Covered in |
| --- | --- |
| B2, B3 | [interfaces](../architecture/interfaces.md#http-routes-mvp), [ADR 0005](../decisions/0005-gin-http-framework.md) |
| B4 | [flows](../architecture/flows.md#confirming-an-account), [persistence](../architecture/persistence.md#tables) |
| B5 | [flows](../architecture/flows.md#signing-in), [persistence](../architecture/persistence.md#tables) |
| B6, D1 | [flows](../architecture/flows.md#subscribing-to-a-service), [persistence](../architecture/persistence.md#tables), [workflow-engine](../architecture/workflow-engine.md#access) |
| B7, B8, D3 | [flows](../architecture/flows.md#running-a-workflow), [persistence](../architecture/persistence.md#tables) |
| B9 | [overview](../architecture/overview.md#glossary), [workflow-engine](../architecture/workflow-engine.md#workflow-model) |
| B10 | [flows](../architecture/flows.md#saving-a-workflow), [workflow-engine](../architecture/workflow-engine.md#errors) |
| B13 | [interfaces](../architecture/interfaces.md#service-discovery) |
| B14 | [HOWTOCONTRIBUTE.md](../../HOWTOCONTRIBUTE.md) |
| D5 | [persistence](../architecture/persistence.md) |
| W3, W4, MO4 | [overview](../architecture/overview.md#clients). The audit is [roadmap](../planning/roadmap.md) D3 |
| MO1 | [ADR 0006](../decisions/0006-flutter-mobile-client.md), [ADR 0007](../decisions/0007-github-actions-ci.md) |
| MO3 | [flows](../architecture/flows.md#screens) |
| O1 | [README](../../README.md), [ADR 0001](../decisions/0001-go-server.md) |
| O3 | [ADR 0007](../decisions/0007-github-actions-ci.md), [testing](../development/testing.md#continuous-integration) |
| X1 to X8 | [features](features.md) |
| X9, X10 | [features](features.md), [health reporting](../planning/questions/health-reporting.md) |
| X11 to X18 | [features](features.md) |

## Functional requirements

| ID | Level | Requirement | Covered in |
| --- | --- | --- | --- |
| F-04 | MUST | Sign in with a passkey | [flows](../architecture/flows.md#signing-in), [persistence](../architecture/persistence.md#tables) |
| F-06 | MUST | Each service exposes Actions and REActions | [interfaces](../architecture/interfaces.md#service-adapter), [services](../services/README.md) |
| F-08 | MUST | Incomplete workflows are drafts that cannot run | [flows](../architecture/flows.md#saving-a-workflow), [workflow-engine](../architecture/workflow-engine.md#errors) |
| F-09 | MUST | Stop a run on failure and show a warning in the app | [flows](../architecture/flows.md#running-a-workflow), [workflow-engine](../architecture/workflow-engine.md#run-outcomes) |
| F-10 | MUST | Stop a workflow before it runs when access is revoked, and ask the user to reconnect | [flows](../architecture/flows.md#revoked-access), [workflow-engine](../architecture/workflow-engine.md#access) |
| F-12 | MUST | Time block: a periodic trigger, in minutes, hours, days, months, or years, integers only | [workflow-engine](../architecture/workflow-engine.md#time-block) |
| F-13 | MUST | Visual web editor: drag and drop, linking with the mouse, invalid links blocked and red, data chosen from a picker | [flows](../architecture/flows.md#choosing-data-in-the-editor), [flows](../architecture/flows.md#saving-a-workflow), [interfaces](../architecture/interfaces.md#workflow-and-nodes) |
| F-15 | MUST | iOS app, built from day 1 (team choice) | [ADR 0006](../decisions/0006-flutter-mobile-client.md), [ADR 0007](../decisions/0007-github-actions-ci.md) |

## Documentation requirements

| ID | Level | Requirement | Covered in |
| --- | --- | --- | --- |
| D-01 | MUST | README: setup, operation, public API | [README.md](../../README.md) |
| D-03 | MUST | Technical docs: workflow model and failure semantics, requirement coverage, decisions with alternatives | [docs](../README.md) |
| D-04 | MUST | Three technology selection documents: front-end, back-end, persistence | [front-end](../selection/studies/front-end/README.md), [back-end](../selection/studies/back-end/README.md), [persistence](../selection/studies/persistence/README.md). Evidence pending in [poc-evidence](../planning/poc-evidence.md) |
| D-06 | MUST | Post-mortem | [roadmap](../planning/roadmap.md) D4 |
| D-07 | MUST | Each member explains one architectural decision they contributed to | [roadmap](../planning/roadmap.md) D5 |

IDs missing from the sequences were replaced by a constraint. They are not reused.

The work that meets each requirement is in the [roadmap](../planning/roadmap.md).

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-11-29 | First version of the requirements page, aligned with the plan, the board and the ADRs. | Liam |
| 2026-11-30 | Open architecture points decided and recorded as ADRs. | Liam |
| 2026-12-01 | Moved from `docs/architecture/requirements.md`. Requirements already stated in the constraints are listed by ID only. | Jean-Marc |
