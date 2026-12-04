# Roadmap

This page plans the work from the Plan milestone to the final delivery. Each task has an owner, the tasks it depends on, and the condition that says it is done. The team reviews it at the Monday meeting.

Owners follow the team's current assignments on the project board.

## Rules

- **Baseline** is the common base the subject requires.
- **Mandatory** is the selected features the subject requires (9 points).
- Baseline and mandatory must be complete at least two weeks before the delivery, so by Sunday 03/01/2027.
- **Area features** are features the team builds on purpose. They are not bonuses. They are built during the phases below, and they must not change any baseline or mandatory behaviour.
- **Subject bonus** is extra work the subject allows for extra points. It starts only after the baseline is complete.
- A milestone is evidence of progress. A change to this plan is recorded with its reason and its consequences.

## Milestones

| Milestone | Date | Note |
| --- | --- | --- |
| Plan due | Monday 30/11/2026 | Plan defense the same day. |
| MVP | Monday 21/12/2026 | The subject says four weeks after the start, which is 21/12/2026. Set on 29/11. |
| Baseline complete | Sunday 03/01/2027 | Two weeks before the delivery. |
| Subject bonus freeze | Monday 11/01/2027 | Proposed. |
| Delivery | Sunday 17/01/2027 | |

```mermaid
gantt
    title AREA roadmap
    dateFormat YYYY-MM-DD
    axisFormat %d/%m
    section Plan
    Plan due                  :milestone, m0, 2026-11-30, 0d
    section Build
    Foundations               :f, 2026-11-30, 7d
    MVP build                 :mvp, 2026-12-07, 14d
    MVP                       :milestone, m1, 2026-12-21, 0d
    Baseline                  :bl, 2026-12-22, 13d
    Baseline complete         :milestone, m2, 2027-01-03, 0d
    section Subject bonus and delivery
    Subject bonus            :bo, 2027-01-04, 7d
    Subject bonus freeze     :milestone, m3, 2027-01-11, 0d
    Docs, audit, presentation :dl, 2027-01-04, 13d
    Delivery                  :milestone, m4, 2027-01-17, 0d
```

## Phases

| Phase | Window | Goal | Done when |
| --- | --- | --- | --- |
| 0. Plan | 23/11 to 30/11 | Decide, study, organize | The Plan documents are complete and reviewed. |
| 1. Foundations | 30/11 to 06/12 | Repository, stack, CI, API contract | `docker compose up` starts the stack, CI runs on a pull request, OpenAPI is served. |
| 2. MVP | 07/12 to 21/12 | One workflow runs end to end | Demo: new mail, then a condition, then two reactions. |
| 3. Baseline | 22/12 to 03/01 | Common base and selected features | Every acceptance criterion can be observed. |
| 4. Subject bonus | 04/01 to 11/01 | Extra points the subject allows | Each item works, and the baseline still passes. |
| 5. Delivery | 04/01 to 17/01 | Documents, tests, audit, presentation | Delivered on 17/01/2027. |

Phase 5 runs in parallel with phase 4.

## Phase 0: Plan

| ID | Task | Owner | Depends on | Done when |
| --- | --- | --- | --- | --- |
| P1 | Roadmap and task breakdown | Liam Lequet | none | Reviewed at a Monday meeting. |
| P2 | Proof of concept, back-end: Gin against FastAPI | Jean-Marc Guigonon KOTTIN | none | Every check in [poc-evidence](poc-evidence.md) passes. |
| P3 | Proof of concept, front-end: React on Next.js against Flutter Web | Lucas Boucher | none | Every check in [poc-evidence](poc-evidence.md) passes. |
| P4 | Proof of concept, mobile: Flutter | Edouard Silvestre | none | Every check in [poc-evidence](poc-evidence.md) passes. |
| P5 | Proof of concept, persistence: PostgreSQL | Jean-Marc Guigonon KOTTIN | none | Every check in [poc-evidence](poc-evidence.md) passes. |

## Phase 1: Foundations

| ID | Task | Owner | Depends on | Done when |
| --- | --- | --- | --- | --- |
| F1 | Go module and shared types | Jean-Marc Guigonon KOTTIN | none | `go build ./...` passes in `server/`. |
| F2 | Docker Compose: server, web client, PostgreSQL, Mailpit | Liam Lequet | F1 | One command starts all four. |
| F3 | CI on GitHub Actions: linter, tests, and builds for the server, the web client, Android, and iOS (macOS runner), and a mirror of `main` on every push | Liam Lequet | F1, F7 | It runs on every pull request. The iOS build passes. The mirror has the same commit as `main`. |
| F4 | Database migrations for the tables in [persistence](../architecture/persistence.md) | Jean-Marc Guigonon KOTTIN | F2 | The migrations apply to an empty database. |
| F5 | HTTP API with Gin, and the OpenAPI description served | Jean-Marc Guigonon KOTTIN | F1 | The server serves the OpenAPI description. |
| F6 | Web framework decision, using the proof of concept | Lucas Boucher | P3 | [ADR 0008](../decisions/0008-react-web-client.md) records React with TypeScript, and [ADR 0013](../decisions/0013-nextjs-web-client.md) records Next.js on top of it. Decided. |
| F7 | Mobile skeleton: Android and iOS apps, and a setting for the server address | Edouard Silvestre | P4 | Both apps start and keep the server address. |

