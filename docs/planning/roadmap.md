# Roadmap

This page plans the work from the Plan milestone to the final delivery. Each task has an owner, the tasks it depends on, and the condition that says it is done. The team reviews it at the Monday meeting.

Owners follow the team's current assignments on the project board.

## Rules

- **Baseline** is the common base the subject requires.
- **Mandatory** is the selected features the subject requires (17 points, see [features](../requirements/features.md)).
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
| <a id="task-p1"></a>P1 | Roadmap and task breakdown | Liam Lequet | none | Reviewed at a Monday meeting. |
| <a id="task-p2"></a>P2 | Proof of concept, back-end: Gin against FastAPI | Jean-Marc Guigonon KOTTIN | none | Every check in [poc-evidence](poc-evidence.md) passes. |
| <a id="task-p3"></a>P3 | Proof of concept, front-end: React on Next.js against Flutter Web | Lucas Boucher | none | Every check in [poc-evidence](poc-evidence.md) passes. |
| <a id="task-p4"></a>P4 | Proof of concept, mobile: Flutter | Edouard Silvestre | none | Every check in [poc-evidence](poc-evidence.md) passes. |
| <a id="task-p5"></a>P5 | Proof of concept, persistence: PostgreSQL | Jean-Marc Guigonon KOTTIN | none | Every check in [poc-evidence](poc-evidence.md) passes. |

## Phase 1: Foundations

