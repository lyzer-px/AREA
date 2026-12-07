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
| [B2](constraints.md#b2), [B3](constraints.md#b3) | [interfaces](../architecture/interfaces.md#http-routes-mvp), [ADR 0005](../decisions/0005-gin-http-framework.md) |
| [B4](constraints.md#b4) | [flows](../architecture/flows.md#confirming-an-account), [USERS](../architecture/data-model/data-dictionary.md#users), [ACCOUNT_TOKENS](../architecture/data-model/data-dictionary.md#account_tokens) |
| [B5](constraints.md#b5) | [flows](../architecture/flows.md#signing-in), [GOOGLE_IDENTITIES](../architecture/data-model/data-dictionary.md#google_identities) |
| [B6](constraints.md#b6), [D1](constraints.md#d1) | [flows](../architecture/flows.md#subscribing-to-a-service), [SUBSCRIPTIONS](../architecture/data-model/data-dictionary.md#subscriptions), [workflow-engine](../architecture/workflow-engine.md#access) |
| [B7](constraints.md#b7), [B8](constraints.md#b8), [D3](constraints.md#d3) | [flows](../architecture/flows.md#running-a-workflow), [TRIGGER_STATES](../architecture/data-model/data-dictionary.md#trigger_states), [PROCESSED_EVENTS](../architecture/data-model/data-dictionary.md#processed_events) |
| [B9](constraints.md#b9) | [UC-W3 structure rules](../architecture/use-cases/uc-w3-save-workflow.md#structure-rules), [glossary](../architecture/backend/README.md#glossary), [workflow-engine](../architecture/workflow-engine.md#workflow-model) |
| [B10](constraints.md#b10) | [flows](../architecture/flows.md#saving-a-workflow), [workflow-engine](../architecture/workflow-engine.md#errors) |
| [B13](constraints.md#b13) | [interfaces](../architecture/interfaces.md#service-discovery) |
| [B14](constraints.md#b14) | [HOWTOCONTRIBUTE.md](../../HOWTOCONTRIBUTE.md) |
| [D5](constraints.md#d5) | [data model](../architecture/data-model/README.md) |
| [W3](constraints.md#w3), [W4](constraints.md#w4), [MO4](constraints.md#mo4) | [UC-A7](../architecture/use-cases/uc-a7-choose-language.md). The audit is [roadmap](../planning/roadmap.md) [D3](../planning/roadmap.md#task-d3) |
| [MO1](constraints.md#mo1) | [ADR 0006](../decisions/0006-flutter-mobile-client.md), [ADR 0007](../decisions/0007-github-actions-ci.md) |
| [MO3](constraints.md#mo3) | [flows](../architecture/flows.md#screens) |
| [O1](constraints.md#o1) | [README](../../README.md), [ADR 0001](../decisions/0001-go-server.md) |
| [O3](constraints.md#o3) | [ADR 0007](../decisions/0007-github-actions-ci.md), [testing](../development/testing.md#continuous-integration) |
| [X1](constraints.md#x1) to [X8](constraints.md#x8) | [features](features.md) |
| [X9](constraints.md#x9), [X10](constraints.md#x10) | [features](features.md), [health reporting](../planning/questions/health-reporting.md) |
| [X11](constraints.md#x11) to [X18](constraints.md#x18) | [features](features.md) |

## Functional requirements

| ID | Level | Requirement | Covered in |
| --- | --- | --- | --- |
| <a id="f-04"></a>F-04 | MUST | Sign in with a passkey | [UC-A10](../architecture/use-cases/uc-a10-add-passkey.md), [UC-A11](../architecture/use-cases/uc-a11-sign-in-passkey.md), [PASSKEYS](../architecture/data-model/data-dictionary.md#passkeys) |
| <a id="f-06"></a>F-06 | MUST | Each service exposes Actions and REActions | [interfaces](../architecture/interfaces.md#service-adapter), [services](../services/README.md) |
| <a id="f-08"></a>F-08 | MUST | Incomplete workflows are drafts that cannot run | [flows](../architecture/flows.md#saving-a-workflow), [workflow-engine](../architecture/workflow-engine.md#errors) |
| <a id="f-09"></a>F-09 | MUST | Stop a run on failure and show a warning in the app | [flows](../architecture/flows.md#running-a-workflow), [workflow-engine](../architecture/workflow-engine.md#run-outcomes) |
| <a id="f-10"></a>F-10 | MUST | Stop a workflow before it runs when access is revoked, and ask the user to reconnect | [flows](../architecture/flows.md#revoked-access), [workflow-engine](../architecture/workflow-engine.md#access) |
| <a id="f-12"></a>F-12 | MUST | Time block: a periodic trigger, in minutes, hours, days, months, or years, integers only | [workflow-engine](../architecture/workflow-engine.md#time-block) |
| <a id="f-13"></a>F-13 | MUST | Visual web editor: drag and drop, linking with the mouse, invalid links blocked and red, data chosen from a picker | [flows](../architecture/flows.md#choosing-data-in-the-editor), [flows](../architecture/flows.md#saving-a-workflow), [interfaces](../architecture/interfaces.md#workflow-and-nodes) |
| <a id="f-15"></a>F-15 | MUST | iOS app, built from day 1 (team choice) | [ADR 0006](../decisions/0006-flutter-mobile-client.md), [ADR 0007](../decisions/0007-github-actions-ci.md) |

## Documentation requirements

| ID | Level | Requirement | Covered in |
| --- | --- | --- | --- |
| <a id="d-01"></a>D-01 | MUST | README: setup, operation, public API | [README.md](../../README.md) |
| <a id="d-03"></a>D-03 | MUST | Technical docs: workflow model and failure semantics, requirement coverage, decisions with alternatives | [docs](../README.md) |
| <a id="d-04"></a>D-04 | MUST | Three technology selection documents: front-end, back-end, persistence | [front-end](../selection/studies/front-end/README.md), [back-end](../selection/studies/back-end/README.md), [persistence](../selection/studies/persistence/README.md). Evidence pending in [poc-evidence](../planning/poc-evidence.md) |
| <a id="d-06"></a>D-06 | MUST | Post-mortem | [roadmap](../planning/roadmap.md) [D4](../planning/roadmap.md#task-d4) |
| <a id="d-07"></a>D-07 | MUST | Each member explains one architectural decision they contributed to | [roadmap](../planning/roadmap.md) [D5](../planning/roadmap.md#task-d5) |

IDs missing from the sequences were replaced by a constraint. They are not reused.

The work that meets each requirement is in the [roadmap](../planning/roadmap.md).

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-11-29 | First version of the requirements page, aligned with the plan, the board and the ADRs. | Liam |
| 2026-11-30 | Open architecture points decided and recorded as ADRs. | Liam |
| 2026-12-01 | Moved from `docs/architecture/requirements.md`. Requirements already stated in the constraints are listed by ID only. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
