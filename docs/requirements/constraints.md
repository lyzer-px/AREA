# Stack constraints

| | |
|---|---|
| **Status** | Draft - to be reviewed by the whole team |
| **Last updated** | 2026-12-10 |
| **Owner** | Jean-Marc |

## Purpose

This file lists everything that limits our technology choices **before** we compare any technology.

- A **constraint** is a fact we cannot negotiate. It either *eliminates* candidates or *requires* something from every candidate.
- A **criterion** (defined later in `docs/selection/criteria/`) *ranks* the candidates that survive the constraints.

Every criterion we use must trace back to at least one constraint in this file. Every constraint traces back to a source.

### How to read the tables

- **ID**: stable identifier, referenced from criteria, selection documents and ADRs. Never reuse an ID; mark removed constraints as `withdrawn`.
- **Type**
  - `F` (filter): a candidate that cannot satisfy it is eliminated.
  - `C` (criterion source): every candidate can satisfy it, but not equally well; it will become a scoring criterion.
  - `F+C`: eliminates some candidates, then ranks the rest.
- **Source**: where the constraint comes from: `Subject -<section>`, a feature ID from the additional features catalogue, or `Team`.

---

## 1. Product scope

| ID | Constraint | Layer | Type | Source |
|---|---|---|---|---|
| <a id="g1"></a>G1 | The product is three parts: an application server, a web client and a mobile client. | All | F | Subject -Your objectives |
| <a id="g2"></a>G2 | Full-stack frameworks are strongly discouraged: clients and server must be separate codebases. | Server, Web | F | Subject -Clients & Server |
| <a id="g3"></a>G3 | Business logic and rules live in the server; clients only handle presentation and interaction. | All | F | Subject -Clients & Server |
| <a id="g4"></a>G4 | Clients and server are built in parallel by different members; the OpenAPI description is the contract between them. | All | C | Subject -Clients & Server |
| <a id="g5"></a>G5 | Quantities for M = 4: at least 5 services (at least 3 using OAuth2), Actions + REActions >= 10, additional features difficulty >= 8. Counted on the less complete client. | All | C | Subject -Deliverables and expectations |
| <a id="g6"></a>G6 | Each selection document must evaluate candidates against relevant criteria **including security**, and be backed by practical evidence (exploratory code). | All | F | Subject -Milestone 1 |
| <a id="g7"></a>G7 | Decisions may change later, provided the change, its reason and its consequences are documented. | All | C | Subject -Your timeline |

## 2. Application server

| ID | Constraint | Type | Source |
|---|---|---|---|
| <a id="b1"></a>B1 | Expose an HTTP API consumed by both clients. | F | Subject -Clients & Server |
| <a id="b2"></a>B2 | Serve an **OpenAPI** description of the HTTP API together with a browsable interface, covering every endpoint the clients call, error responses included. | F+C | Subject -Clients & Server |
| <a id="b3"></a>B3 | Tests must fail when the implementation and the OpenAPI description disagree. | C | Subject -Clients & Server, -Milestone 3 |
| <a id="b4"></a>B4 | Local authentication (username + password) with account confirmation. | C | Subject -Functional requirements |
| <a id="b5"></a>B5 | Authentication through an external identity provider using **OIDC**. Provider chosen for now: **Google**. | C | Subject -Authentication and delegated access, Team |
| <a id="b6"></a>B6 | Delegated access through each service's authorization mechanism (commonly **OAuth 2.0**), with credentials stored so hooks can act while the user is away (token refresh). | C | Subject -Authentication and delegated access |
| <a id="b7"></a>B7 | **Hooks** detect Actions and start workflows with no client open: the server needs a long-running background scheduler or worker. | F+C | Subject -Hooks |
| <a id="b8"></a>B8 | Hooks must not treat the same occurrence as a new event indefinitely; event identification, scheduling and persistence are documented decisions. | C | Subject -Hooks |
| <a id="b9"></a>B9 | Workflow engine: linear chain, at most one non-nested condition with two terminating branches, >= 4 reaction nodes demonstrable, no structural maximum. | C | Subject -Workflows |
| <a id="b10"></a>B10 | Structural validity is checked **when a workflow is saved**, including key-path references to undeclared keys. | C | Subject -Workflows, -Data between nodes |
| <a id="b11"></a>B11 | Each node type declares the keys it publishes; missing runtime values are handled deterministically according to a documented model. | C | Subject -Data between nodes |
| <a id="b12"></a>B12 | Key-path substitution (`{{ node.key }}`) replaces data only and **never evaluates user-supplied code** (rules out general-purpose template engines that can call functions). | C | Subject -Data between nodes |
| <a id="b13"></a>B13 | Serve a machine-readable, documented, versionable catalogue of Services, Actions and REActions that clients consume without hard-coding it. | C | Subject -Service discovery |
| <a id="b14"></a>B14 | `HOWTOCONTRIBUTE.md` must explain how to add Services, Actions, REActions and workflow nodes: the connector model must be extensible. | C | Subject -Documentation |
| <a id="b15"></a>B15 | Unit and functional tests cover important success and failure paths. | C | Subject -Milestone 3 |
| <a id="b16"></a>B16 | Business logic is isolated behind abstractions. | C | Subject -Milestone 3 |