| ID | Task | Owner | Depends on | Done when |
| --- | --- | --- | --- | --- |
| <a id="task-f1"></a>F1 | Go module and shared types | Jean-Marc Guigonon KOTTIN | none | `go build ./...` passes in `server/`. |
| <a id="task-f2"></a>F2 | Docker Compose: server, web client, PostgreSQL, Mailpit | Liam Lequet | [F1](#task-f1) | One command starts all four. |
| <a id="task-f3"></a>F3 | CI on GitHub Actions: linter, tests, and builds for the server, the web client, Android, and iOS (macOS runner), and a mirror of `main` on every push | Liam Lequet | [F1](#task-f1), [F7](#task-f7) | It runs on every pull request. The iOS build passes. The mirror has the same commit as `main`. |
| <a id="task-f4"></a>F4 | Database migrations for the tables in the [MLD](../architecture/data-model/mld.md) | Jean-Marc Guigonon KOTTIN | [F2](#task-f2) | The migrations apply to an empty database. |
| <a id="task-f5"></a>F5 | HTTP API with Gin, and the OpenAPI description served | Jean-Marc Guigonon KOTTIN | [F1](#task-f1) | The server serves the OpenAPI description. |
| <a id="task-f6"></a>F6 | Web framework decision, using the proof of concept | Lucas Boucher | [P3](#task-p3) | [ADR 0008](../decisions/0008-react-web-client.md) records React with TypeScript, and [ADR 0013](../decisions/0013-nextjs-web-client.md) records Next.js on top of it. Decided. |
| <a id="task-f7"></a>F7 | Mobile skeleton: Android and iOS apps, and a setting for the server address | Edouard Silvestre | [P4](#task-p4) | Both apps start and keep the server address. |

## Phase 2: MVP

| ID | Task | Owner | Depends on | Done when |
| --- | --- | --- | --- | --- |
| <a id="task-m1"></a>M1 | Accounts: username and password, and email confirmation with a 20-minute link | Jean-Marc Guigonon KOTTIN | [F2](#task-f2), [F4](#task-f4) | A new account is confirmed by email. |
| <a id="task-m2"></a>M2 | Engine: a linear chain, one condition, and reference checks on save | Jean-Marc Guigonon KOTTIN | [F1](#task-f1), [F5](#task-f5) | An invalid workflow is rejected on save. |
| <a id="task-m3"></a>M3 | Gmail module: the `new_mail` Action, by Pub/Sub watch, as in [ADR 0004](../decisions/0004-webhooks-for-event-detection.md) | Jean-Marc Guigonon KOTTIN | [F1](#task-f1) | The table tests pass, as described in [testing](../development/testing.md). |
| <a id="task-m4"></a>M4 | Gmail module: the `send_mail` REAction | Jean-Marc Guigonon KOTTIN | [M3](#task-m3) | The table tests pass, as described in [testing](../development/testing.md). |
| <a id="task-m5"></a>M5 | Discord module: the `post_message` REAction, the second reaction | Jean-Marc Guigonon KOTTIN | [F1](#task-f1) | A message appears in a test channel. |
| <a id="task-m6"></a>M6 | Workflow endpoints: save, enable, run | Jean-Marc Guigonon KOTTIN | [M2](#task-m2), [F5](#task-f5) | The endpoints appear in the OpenAPI description. |
| <a id="task-m7"></a>M7 | Web client: login and a minimal builder | Lucas Boucher | [F6](#task-f6), [M1](#task-m1), [M6](#task-m6) | A workflow with a trigger, a condition and two reactions is saved. |
| <a id="task-m8"></a>M8 | MVP demo rehearsal | All | [M1](#task-m1) to [M7](#task-m7) | The demo runs end to end, twice. |

## Phase 3: Baseline

| ID | Task | Owner | Depends on | Done when |
| --- | --- | --- | --- | --- |
| <a id="task-b1"></a>B1 | Google sign-in (OpenID Connect), linked to local accounts | Jean-Marc Guigonon KOTTIN | [M1](#task-m1) | Signing in with Google creates or links an account. |
| <a id="task-b2"></a>B2 | Email confirmation complete: new link, warning when the email cannot be sent | Jean-Marc Guigonon KOTTIN | [M1](#task-m1) | It matches [UC-A2](../architecture/use-cases/uc-a2-confirm-account.md). |
| <a id="task-b3"></a>B3 | Delegated access: encrypted credentials, token refresh before each run | Jean-Marc Guigonon KOTTIN | [M3](#task-m3) | A revoked token stops the run before any reaction. |
| <a id="task-b4"></a>B4 | Engine outcomes: Succeeded, Failed, Stopped, the 30-second timeout, queued runs | Jean-Marc Guigonon KOTTIN | [M2](#task-m2) | One test table covers each outcome. |
| <a id="task-b5"></a>B5 | Hooks: duplicates dropped through `processed_events` | Jean-Marc Guigonon KOTTIN | [M3](#task-m3) | The same event delivered twice starts one run. |
| <a id="task-b6"></a>B6 | Workflow states: Draft, Enabled, Disabled | Jean-Marc Guigonon KOTTIN | [B4](#task-b4) | A Draft workflow cannot run. |
| <a id="task-b7"></a>B7 | Five services in total: Gmail and Discord from the MVP, then Google Calendar, GitHub, and Spotify (polling) | Lucas Boucher | [M3](#task-m3), [M5](#task-m5) | At least three of the five use OAuth 2.0, and Actions plus REActions total at least 10. |
| <a id="task-b8"></a>B8 | Web builder: canvas, grouped sidebar, pickers, red invalid links, four reaction nodes | Lucas Boucher | [M7](#task-m7), [B7](#task-b7) | The demo workflow is saved. |
| <a id="task-b9"></a>B9 | Web client in two languages, from registration to creating an AREA | Lucas Boucher | [B8](#task-b8) | Switching language changes every screen of the main flow. |
| <a id="task-b10"></a>B10 | Mobile: login, workflow list, enable and disable, runs and warnings, reconnect notice | Edouard Silvestre | [F7](#task-f7), [B1](#task-b1) | Each screen works on Android and iOS. |
| <a id="task-b11"></a>B11 | Mobile in two languages | Edouard Silvestre | [B10](#task-b10) | Switching language changes every screen. |
| <a id="task-b12"></a>B12 | Service discovery: services, Actions, REActions, parameters | Jean-Marc Guigonon KOTTIN | [B7](#task-b7) | A test fails when the endpoint and the clients disagree. |
| <a id="task-b13"></a>B13 | Docker Compose complete, and `.env.example` complete | Liam Lequet | [F2](#task-f2) | A fresh clone runs with `.env.example`. |
| <a id="task-b14"></a>B14 | [SYS-RELEASE](../requirements/features.md#sys-release): tagged images, a release named `x.x.x` on each merge of a `release-x.x.x` branch into `main` with the APK, the iOS build, and a changelog, rollback, one-command redeploy, status badge | Liam Lequet | [B13](#task-b13), [F3](#task-f3) | Each criterion in [features](../requirements/features.md) can be observed. |
| <a id="task-b15"></a>B15 | [SYS-SECRETS](../requirements/features.md#sys-secrets): secret scanning in CI, no secret in logs | Liam Lequet | [F3](#task-f3) | The scan fails on a planted test secret. |
| <a id="task-b16"></a>B16 | [SYS-HEALTH](../requirements/features.md#sys-health): one endpoint for database, auth providers and hooks | Liam Lequet | [F4](#task-f4), [M3](#task-m3) | It answers in under one second and exposes no secret. |
| <a id="task-b17"></a>B17 | [ENG-ADMIN](../requirements/features.md#eng-admin): admin role, inspect and disable users and services, audit log | Lucas Boucher | [B1](#task-b1), [B4](#task-b4) | Each admin action appears in the audit log, linked to its execution. |
| <a id="task-b18"></a>B18 | [ENG-TEMPLATES](../requirements/features.md#eng-templates): predefined templates, copy and paste of workflow JSON, import | Edouard Silvestre | [B8](#task-b8) | Each criterion in [features](../requirements/features.md) can be observed. |
| <a id="task-b20"></a>B20 | [ENG-ADR](../requirements/features.md#eng-adr): at least three significant decision records, one about the workflow engine, with real alternatives | Jean-Marc Guigonon KOTTIN | [B4](#task-b4) | Each criterion in [features](../requirements/features.md) can be observed. |
| <a id="task-b21"></a>B21 | [ENG-ASYNC](../requirements/features.md#eng-async): runs carried by a job queue, a separate worker, documented timeouts, worker count in configuration | Liam Lequet | [B4](#task-b4), [B5](#task-b5) | A stopped worker, runs queued, then a restart: no run is lost. |
| <a id="task-b22"></a>B22 | [SEC-AUTH](../requirements/features.md#sec-auth): exact redirect allow list, callback replay and PKCE, rate limits on registration and sign-in, on web and mobile | Lucas Boucher | [B1](#task-b1), [B10](#task-b10) | Each criterion can be observed, and the evidence note is committed. |
| <a id="task-b23"></a>B23 | [SEC-GDPR](../requirements/features.md#sec-gdpr): data inventory, export from the web, deletion with token revocation, run record retention, backup policy | Jean-Marc Guigonon KOTTIN | [B3](#task-b3) | Each criterion can be observed, and the evidence note is committed. |
| <a id="task-b19"></a>B19 | Baseline review against the subject | All | [B1](#task-b1) to [B18](#task-b18), [B20](#task-b20) to [B23](#task-b23) | Every subject requirement is covered, or its gap is recorded. |

Owner note for [B7](#task-b7): Gmail, Discord, Google Calendar, GitHub and Spotify all belong to Lucas Boucher, following the board. The load is high, see the risks below.

## Phase 4: Subject bonus

Extra points the subject allows. It starts after the baseline is complete. Each item needs the team's agreement before it starts.

| Item | Source | Constraint | Note |
| --- | --- | --- | --- |
| Else-if branch | Notes | The subject says a condition has two successors | Decided: bonus. |

## Area features

Features the team builds on purpose. They are not bonuses. Each is built during the phases above, and must not change any baseline or mandatory behaviour. Each item needs the team's agreement before it starts.

| Item | Source | Constraint | Note |
| --- | --- | --- | --- |
| Passkeys | Notes, login options | Not in the subject | [UC-A10](../architecture/use-cases/uc-a10-add-passkey.md), [UC-A11](../architecture/use-cases/uc-a11-sign-in-passkey.md), table [PASSKEYS](../architecture/data-model/data-dictionary.md#passkeys). |
| Password reset | [UC-A6](../architecture/use-cases/uc-a6-reset-password.md) | Not required by the subject | Already designed. |
| Time block trigger | Notes | Not a service Action | Stored as a unit and an integer. |
| Combined conditions with `O` | Notes, optional | Beyond the base | Most likely OR. |
| Nested conditions | Notes, optional | The subject says conditions are not nested | Done with AREA-316: the base stays valid. |
| Service added in under one hour | Team | Adds no points | No sixth service is committed. Each service needs a service page. |
| Fuzzer: save and replay each input that causes a crash or a 5xx | Team | Not in the subject, confirmed | Each tool needs its own tests. |
| Dashboards on mobile | Notes, open idea | Not in the subject | Dropped. |
| Atlassian service | Team, 16/12/2026 | Not in the subject, beyond the five services of [B7](#task-b7) | Retained by the team on 16/12/2026. Owner, Actions and REActions not defined. Listed in the [README](../../README.md). |
| Claude plugin service | Team, 16/12/2026 | Not in the subject, beyond the five services of [B7](#task-b7) | Retained by the team on 16/12/2026. Owner, Actions and REActions not defined. Listed in the [README](../../README.md). |
| Multiple branches | Team, 16/12/2026 | Beyond the base: the base is a linear chain, and branches never merge | Each branch outside the condition runs in its own goroutine. Changes the engine and the structure rule in the [README](../../README.md). Retained by the team on 16/12/2026. Done with AREA-316. |
| Delay before an action (sleep block) | Team, 16/12/2026 | Beyond the base; the Delay step exists in Zapier | Waits before the next reaction, for a custom duration set in the block. Each reaction times out after 30 seconds, so the wait must not count as a reaction. Retained by the team on 16/12/2026. Done: the [`sleep`](../services/timeblock.md#reactions) REAction of the time block. |
| Clickable variable blocks | Team, 16/12/2026 | Editor; follows the picker decision | Replaces the typed `{{ node.key }}` with clickable blocks. Earlier outputs are already chosen from a picker. Retained by the team on 16/12/2026. |
| Two-factor authentication (TOTP) | Team, 16/12/2026 | Not in the subject; not part of [SEC-AUTH](../requirements/features.md#sec-auth) unless the team decides it | Six-digit code from an authenticator app such as Google Authenticator, alongside passkeys. Retained by the team on 16/12/2026. |
| Teams of users | Team, 10/12/2026 | Not in the subject | Users create teams, and a user can be in several teams. The creator is a moderator. Moderators manage the team from a team panel, which is not the product-wide admin area of [ENG-ADMIN](../requirements/features.md#eng-admin), and can give roles to other members, Discord-style, through role-based access control. Team workflows, shared by the members, are planned for the last sprint, from 04/01/2027. Not designed yet: the roles and their permissions, and whose connected services a team workflow uses. |
| Super-admin role and platform dashboard | Team, 15/12/2026 | Not in the subject | A super-admin role above admin, and a dashboard for the platform. Tasks [A1](#task-a1) and [A2](#task-a2). |

## Area tasks

Proposed on 15/12/2026. Each item needs the team's agreement before it starts, and its owner is still to be assigned. None of them changes the baseline.

| ID | Task | Owner | Depends on | Done when |
| --- | --- | --- | --- | --- |
| <a id="task-a1"></a>A1 | Super-admin role: a role above `admin`, granted only by the seed or a command, which can grant and revoke the `admin` role | To assign | [A5](#task-a5), [B17](#task-b17) | A super admin promotes and demotes an admin, and each change appears in the audit log. |
| <a id="task-a2"></a>A2 | Platform dashboard for super admins: counts of users, workflows and runs, service and health status, recent audit entries | To assign | [A1](#task-a1), [B16](#task-b16) | A super admin sees live counts, and an admin is refused. |
| <a id="task-a3"></a>A3 | Teams: create a team, add members, a user in several teams, the creator is moderator | To assign | [A5](#task-a5), [M1](#task-m1) | Two users share a team, and a non-member cannot see it. |
| <a id="task-a4"></a>A4 | Team panel for moderators: manage members and give roles through role-based access control, separate from the admin area | To assign | [A3](#task-a3) | A plain member cannot change roles, and a moderator can. |
| <a id="task-a5"></a>A5 | Decision record and data model for roles, permissions and team ownership of services | To assign | none | An accepted ADR, and the data model lists the new roles and tables. |
| <a id="task-a6"></a>A6 | Team workflows, shared by the members, using the connected services of whom (decision open) | To assign | [A4](#task-a4), [A5](#task-a5) | A member runs a team workflow. Planned from 04/01/2027. |

## Phase 5: Delivery

| ID | Task | Owner | Depends on | Done when |
| --- | --- | --- | --- | --- |
| <a id="task-d1"></a>D1 | README: commands, endpoints, status badge, image tags | Liam Lequet | [B13](#task-b13), [B14](#task-b14) | Each command works from a fresh clone. |
| <a id="task-d2"></a>D2 | HOWTOCONTRIBUTE final | Liam Lequet | [B12](#task-b12) | Its steps work from a fresh clone. |
| <a id="task-d3"></a>D3 | Accessibility audit report, WCAG AA: web client (Lucas Boucher), mobile client (Edouard Silvestre) | Lucas Boucher, Edouard Silvestre | [B9](#task-b9), [B11](#task-b11) | It states the tool, the screens, the fixes, and what was left unfixed and why. |
| <a id="task-d4"></a>D4 | Post-mortem, including features harder than estimated | All | [B19](#task-b19) | Committed to the docs. |
| <a id="task-d5"></a>D5 | Decision report per member | Each member | [B19](#task-b19) | Committed to the docs. |
| <a id="task-d6"></a>D6 | Demo workflow with at least four reaction nodes | Jean-Marc Guigonon KOTTIN | [B8](#task-b8) | It runs live. |
| <a id="task-d7"></a>D7 | Presentation in Canva, with a live demo | All | [D1](#task-d1) to [D10](#task-d10) | Rehearsed twice. |
| <a id="task-d8"></a>D8 | Integration tests, in `server/integration/` | Jean-Marc Guigonon KOTTIN | [B19](#task-b19) | Each integration test passes against the stack from Docker Compose. |
| <a id="task-d9"></a>D9 | Functional tests with Hurl, in `tests/functional/` | Liam Lequet | [B19](#task-b19) | Each Hurl file passes on a fresh clone. |
| <a id="task-d10"></a>D10 | Manual test pass, as listed in [testing](../development/testing.md#manual-tests) | All, coordinated by Liam Lequet | [D8](#task-d8), [D9](#task-d9) | Every manual check is recorded as passed before the demo. |
| <a id="task-d11"></a>D11 | Performance benchmarks: Go benchmarks and a k6 load test, as listed in [testing](../development/testing.md#performance-benchmarks) | Liam Lequet | [B19](#task-b19) | Each benchmark has a result in [benchmarks](../development/benchmarks.md), with date, machine, command, and number. |

## Risks

- **The MVP is 22 days away, and the server has no code yet.** The critical path is [F1](#task-f1), then [M2](#task-m2), [M3](#task-m3), [M6](#task-m6) and [M7](#task-m7).
- **The MVP date.** Set to 21/12, the subject's date. The baseline now has 13 days, so Templates ([B18](#task-b18)) is the first item to move out if the baseline runs late.
- **Two reactions at the MVP.** Gmail has one REAction, so the MVP adds Discord's `post_message`.
- **Load on one member.** Jean-Marc Guigonon KOTTIN holds the backend and the database. Rebalanced on 29/11: the build of [SYS-HEALTH](../requirements/features.md#sys-health) ([B16](#task-b16)), the README ([D1](#task-d1)) and the contributing guide ([D2](#task-d2)) moved to Liam Lequet. [SYS-HEALTH](../requirements/features.md#sys-health) stays in Jean-Marc's features, so each member still owns one, see [features](../requirements/features.md). The fuzzer (AREA-19, 26, 27) also moved to Liam, because it is an Area feature with no owner in this plan.
- **Event detection.** [ADR 0004](../decisions/0004-webhooks-for-event-detection.md) uses webhooks or push where the service offers them: GitHub webhooks, Gmail Pub/Sub, and Google Calendar push. Spotify polls, because it has no webhooks. Webhooks and push need a public address, which the demo may not have.
- **External accounts.** Google sign-in needs a Google Cloud project. Gmail and Discord need credentials before the demo.

## Changes

| Date | Change | Reason | Consequences |
| --- | --- | --- | --- |
| 30/11/2026 | The web client is built with Next.js, on React and TypeScript ([ADR 0013](../decisions/0013-nextjs-web-client.md)). | Server-side rendering of the first screen, and a session check before a protected screen is sent. | [F6](#task-f6) stays Done and is extended by [ADR 0013](../decisions/0013-nextjs-web-client.md). [P3](#task-p3) measures React on Next.js. The AREA-15 sub-tickets build Next.js routes, and their tests check the server HTML. The web client runs as a Node.js service in [F2](#task-f2) and [B13](#task-b13). No date changes. |
| 10/12/2026 | Feature selection revised at the MVP: [ENG-ADR](../requirements/features.md#eng-adr), [ENG-ASYNC](../requirements/features.md#eng-async), [SEC-AUTH](../requirements/features.md#sec-auth) and [SEC-GDPR](../requirements/features.md#sec-gdpr) added, 17 points in total. | The subject allows one revision at the MVP, and the team chose these four. | New tasks [B20](#task-b20) to [B23](#task-b23), before the review [B19](#task-b19). Lucas Boucher and Jean-Marc Guigonon KOTTIN each take a second feature. [ENG-ASYNC](../requirements/features.md#eng-async) replaces the in-memory run queue with a job queue and a separate worker. No date changes. |
| 15/12/2026 | Super-admin role, platform dashboard, teams and team moderators added as Area tasks [A1](#task-a1) to [A6](#task-a6). | Requested by the team. None is in the subject, so the baseline does not change. | A new role value and team tables in the data model, and a decision record ([A5](#task-a5)), before any build. Owners to assign after the team agrees. |

## Open points

- The subject bonus freeze date, proposed as 11/01/2027.
