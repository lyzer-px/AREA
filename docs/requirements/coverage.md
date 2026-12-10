# Coverage

| | |
|---|---|
| **Status** | Draft - to be reviewed by the whole team |
| **Last updated** | 2026-12-10 |
| **Owner** | Jean-Marc |
| **Constraints** | [constraints](constraints.md) |

This page says where each requirement is covered. The **Covered in** column names the page that says how it is met.

A requirement that [constraints](constraints.md) already states appears here by its ID only. The rest are written in full, because no other page lists them.

## Constraints

| Constraint | Covered in |
| --- | --- |
| [B2](constraints.md#b2), [B3](constraints.md#b3) | [HTTP API](../architecture/backend/http-api.md#the-openapi-description), [ADR 0019](../decisions/0019-openapi-generated-with-huma.md) |
| [B4](constraints.md#b4) | [UC-A2](../architecture/use-cases/uc-a2-confirm-account.md), [USERS](../architecture/data-model/data-dictionary.md#users), [ACCOUNT_TOKENS](../architecture/data-model/data-dictionary.md#account_tokens) |
| [B5](constraints.md#b5) | [signing in](../architecture/backend/runtime-flows.md#signing-in), [GOOGLE_IDENTITIES](../architecture/data-model/data-dictionary.md#google_identities) |
| [B6](constraints.md#b6), [D1](constraints.md#d1) | [connecting a service](../architecture/backend/runtime-flows.md#connecting), [SUBSCRIPTIONS](../architecture/data-model/data-dictionary.md#subscriptions), [tokens during a run](../architecture/backend/runtime-flows.md#tokens-during-a-run) |
| [B7](constraints.md#b7), [B8](constraints.md#b8), [D3](constraints.md#d3) | [detecting an Action](../architecture/backend/runtime-flows.md#detecting-an-action), [background work](../architecture/backend/runtime-flows.md#background-work), [TRIGGER_STATES](../architecture/data-model/data-dictionary.md#trigger_states), [PROCESSED_EVENTS](../architecture/data-model/data-dictionary.md#processed_events) |
| [B9](constraints.md#b9) | [UC-W3 structure rules](../architecture/use-cases/uc-w3-save-workflow.md#structure-rules), [glossary](../architecture/backend/README.md#glossary), [workflows and templates](../architecture/backend/class-model.md#workflows-and-templates) |
| [B10](constraints.md#b10) | [saving a workflow](../architecture/backend/runtime-flows.md#saving-a-workflow), [UC-W3 statuses](../architecture/use-cases/uc-w3-save-workflow.md#statuses) |
| [B13](constraints.md#b13) | [`/about.json`](../architecture/backend/http-api.md#aboutjson), [catalogue and services](../architecture/backend/class-model.md#catalogue-and-services) |
| [B14](constraints.md#b14) | [HOWTOCONTRIBUTE.md](../../HOWTOCONTRIBUTE.md) |
| [D5](constraints.md#d5) | [data model](../architecture/data-model/README.md) |
| [W3](constraints.md#w3), [W4](constraints.md#w4), [MO4](constraints.md#mo4) | [UC-A7](../architecture/use-cases/uc-a7-choose-language.md). The audit is [roadmap](../planning/roadmap.md) [D3](../planning/roadmap.md#task-d3) |
| [MO1](constraints.md#mo1) | [ADR 0006](../decisions/0006-flutter-mobile-client.md), [ADR 0007](../decisions/0007-github-actions-ci.md) |
| [MO3](constraints.md#mo3) | [UC-W5](../architecture/use-cases/uc-w5-list-workflows.md), [UC-W6](../architecture/use-cases/uc-w6-enable-disable-workflow.md), [UC-W8](../architecture/use-cases/uc-w8-run-history.md) |
| [O1](constraints.md#o1) | [README](../../README.md), [ADR 0001](../decisions/0001-go-server.md) |
| [O3](constraints.md#o3) | [ADR 0007](../decisions/0007-github-actions-ci.md), [testing](../development/testing.md#continuous-integration) |
| [X1](constraints.md#x1) to [X8](constraints.md#x8) | [features](features.md) |
| [X9](constraints.md#x9), [X10](constraints.md#x10) | [features](features.md), [health reporting](../planning/questions/health-reporting.md) |
| [X11](constraints.md#x11) to [X18](constraints.md#x18) | [features](features.md) |
| [X19](constraints.md#x19), [X20](constraints.md#x20) | [features](features.md), [decisions](../decisions/) |
| [X21](constraints.md#x21) to [X24](constraints.md#x24) | [features](features.md) |
| [X25](constraints.md#x25) to [X30](constraints.md#x30) | [features](features.md), [security](../architecture/backend/security.md) |
| [X31](constraints.md#x31) to [X35](constraints.md#x35) | [features](features.md), [UC-A12](../architecture/use-cases/uc-a12-delete-account.md) |

## Functional requirements

| ID | Level | Requirement | Covered in |
| --- | --- | --- | --- |
| <a id="f-04"></a>F-04 | MUST | Sign in with a passkey | [UC-A10](../architecture/use-cases/uc-a10-add-passkey.md), [UC-A11](../architecture/use-cases/uc-a11-sign-in-passkey.md), [PASSKEYS](../architecture/data-model/data-dictionary.md#passkeys) |
| <a id="f-06"></a>F-06 | MUST | Each service exposes Actions and REActions | [catalogue and services](../architecture/backend/class-model.md#catalogue-and-services), [services](../services/README.md) |
| <a id="f-08"></a>F-08 | MUST | Incomplete workflows are drafts that cannot run | [saving a workflow](../architecture/backend/runtime-flows.md#saving-a-workflow), [lifecycle of a workflow](../architecture/backend/runtime-flows.md#lifecycle-of-a-workflow) |
| <a id="f-09"></a>F-09 | MUST | Stop a run on failure and show a warning in the app | [from an event to a finished run](../architecture/backend/runtime-flows.md#from-an-event-to-a-finished-run), [lifecycle of a run](../architecture/backend/runtime-flows.md#lifecycle-of-a-run-and-its-steps) |
| <a id="f-10"></a>F-10 | MUST | Stop a workflow before it runs when access is revoked, and ask the user to reconnect | [tokens during a run](../architecture/backend/runtime-flows.md#tokens-during-a-run), [UC-X4](../architecture/use-cases/uc-x4-mark-revoked.md) |
| <a id="f-12"></a>F-12 | MUST | Time block: a periodic trigger, in minutes, hours, days, months, or years, integers only | [a time block is due](../architecture/backend/runtime-flows.md#a-time-block-is-due) |
| <a id="f-13"></a>F-13 | MUST | Visual web editor: drag and drop, linking with the mouse, invalid links blocked and red, data chosen from a picker | [UC-W2](../architecture/use-cases/uc-w2-map-data.md), [saving a workflow](../architecture/backend/runtime-flows.md#saving-a-workflow), [workflows and templates](../architecture/backend/class-model.md#workflows-and-templates) |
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
| 2026-12-08 | Links to the former flows, interfaces and workflow engine pages moved to the backend chapter and the use cases. | Jean-Marc |
| 2026-12-10 | Coverage rows for X19 to X35, the four features added at the MVP. | Liam |
