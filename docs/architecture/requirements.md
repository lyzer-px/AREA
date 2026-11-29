# Requirements

Every requirement below comes from the Epitech subject. The **Covered in** column names the page that documents it. A **Gap** has no page yet, or the page does not yet say how the requirement is met.

## Functional requirements

| ID | Level | Requirement | Covered in |
| --- | --- | --- | --- |
| F-01 | MUST | Create an account and confirm it by email | [flows](flows.md#confirming-an-account) |
| F-02 | MUST | Sign in with username and password | [persistence](persistence.md#tables) |
| F-03 | MUST | Sign in with Google (OpenID Connect) | [persistence](persistence.md#tables). Gap: no sign-in flow yet |
| F-04 | MUST | Sign in with a passkey | [persistence](persistence.md#tables). Gap: no sign-in flow yet |
| F-05 | MUST | Subscribe to services with OAuth 2.0, keeping delegated credentials for unattended hooks | [persistence](persistence.md#tables), [workflow-engine](workflow-engine.md#access). Gap: no subscription flow yet |
| F-06 | MUST | Each service exposes Actions and REActions | [interfaces](interfaces.md#service-adapter), [services](../services/README.md) |
| F-07 | MUST | Build workflows: a trigger, a chain of reactions, and at most one condition | [overview](overview.md#glossary), [workflow-engine](workflow-engine.md#workflow-model) |
| F-08 | MUST | Validate workflows on save. Incomplete workflows are drafts that cannot run | [flows](flows.md#saving-a-workflow), [workflow-engine](workflow-engine.md#errors) |
| F-09 | MUST | Stop a run on failure and show a warning in the app | [flows](flows.md#running-a-workflow), [workflow-engine](workflow-engine.md#run-outcomes) |
| F-10 | MUST | Stop a workflow before it runs when access is revoked, and ask the user to reconnect | [flows](flows.md#revoked-access), [workflow-engine](workflow-engine.md#access) |
| F-11 | MUST | Detect Actions without an open client, and never run the same event twice | [flows](flows.md#running-a-workflow), [persistence](persistence.md#tables) |
| F-12 | MUST | Time block: a periodic trigger, in minutes, hours, days, months, or years, integers only | [workflow-engine](workflow-engine.md#time-block) |
| F-13 | MUST | Visual web editor: drag and drop, linking with the mouse, invalid links blocked and red, data chosen from a picker | [flows](flows.md#saving-a-workflow), [interfaces](interfaces.md#workflow-and-nodes). Gap: the picker screen is not specified yet |
| F-14 | MUST | Mobile app lists, enables, disables, and monitors workflows. Building is out of scope | [flows](flows.md#screens) |
| F-15 | MUST | Android and iOS apps. The subject lists iOS as a bonus; the team builds it from day 1 | [ADR 0006](../decisions/0006-flutter-mobile-client.md), [ADR 0007](../decisions/0007-github-actions-ci.md) |
| F-16 | MUST | Service discovery endpoint that lists services, Actions, and REActions | [interfaces](interfaces.md#service-discovery) |
| F-17 | MUST | OpenAPI description served by the server, with a test that fails when it disagrees with the code | [interfaces](interfaces.md#http-routes-mvp), [ADR 0005](../decisions/0005-gin-http-framework.md) |

## Additional features (selected)

| ID | Feature | Covered in |
| --- | --- | --- |
| AF-01 | SYS-RELEASE: release automation | [features](../planning/features.md) |
| AF-02 | SYS-SECRETS: secrets management | [features](../planning/features.md) |
| AF-03 | SYS-HEALTH: server health checks | [features](../planning/features.md), [health reporting](../planning/questions/health-reporting.md) |
| AF-04 | ENG-ADMIN: admin area | [features](../planning/features.md) |
| AF-05 | ENG-TEMPLATES: shareable workflows | [features](../planning/features.md) |

## Technical requirements

| ID | Level | Requirement | Covered in |
| --- | --- | --- | --- |
| T-01 | MUST | The full stack starts with Docker Compose, and the server and web client are reachable locally | [README](../../README.md), [ADR 0001](../decisions/0001-go-server.md) |
| T-02 | MUST | Both clients are usable in at least two languages | [overview](overview.md#clients) |
| T-03 | MUST | Both clients meet WCAG AA | [overview](overview.md#clients). The audit is D-05 |
| T-04 | MUST | CI runs the linter, the tests, and the build on every contribution | [ADR 0007](../decisions/0007-github-actions-ci.md), [testing](../development/testing.md#continuous-integration) |

## Documentation requirements

| ID | Level | Requirement | Covered in |
| --- | --- | --- | --- |
| D-01 | MUST | README: setup, operation, public API | [README.md](../../README.md) |
| D-02 | MUST | HOWTOCONTRIBUTE: how to extend services, Actions, REActions, and workflow nodes | [HOWTOCONTRIBUTE.md](../../HOWTOCONTRIBUTE.md) |
| D-03 | MUST | Technical docs: workflow model and failure semantics, persistence model, requirement coverage, decisions with alternatives | This folder |
| D-04 | MUST | Three technology selection documents: front-end, back-end, persistence | [front-end](../study/front-end.md), [back-end](../study/back-end.md), [persistence](../study/persistence.md). Evidence pending in [poc-evidence](../planning/poc-evidence.md) |
| D-05 | MUST | Accessibility audit report for both clients | Gap |
| D-06 | MUST | Post-mortem | Gap |
| D-07 | MUST | Each member explains one architectural decision they contributed to | Gap |

The gaps are the next work to plan.