## Phase 2: MVP

| ID | Task | Owner | Depends on | Done when |
| --- | --- | --- | --- | --- |
| M1 | Accounts: username and password, and email confirmation with a 20-minute link | Jean-Marc Guigonon KOTTIN | F2, F4 | A new account is confirmed by email. |
| M2 | Engine: a linear chain, one condition, and reference checks on save | Jean-Marc Guigonon KOTTIN | F1, F5 | An invalid workflow is rejected on save. |
| M3 | Gmail module: the `new_mail` Action, by Pub/Sub watch, as in [ADR 0004](../decisions/0004-webhooks-for-event-detection.md) | Jean-Marc Guigonon KOTTIN | F1 | The table tests pass, as described in [testing](../development/testing.md). |
| M4 | Gmail module: the `send_mail` REAction | Jean-Marc Guigonon KOTTIN | M3 | The table tests pass, as described in [testing](../development/testing.md). |
| M5 | Discord module: the `post_message` REAction, the second reaction | Jean-Marc Guigonon KOTTIN | F1 | A message appears in a test channel. |
| M6 | Workflow endpoints: save, enable, run | Jean-Marc Guigonon KOTTIN | M2, F5 | The endpoints appear in the OpenAPI description. |
| M7 | Web client: login and a minimal builder | Lucas Boucher | F6, M1, M6 | A workflow with a trigger, a condition and two reactions is saved. |
| M8 | MVP demo rehearsal | All | M1 to M7 | The demo runs end to end, twice. |

## Phase 3: Baseline