## 3. Persistence

| ID | Constraint | Type | Source |
|---|---|---|---|
| <a id="d1"></a>D1 | Store users, local credentials, linked external identities, and delegated third-party credentials; the linking model and credential lifecycle are documented. | C | Subject -Authentication and delegated access |
| <a id="d2"></a>D2 | Store workflows of variable length (trigger, reactions, optional condition with two branches) without encoding a maximum. | C | Subject -Workflows |
| <a id="d3"></a>D3 | Persist hook state so an event is not processed twice (e.g. a uniqueness guarantee on event identifiers or a stored cursor). | C | Subject -Hooks |
| <a id="d4"></a>D4 | Store execution history: the mobile client shows what workflows did. | C | Subject -Workflows |
| <a id="d5"></a>D5 | The persistence model and important data structures are documented and defended. | C | Subject -Documentation, -Milestone 3 |
| <a id="d6"></a>D6 | Runs in a container inside Docker Compose, with schema changes applied reproducibly (migrations). | F | Subject -Reproducible construction |

## 4. Web client

| ID | Constraint | Type | Source |
|---|---|---|---|
| <a id="w1"></a>W1 | Runs in common browsers. | F | Subject -Clients & Server |
| <a id="w2"></a>W2 | Hosts the **workflow builder** (nodes and data mapping are edited from the web client only); its form is free but must be justified. | C | Subject -Workflows |
| <a id="w3"></a>W3 | Meets **WCAG 2 level AA**, with a committed audit report (method, tool, screens, fixes, unfixed issues and why). | C | Subject -Clients & Server, -Milestone 3 |
| <a id="w4"></a>W4 | Usable in at least **two languages** on the whole main flow (registration → AREA creation). | C | Subject -Clients & Server |
| <a id="w5"></a>W5 | Responsive, visually consistent and intuitive. | C | Subject -Milestone 3 |

## 5. Mobile client

| ID | Constraint | Type | Source |
|---|---|---|---|
| <a id="mo1"></a>MO1 | Targets **Android** and produces an **installable application**. iOS is an optional bonus. | F | Subject -Clients & Server |
| <a id="mo2"></a>MO2 | The application server's network address is configurable by the user. | C | Subject -Clients & Server |
| <a id="mo3"></a>MO3 | Lists workflows, enables/disables them and shows what they did. Building workflows is out of scope. | C | Subject -Workflows |
| <a id="mo4"></a>MO4 | Meets WCAG 2 level AA and supports at least two languages, like the web client. | C | Subject -Clients & Server |
| <a id="mo5"></a>MO5 | Login (local and OIDC) works on mobile, not only in the browser. | C | Subject -Functional requirements |

## 6. Build, delivery and operations

| ID | Constraint | Type | Source |
|---|---|---|---|
| <a id="o1"></a>O1 | The whole product is reproducibly buildable and runnable with **Docker Compose**; server and web client reachable locally; an installable Android app is produced. | F | Subject -Reproducible construction |
| <a id="o2"></a>O2 | Documentation states the commands and the resulting endpoints and artifacts. | C | Subject -Reproducible construction |
| <a id="o3"></a>O3 | On every contribution, automation runs the linter, the tests and the build; failures are visible on the contribution. | F+C | Subject -Milestone 2 |
| <a id="o4"></a>O4 | By the final milestone, deployment runs without manual steps. | C | Subject -Milestone 3 |
| <a id="o5"></a>O5 | Demonstrations depending on unreliable third parties need a fallback recording. | C | Subject -Milestone 3 |

## 7. Constraints from the selected additional features

