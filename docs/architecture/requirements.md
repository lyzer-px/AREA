# Requirements

Every requirement below comes from the Epitech subject. The **Covered in** column names the page or ticket that handles it. A **Gap** has no page and no ticket yet.

## Functional requirements

| ID | Level | Requirement | Covered in |
| --- | --- | --- | --- |
| F-01 | MUST | Create an account and confirm it by email | Gap |
| F-02 | MUST | Sign in with username and password | [persistence](persistence.md#tables), ticket AREA-8 |
| F-03 | MUST | Sign in with Google (OpenID Connect) | [persistence](persistence.md#tables), Gap |
| F-04 | MUST | Sign in with a passkey | [persistence](persistence.md#tables), Gap |
| F-05 | MUST | Subscribe to services with OAuth 2.0, keeping delegated credentials for unattended hooks | [persistence](persistence.md#tables), Gap |
| F-06 | MUST | Each service exposes Actions and REActions | ticket AREA-28 |
| F-07 | MUST | Build workflows: a trigger, a chain of reactions, and at most one condition | [overview](overview.md#glossary), Gap |
| F-08 | MUST | Validate workflows on save. Incomplete workflows are drafts that cannot run | [flows](flows.md#saving-a-workflow), Gap |
| F-09 | MUST | Stop a run on failure and show a warning in the app | [flows](flows.md#running-a-workflow), Gap |
| F-10 | MUST | Stop a workflow before it runs when access is revoked, and ask the user to reconnect | [flows](flows.md#revoked-access), Gap |
| F-11 | MUST | Detect Actions without an open client, and never run the same event twice | [flows](flows.md#running-a-workflow), [persistence](persistence.md#tables) |
| F-12 | MUST | Time block: a periodic trigger, in minutes, hours, days, months, or years, integers only | [overview](overview.md#glossary), Gap |
| F-13 | MUST | Visual web editor: drag and drop, linking with the mouse, invalid links blocked and red, data chosen from a picker | tickets AREA-10, AREA-15 |
| F-14 | MUST | Mobile app lists, enables, disables, and monitors workflows. Building is out of scope | tickets AREA-11, AREA-17 |
| F-15 | MUST | Android app. iOS is a bonus | tickets AREA-7, AREA-17 |
| F-16 | MUST | Service discovery endpoint that lists services, Actions, and REActions | Gap |
| F-17 | MUST | OpenAPI description served by the server, with a test that fails when it disagrees with the code | Gap |

## Additional features (selected)

| ID | Feature | Covered in |
| --- | --- | --- |
| AF-01 | SYS-RELEASE: release automation | ticket AREA-6 |
| AF-02 | SYS-SECRETS: secrets management | Gap |
| AF-03 | SYS-HEALTH: server health checks | Gap |
| AF-04 | ENG-ADMIN: admin area | Gap |
| AF-05 | ENG-TEMPLATES: shareable workflows | Gap |

## Technical requirements

| ID | Level | Requirement | Covered in |
| --- | --- | --- | --- |
| T-01 | MUST | The full stack starts with Docker Compose, and the server and web client are reachable locally | Gap |
| T-02 | MUST | Both clients are usable in at least two languages | Gap |
| T-03 | MUST | Both clients meet WCAG AA | Gap |
| T-04 | MUST | CI runs the linter, the tests, and the build on every contribution | tickets AREA-1, AREA-4, AREA-5 |

## Documentation requirements

| ID | Level | Requirement | Covered in |
| --- | --- | --- | --- |
| D-01 | MUST | README: setup, operation, public API | [README.md](../../README.md), ticket AREA-13 |
| D-02 | MUST | HOWTOCONTRIBUTE: how to extend services, Actions, REActions, and workflow nodes | [HOWTOCONTRIBUTE.md](../../HOWTOCONTRIBUTE.md), ticket AREA-29 |
| D-03 | MUST | Technical docs: workflow model and failure semantics, persistence model, requirement coverage, decisions with alternatives | This folder |
| D-04 | MUST | Three technology selection documents: front-end, back-end, persistence | Gap |
| D-05 | MUST | Accessibility audit report for both clients | Gap |
| D-06 | MUST | Post-mortem | Gap |
| D-07 | MUST | Each member explains one architectural decision they contributed to | Gap |

The gaps are the next work to plan.