| ID | Task | Owner | Depends on | Done when |
| --- | --- | --- | --- | --- |
| B1 | Google sign-in (OpenID Connect), linked to local accounts | Jean-Marc Guigonon KOTTIN | M1 | Signing in with Google creates or links an account. |
| B2 | Email confirmation complete: new link, warning when the email cannot be sent | Jean-Marc Guigonon KOTTIN | M1 | It matches [flows](../architecture/flows.md#confirming-an-account). |
| B3 | Delegated access: encrypted credentials, token refresh before each run | Jean-Marc Guigonon KOTTIN | M3 | A revoked token stops the run before any reaction. |
| B4 | Engine outcomes: Succeeded, Failed, Stopped, the 30-second timeout, queued runs | Jean-Marc Guigonon KOTTIN | M2 | One test table covers each outcome. |
| B5 | Hooks: duplicates dropped through `processed_events` | Jean-Marc Guigonon KOTTIN | M3 | The same event delivered twice starts one run. |
| B6 | Workflow states: Draft, Enabled, Disabled | Jean-Marc Guigonon KOTTIN | B4 | A Draft workflow cannot run. |
| B7 | Five services in total: Gmail and Discord from the MVP, then Google Calendar, GitHub, and Spotify (polling) | Lucas Boucher | M3, M5 | At least three of the five use OAuth 2.0, and Actions plus REActions total at least 10. |
| B8 | Web builder: canvas, grouped sidebar, pickers, red invalid links, four reaction nodes | Lucas Boucher | M7, B7 | The demo workflow is saved. |
| B9 | Web client in two languages, from registration to creating an AREA | Lucas Boucher | B8 | Switching language changes every screen of the main flow. |
| B10 | Mobile: login, workflow list, enable and disable, runs and warnings, reconnect notice | Edouard Silvestre | F7, B1 | Each screen works on Android and iOS. |
| B11 | Mobile in two languages | Edouard Silvestre | B10 | Switching language changes every screen. |
| B12 | Service discovery: services, Actions, REActions, parameters | Jean-Marc Guigonon KOTTIN | B7 | A test fails when the endpoint and the clients disagree. |
| B13 | Docker Compose complete, and `.env.example` complete | Liam Lequet | F2 | A fresh clone runs with `.env.example`. |
| B14 | SYS-RELEASE: tagged images, a release named `x.x.x` on each merge of a `release-x.x.x` branch into `main` with the APK, the iOS build, and a changelog, rollback, one-command redeploy, status badge | Liam Lequet | B13, F3 | Each criterion in [features](../requirements/features.md) can be observed. |
| B15 | SYS-SECRETS: secret scanning in CI, no secret in logs | Liam Lequet | F3 | The scan fails on a planted test secret. |
| B16 | SYS-HEALTH: one endpoint for database, auth providers and hooks | Liam Lequet | F4, M3 | It answers in under one second and exposes no secret. |
| B17 | ENG-ADMIN: admin role, inspect and disable users and services, audit log | Lucas Boucher | B1, B4 | Each admin action appears in the audit log, linked to its execution. |
| B18 | ENG-TEMPLATES: predefined templates, copy and paste of workflow JSON, import | Edouard Silvestre | B8 | Each criterion in [features](../requirements/features.md) can be observed. |
| B19 | Baseline review against the subject | All | B1 to B18 | Every subject requirement is covered, or its gap is recorded. |

Owner note for B7: Gmail, Discord, Google Calendar, GitHub and Spotify all belong to Lucas Boucher, following the board. The load is high, see the risks below.

## Phase 4: Subject bonus

Extra points the subject allows. It starts after the baseline is complete. Each item needs the team's agreement before it starts.

| Item | Source | Constraint | Note |
| --- | --- | --- | --- |
| Else-if branch | Notes | The subject says a condition has two successors | Decided: bonus. |

## Area features

Features the team builds on purpose. They are not bonuses. Each is built during the phases above, and must not change any baseline or mandatory behaviour. Each item needs the team's agreement before it starts.

| Item | Source | Constraint | Note |
| --- | --- | --- | --- |
| Passkeys | Notes, login options | Not in the subject | Needs a passkey table. |
| Password reset | [Flows](../architecture/flows.md#resetting-a-password) | Not required by the subject | Already designed. |
| Time block trigger | Notes | Not a service Action | Stored as a unit and an integer. |
| Combined conditions with `O` | Notes, optional | Beyond the base | Most likely OR. |
| Nested conditions | Notes, optional | The subject says conditions are not nested | Only if the base stays valid. |
| Service added in under one hour | Team | Adds no points | No sixth service is committed. Each service needs a service page. |
| Fuzzer: save and replay each input that causes a crash or a 5xx | Team | Not in the subject, confirmed | Each tool needs its own tests. |
| Dashboards on mobile | Notes, open idea | Not in the subject | Dropped. |

## Phase 5: Delivery

| ID | Task | Owner | Depends on | Done when |
| --- | --- | --- | --- | --- |
| D1 | README: commands, endpoints, status badge, image tags | Liam Lequet | B13, B14 | Each command works from a fresh clone. |
| D2 | HOWTOCONTRIBUTE final | Liam Lequet | B12 | Its steps work from a fresh clone. |
| D3 | Accessibility audit report, WCAG AA: web client (Lucas Boucher), mobile client (Edouard Silvestre) | Lucas Boucher, Edouard Silvestre | B9, B11 | It states the tool, the screens, the fixes, and what was left unfixed and why. |
| D4 | Post-mortem, including features harder than estimated | All | B19 | Committed to the docs. |
| D5 | Decision report per member | Each member | B19 | Committed to the docs. |
| D6 | Demo workflow with at least four reaction nodes | Jean-Marc Guigonon KOTTIN | B8 | It runs live. |
| D7 | Presentation in Canva, with a live demo | All | D1 to D10 | Rehearsed twice. |
| D8 | Integration tests, in `server/integration/` | Jean-Marc Guigonon KOTTIN | B19 | Each integration test passes against the stack from Docker Compose. |
| D9 | Functional tests with Hurl, in `tests/functional/` | Liam Lequet | B19 | Each Hurl file passes on a fresh clone. |
| D10 | Manual test pass, as listed in [testing](../development/testing.md#manual-tests) | All, coordinated by Liam Lequet | D8, D9 | Every manual check is recorded as passed before the demo. |
| D11 | Performance benchmarks: Go benchmarks and a k6 load test, as listed in [testing](../development/testing.md#performance-benchmarks) | Liam Lequet | B19 | Each benchmark has a result in [benchmarks](../development/benchmarks.md), with date, machine, command, and number. |

## Risks

- **The MVP is 22 days away, and the server has no code yet.** The critical path is F1, then M2, M3, M6 and M7.
- **The MVP date.** Set to 21/12, the subject's date. The baseline now has 13 days, so Templates (B18) is the first item to move out if the baseline runs late.
- **Two reactions at the MVP.** Gmail has one REAction, so the MVP adds Discord's `post_message`.
- **Load on one member.** Jean-Marc Guigonon KOTTIN holds the backend and the database. Rebalanced on 29/11: the build of SYS-HEALTH (B16), the README (D1) and the contributing guide (D2) moved to Liam Lequet. SYS-HEALTH stays in Jean-Marc's features, so each member still owns one, see [features](../requirements/features.md). The fuzzer (AREA-19, 26, 27) also moved to Liam, because it is an Area feature with no owner in this plan.
- **Event detection.** [ADR 0004](../decisions/0004-webhooks-for-event-detection.md) uses webhooks or push where the service offers them: GitHub webhooks, Gmail Pub/Sub, and Google Calendar push. Spotify polls, because it has no webhooks. Webhooks and push need a public address, which the demo may not have.
- **External accounts.** Google sign-in needs a Google Cloud project. Gmail and Discord need credentials before the demo.

## Changes

| Date | Change | Reason | Consequences |
| --- | --- | --- | --- |
| 30/11/2026 | The web client is built with Next.js, on React and TypeScript ([ADR 0013](../decisions/0013-nextjs-web-client.md)). | Server-side rendering of the first screen, and a session check before a protected screen is sent. | F6 stays Done and is extended by ADR 0013. P3 measures React on Next.js. The AREA-15 sub-tickets build Next.js routes, and their tests check the server HTML. The web client runs as a Node.js service in F2 and B13. No date changes. |

## Open points

- The subject bonus freeze date, proposed as 11/01/2027.