Selected features, revised at the MVP on 2026-12-10: **[SYS-RELEASE](features.md#sys-release) (2), [SYS-SECRETS](features.md#sys-secrets) (1), [SYS-HEALTH](features.md#sys-health) (1), [ENG-ADMIN](features.md#eng-admin) (2), [ENG-TEMPLATES](features.md#eng-templates) (3), [ENG-ADR](features.md#eng-adr) (1), [ENG-ASYNC](features.md#eng-async) (3), [SEC-AUTH](features.md#sec-auth) (2), [SEC-GDPR](features.md#sec-gdpr) (2)** - total 17 >= 8.
If the selection changes, update this section and every criterion that cites it.

| ID | Constraint | Layer | Type | Source |
|---|---|---|---|---|
| <a id="x1"></a>X1 | Every merge to main builds the **server and web client images** once, tags them with the commit, and publishes them to a registry. | Server, Web, CI | F | [SYS-RELEASE](features.md#sys-release) |
| <a id="x2"></a>X2 | A version tag produces a release automatically: references the published images, carries the Android APK, lists a changelog generated from history. | CI, Mobile | C | [SYS-RELEASE](features.md#sys-release) |
| <a id="x3"></a>X3 | Deployment runs the **published images** and never builds on its target; the running product reports its version, traceable to a release and commit. | Server, Ops | F | [SYS-RELEASE](features.md#sys-release) |
| <a id="x4"></a>X4 | A failed post-deployment check stops the deployment and restores the previous release with no human action; one documented command redeploys any earlier release. | Ops | F+C | [SYS-RELEASE](features.md#sys-release) |
| <a id="x5"></a>X5 | A live CI status badge in `README.md`. | CI | C | [SYS-RELEASE](features.md#sys-release) |
| <a id="x6"></a>X6 | Secret scanning over current content **and history** is clean (or leaked secrets are documented as revoked). | CI | C | [SYS-SECRETS](features.md#sys-secrets) |
| <a id="x7"></a>X7 | A complete `.env.example` documents every variable; a fresh clone configured from it starts the product. | All | C | [SYS-SECRETS](features.md#sys-secrets) |
| <a id="x8"></a>X8 | Secrets reach containers through the environment or an orchestrator secret mechanism, never through committed files or baked images; no secret appears in any log. | All | C | [SYS-SECRETS](features.md#sys-secrets) |
| <a id="x9"></a>X9 | A machine-readable health endpoint reports each dependency separately: at least the database, the third-party authentication providers and whatever runs the hooks. | Server | C | [SYS-HEALTH](features.md#sys-health) |
| <a id="x10"></a>X10 | Health checks are bounded: the endpoint answers within **one second** even when a dependency is unreachable, and exposes no secret, connection string or stack trace. | Server | C | [SYS-HEALTH](features.md#sys-health) |
| <a id="x11"></a>X11 | An administrator role protects an administration area; a normal user is refused. | Server, Web | C | [ENG-ADMIN](features.md#eng-admin) |
| <a id="x12"></a>X12 | Disabling a user prevents them from authenticating (existing sessions/tokens included); disabling a service stops every AREA that depends on it from triggering. | Server, DB | C | [ENG-ADMIN](features.md#eng-admin) |
| <a id="x13"></a>X13 | Administrators can inspect user AREA **without learning third-party tokens**. | Server, DB | C | [ENG-ADMIN](features.md#eng-admin) |
| <a id="x14"></a>X14 | State-changing administrative actions are audited with actor and time (audit log). | Server, DB | C | [ENG-ADMIN](features.md#eng-admin) |
| <a id="x15"></a>X15 | An AREA is exported from the web client as a **single portable file** containing no credentials or tokens. | Server, Web | C | [ENG-TEMPLATES](features.md#eng-templates) |
| <a id="x16"></a>X16 | Import binds the template to the importing user's own subscriptions; a missing subscription is reported by name and **nothing is created** (import is atomic). | Server, DB | C | [ENG-TEMPLATES](features.md#eng-templates) |
| <a id="x17"></a>X17 | A tampered or structurally invalid definition is rejected at import and nothing is created. | Server | C | [ENG-TEMPLATES](features.md#eng-templates) |
| <a id="x18"></a>X18 | The template format is documented and versioned, including a policy for older versions. | Server | C | [ENG-TEMPLATES](features.md#eng-templates) |
| <a id="x19"></a>X19 | At least three significant decision records, one about the workflow engine, each with context, real alternatives, decision and accepted consequences. | Docs | C | [ENG-ADR](features.md#eng-adr) |
| <a id="x20"></a>X20 | Decision records are dated and carry a status; a superseded record links to its replacement. | Docs | C | [ENG-ADR](features.md#eng-adr) |
| <a id="x21"></a>X21 | A run continues outside the request that started it; the request answers before the run ends. | Server | C | [ENG-ASYNC](features.md#eng-async) |
| <a id="x22"></a>X22 | Pending runs are held by an **existing broker or job queue**, not an in-memory queue; the choice is justified. | Server, Ops | F+C | [ENG-ASYNC](features.md#eng-async) |
| <a id="x23"></a>X23 | A worker runs separately from the API server; stopping it, queuing runs and restarting it loses no run. | Server, Ops | F | [ENG-ASYNC](features.md#eng-async) |
| <a id="x24"></a>X24 | Every wait on a third party has a documented timeout, and worker capacity is configuration, not code. | Server | C | [ENG-ASYNC](features.md#eng-async) |
| <a id="x25"></a>X25 | OAuth redirect targets follow an exact allow list with a documented owner; a near match is rejected. | Server | C | [SEC-AUTH](features.md#sec-auth) |
| <a id="x26"></a>X26 | Unsolicited and replayed OAuth callbacks are rejected; authorization code interception is mitigated (PKCE). | Server, Mobile | C | [SEC-AUTH](features.md#sec-auth) |
| <a id="x27"></a>X27 | The same protections apply to the mobile sign-in. | Mobile | C | [SEC-AUTH](features.md#sec-auth) |
| <a id="x28"></a>X28 | Registration and sign-in are rate limited with documented limits; over a limit answers `429` with a retry signal; no permanent lockout. | Server | C | [SEC-AUTH](features.md#sec-auth) |
| <a id="x29"></a>X29 | Limited attempts are logged with address and time, never the password. | Server | C | [SEC-AUTH](features.md#sec-auth) |
| <a id="x30"></a>X30 | Each SEC feature has an evidence note: attack scenario, reproduction, observation, protection and where it lives, protected result, limitations. | Docs | C | [SEC-AUTH](features.md#sec-auth), [SEC-GDPR](features.md#sec-gdpr) |
| <a id="x31"></a>X31 | A committed data inventory maps personal data to purpose, storage location and retention. | Docs, DB | C | [SEC-GDPR](features.md#sec-gdpr) |
| <a id="x32"></a>X32 | A signed-in user exports their own data from the web client as a machine-readable file. | Server, Web | C | [SEC-GDPR](features.md#sec-gdpr) |
| <a id="x33"></a>X33 | Account deletion leaves no personal data beyond what is documented as kept, and revokes or destroys third-party tokens. | Server, DB | C | [SEC-GDPR](features.md#sec-gdpr) |
| <a id="x34"></a>X34 | Retention of run records is stated and enforced by the server. | Server, DB | C | [SEC-GDPR](features.md#sec-gdpr) |
| <a id="x35"></a>X35 | What deletion means for backups is documented. | Docs, Ops | C | [SEC-GDPR](features.md#sec-gdpr) |

## 8. Team constraints

### Members and planned roles

| Member | Planned role | Has shipped with |
|---|---|---|
| Jean-Marc | Backend, mobile | C++ (Asio), Go (Gin) |
| Liam | CI, backend, deployment, Docker | React |
| Lucas | Frontend, backend support | React, Next.js, Node.js |
| Edouard | Frontend | React, Next.js |

## 9. Schedule

| ID | Constraint | Type | Source |
|---|---|---|---|
| <a id="s1"></a>S1 | Project started the week of 2026-11-23. **Milestone 1 (Plan) presentation: 2026-11-30.** | F | Subject -Milestone 1, Team |
| <a id="s2"></a>S2 | **MVP** ≈ four weeks after the start (estimate: ~2026-12-21). This falls just before the winter break, so effective working time is likely shorter. | F+C | Subject -Milestone 2 |
| <a id="s3"></a>S3 | Limited time to learn new technology: every new technology in the stack must pay for itself before the MVP. | C | [S2](#s2), T1–T8 |

The MVP date is an estimate until confirmed (see [Q1](#q1)).

## 9b. Deployment target

| ID | Constraint | Type | Source |
|---|---|---|---|
| <a id="p1"></a>P1 | The deployment target must run **long-lived processes**: the hook scheduler/worker ([B7](#b7)) must keep running with no inbound traffic. Platforms that put free services to sleep when idle are eliminated for the server. | F | [B7](#b7) |
| <a id="p2"></a>P2 | The target must run **published container images** pulled from a registry, never build on the target, and allow an automatic rollback to the previous image tag ([X1](#x1), [X3](#x3), [X4](#x4)). | F | [SYS-RELEASE](features.md#sys-release) |
| <a id="p3"></a>P3 | The database must persist for the whole project (several months). Free databases that expire after a fixed period are eliminated. | F | [D1](#d1)–[D4](#d4) |
| <a id="p4"></a>P4 | Academic project: the target must cost nothing for the team, using free tiers or student credits. | F | Team |

**Decided (to be recorded in an ADR):** one small Linux virtual machine on **Azure for Students**, running the same Docker Compose stack as local development and pulling tagged images from GitHub Container Registry (GHCR). Azure for Students provides cloud credit with no credit card required, which satisfies [P4](#p4). Fallback if the Azure credit is unavailable or runs out: a DigitalOcean droplet paid with GitHub Student Developer Pack credit.

| ID | Consequence of this choice | Type | Source |
|---|---|---|---|
| <a id="p5"></a>P5 | The credit is limited and consumed by every resource: the VM must stay small, and unused resources (extra VMs, disks, public IPs) must be deleted. Credit consumption is checked regularly by the deployment owner. | C | [P4](#p4) |
| <a id="p6"></a>P6 | The Azure subscription belongs to one student account. Access for the other members and for the CI pipeline (deployment key or service principal) must be set up and documented, and the account owner is a single point of failure. | C | Team, [O4](#o4) |
| <a id="p7"></a>P7 | We operate the VM ourselves: OS updates, firewall, HTTPS certificates and Docker installation are our responsibility, unlike a managed platform. | C | [P1](#p1), [P2](#p2) |

Considered and rejected for the server:

- **Netlify**: static sites and serverless functions only. Cannot run workers or a database (fails [P1](#p1), [P3](#p3)).
- **Render free tier**: free web services sleep after 15 minutes without traffic, there is no free background worker, and free Postgres expires after 30 days (fails [P1](#p1), [P3](#p3)).
- **Oracle Cloud Always Free**: free with no time limit, but needs a credit card, free ARM capacity is often unavailable, and the free ARM allowance was recently reduced. Kept as a backup option only.

## 10. Services (tentative)

Tentative set: **GitHub, Google (Gmail / Drive / Calendar), Discord, Spotify, plus a non-OAuth service (timer or weather)**.

| ID | Constraint | Type | Source |
|---|---|---|---|
| <a id="sv1"></a>SV1 | The backend language should have maintained HTTP clients or SDKs and OAuth2 support for these services, or the APIs must be simple enough to call directly. | C | [G5](#g5), [B6](#b6) |
| <a id="sv2"></a>SV2 | Several providers (e.g. Google, Spotify) restrict which accounts can use an app in development mode: test accounts must be registered in advance for demos and evaluations. Since Google is also our OIDC provider ([B5](#b5)), this applies to **login itself**: an evaluator's Google account must be registered as a test user, or local login must be used for the demo. | C | Provider policies, [B5](#b5) |
| <a id="sv3"></a>SV3 | Webhook-based detection needs a public URL, which a local Docker Compose stack does not have: polling must work for every hook, and webhooks are an optimisation. | C | [B7](#b7), [O1](#o1) |

## 11. Open questions

| ID | Question | Blocks | Owner |
|---|---|---|---|
| <a id="q1"></a>Q1 | Exact MVP date (Milestone 1 confirmed: 2026-11-30). | [S2](#s2), planning | - |
| <a id="q2"></a>Q2 | Who owns the Azure for Students subscription, and how do other members and the CI pipeline get access ([P6](#p6))? | [P5](#p5)–[P7](#p7), [X1](#x1)–[X4](#x4), [O4](#o4) | Liam |
| <a id="q5"></a>Q5 | Final services list and which ones use OAuth2. | [G5](#g5), [SV1](#sv1), [SV2](#sv2) | - |

### Resolved

| ID | Answer | Recorded in |
|---|---|---|
| <a id="q3"></a>Q3 | Yes, one member uses an Apple Silicon Mac. | T7 |
| <a id="q4"></a>Q4 | Team has used MySQL, PostgreSQL and SQLite. | T8 |
| <a id="q7"></a>Q7 | Google, for now. | [B5](#b5), [SV2](#sv2) |
| <a id="q6"></a>Q6 | Nine features, 17 points, revised at the MVP on 2026-12-10. | Section 7, [features](features.md) |

---

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-11-29 | First draft from the subject, the additional features catalogue and team answers. | Jean-Marc |
| 2026-11-29 | Milestone 1 date confirmed; added T7 (ARM Mac), T8 (database experience), deployment constraints P1–P4 with a proposed target; Google as OIDC provider; resolved Q3, Q4, Q7. | Jean-Marc |
| 2026-11-29 | Deployment target decided: Azure for Students VM (DigitalOcean as fallback); added consequences P5 to P7. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
| 2026-12-10 | Feature selection final (Q6 resolved): ENG-ADR, ENG-ASYNC, SEC-AUTH and SEC-GDPR added, constraints X19 to X35. | Liam |
