# Stack constraints

| | |
|---|---|
| **Status** | Draft - to be reviewed by the whole team |
| **Last updated** | 2026-11-29 |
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
| G1 | The product is three parts: an application server, a web client and a mobile client. | All | F | Subject -Your objectives |
| G2 | Full-stack frameworks are strongly discouraged: clients and server must be separate codebases. | Server, Web | F | Subject -Clients & Server |
| G3 | Business logic and rules live in the server; clients only handle presentation and interaction. | All | F | Subject -Clients & Server |
| G4 | Clients and server are built in parallel by different members; the OpenAPI description is the contract between them. | All | C | Subject -Clients & Server |
| G5 | Quantities for M = 4: at least 5 services (at least 3 using OAuth2), Actions + REActions >= 10, additional features difficulty >= 8. Counted on the less complete client. | All | C | Subject -Deliverables and expectations |
| G6 | Each selection document must evaluate candidates against relevant criteria **including security**, and be backed by practical evidence (exploratory code). | All | F | Subject -Milestone 1 |
| G7 | Decisions may change later, provided the change, its reason and its consequences are documented. | All | C | Subject -Your timeline |

## 2. Application server

| ID | Constraint | Type | Source |
|---|---|---|---|
| B1 | Expose an HTTP API consumed by both clients. | F | Subject -Clients & Server |
| B2 | Serve an **OpenAPI** description of the HTTP API together with a browsable interface, covering every endpoint the clients call, error responses included. | F+C | Subject -Clients & Server |
| B3 | Tests must fail when the implementation and the OpenAPI description disagree. | C | Subject -Clients & Server, -Milestone 3 |
| B4 | Local authentication (username + password) with account confirmation. | C | Subject -Functional requirements |
| B5 | Authentication through an external identity provider using **OIDC**. Provider chosen for now: **Google**. | C | Subject -Authentication and delegated access, Team |
| B6 | Delegated access through each service's authorization mechanism (commonly **OAuth 2.0**), with credentials stored so hooks can act while the user is away (token refresh). | C | Subject -Authentication and delegated access |
| B7 | **Hooks** detect Actions and start workflows with no client open: the server needs a long-running background scheduler or worker. | F+C | Subject -Hooks |
| B8 | Hooks must not treat the same occurrence as a new event indefinitely; event identification, scheduling and persistence are documented decisions. | C | Subject -Hooks |
| B9 | Workflow engine: linear chain, at most one non-nested condition with two terminating branches, >= 4 reaction nodes demonstrable, no structural maximum. | C | Subject -Workflows |
| B10 | Structural validity is checked **when a workflow is saved**, including key-path references to undeclared keys. | C | Subject -Workflows, -Data between nodes |
| B11 | Each node type declares the keys it publishes; missing runtime values are handled deterministically according to a documented model. | C | Subject -Data between nodes |
| B12 | Key-path substitution (`{{ node.key }}`) replaces data only and **never evaluates user-supplied code** (rules out general-purpose template engines that can call functions). | C | Subject -Data between nodes |
| B13 | Serve a machine-readable, documented, versionable catalogue of Services, Actions and REActions that clients consume without hard-coding it. | C | Subject -Service discovery |
| B14 | `HOWTOCONTRIBUTE.md` must explain how to add Services, Actions, REActions and workflow nodes: the connector model must be extensible. | C | Subject -Documentation |
| B15 | Unit and functional tests cover important success and failure paths. | C | Subject -Milestone 3 |
| B16 | Business logic is isolated behind abstractions. | C | Subject -Milestone 3 |

## 3. Persistence

| ID | Constraint | Type | Source |
|---|---|---|---|
| D1 | Store users, local credentials, linked external identities, and delegated third-party credentials; the linking model and credential lifecycle are documented. | C | Subject -Authentication and delegated access |
| D2 | Store workflows of variable length (trigger, reactions, optional condition with two branches) without encoding a maximum. | C | Subject -Workflows |
| D3 | Persist hook state so an event is not processed twice (e.g. a uniqueness guarantee on event identifiers or a stored cursor). | C | Subject -Hooks |
| D4 | Store execution history: the mobile client shows what workflows did. | C | Subject -Workflows |
| D5 | The persistence model and important data structures are documented and defended. | C | Subject -Documentation, -Milestone 3 |
| D6 | Runs in a container inside Docker Compose, with schema changes applied reproducibly (migrations). | F | Subject -Reproducible construction |

## 4. Web client

| ID | Constraint | Type | Source |
|---|---|---|---|
| W1 | Runs in common browsers. | F | Subject -Clients & Server |
| W2 | Hosts the **workflow builder** (nodes and data mapping are edited from the web client only); its form is free but must be justified. | C | Subject -Workflows |
| W3 | Meets **WCAG 2 level AA**, with a committed audit report (method, tool, screens, fixes, unfixed issues and why). | C | Subject -Clients & Server, -Milestone 3 |
| W4 | Usable in at least **two languages** on the whole main flow (registration → AREA creation). | C | Subject -Clients & Server |
| W5 | Responsive, visually consistent and intuitive. | C | Subject -Milestone 3 |

## 5. Mobile client

| ID | Constraint | Type | Source |
|---|---|---|---|
| MO1 | Targets **Android** and produces an **installable application**. iOS is an optional bonus. | F | Subject -Clients & Server |
| MO2 | The application server's network address is configurable by the user. | C | Subject -Clients & Server |
| MO3 | Lists workflows, enables/disables them and shows what they did. Building workflows is out of scope. | C | Subject -Workflows |
| MO4 | Meets WCAG 2 level AA and supports at least two languages, like the web client. | C | Subject -Clients & Server |
| MO5 | Login (local and OIDC) works on mobile, not only in the browser. | C | Subject -Functional requirements |

## 6. Build, delivery and operations

| ID | Constraint | Type | Source |
|---|---|---|---|
| O1 | The whole product is reproducibly buildable and runnable with **Docker Compose**; server and web client reachable locally; an installable Android app is produced. | F | Subject -Reproducible construction |
| O2 | Documentation states the commands and the resulting endpoints and artifacts. | C | Subject -Reproducible construction |
| O3 | On every contribution, automation runs the linter, the tests and the build; failures are visible on the contribution. | F+C | Subject -Milestone 2 |
| O4 | By the final milestone, deployment runs without manual steps. | C | Subject -Milestone 3 |
| O5 | Demonstrations depending on unreliable third parties need a fallback recording. | C | Subject -Milestone 3 |

## 7. Constraints from the selected additional features

Features we are leaning toward (not final): **SYS-RELEASE (2), SYS-SECRETS (1), SYS-HEALTH (1), ENG-ADMIN (2), ENG-TEMPLATES (3)** - total 9 >= 8.
If the selection changes, update this section and every criterion that cites it.

| ID | Constraint | Layer | Type | Source |
|---|---|---|---|---|
| X1 | Every merge to main builds the **server and web client images** once, tags them with the commit, and publishes them to a registry. | Server, Web, CI | F | SYS-RELEASE |
| X2 | A version tag produces a release automatically: references the published images, carries the Android APK, lists a changelog generated from history. | CI, Mobile | C | SYS-RELEASE |
| X3 | Deployment runs the **published images** and never builds on its target; the running product reports its version, traceable to a release and commit. | Server, Ops | F | SYS-RELEASE |
| X4 | A failed post-deployment check stops the deployment and restores the previous release with no human action; one documented command redeploys any earlier release. | Ops | F+C | SYS-RELEASE |
| X5 | A live CI status badge in `README.md`. | CI | C | SYS-RELEASE |
| X6 | Secret scanning over current content **and history** is clean (or leaked secrets are documented as revoked). | CI | C | SYS-SECRETS |
| X7 | A complete `.env.example` documents every variable; a fresh clone configured from it starts the product. | All | C | SYS-SECRETS |
| X8 | Secrets reach containers through the environment or an orchestrator secret mechanism, never through committed files or baked images; no secret appears in any log. | All | C | SYS-SECRETS |
| X9 | A machine-readable health endpoint reports each dependency separately: at least the database, the third-party authentication providers and whatever runs the hooks. | Server | C | SYS-HEALTH |
| X10 | Health checks are bounded: the endpoint answers within **one second** even when a dependency is unreachable, and exposes no secret, connection string or stack trace. | Server | C | SYS-HEALTH |
| X11 | An administrator role protects an administration area; a normal user is refused. | Server, Web | C | ENG-ADMIN |
| X12 | Disabling a user prevents them from authenticating (existing sessions/tokens included); disabling a service stops every AREA that depends on it from triggering. | Server, DB | C | ENG-ADMIN |
| X13 | Administrators can inspect user AREA **without learning third-party tokens**. | Server, DB | C | ENG-ADMIN |
| X14 | State-changing administrative actions are audited with actor and time (audit log). | Server, DB | C | ENG-ADMIN |
| X15 | An AREA is exported from the web client as a **single portable file** containing no credentials or tokens. | Server, Web | C | ENG-TEMPLATES |
| X16 | Import binds the template to the importing user's own subscriptions; a missing subscription is reported by name and **nothing is created** (import is atomic). | Server, DB | C | ENG-TEMPLATES |
| X17 | A tampered or structurally invalid definition is rejected at import and nothing is created. | Server | C | ENG-TEMPLATES |
| X18 | The template format is documented and versioned, including a policy for older versions. | Server | C | ENG-TEMPLATES |

## 8. Team constraints

### Members and planned roles

| Member | Planned role | Has shipped with |
|---|---|---|
| Jean-Marc | Backend, mobile | C++ (Asio), Go (Gin) |
| Liam | CI, backend, deployment, Docker | React |
| Lucas | Frontend, backend support | React, Next.js, Node.js |
| Edouard | Frontend | React, Next.js |

### Consequences

| ID | Constraint | Type | Source |
|---|---|---|---|
| T1 | The bootstrap asks for three backend spike candidates **nobody has shipped with**. Go/Gin (Jean-Marc) and Node.js (Lucas) are already shipped, so they cannot be "new" candidates. If either is spiked, it is labelled as a *baseline* and the prior experience is stated in `spikes/DISTANCE.md`. | F | Team, Bootstrap -Three timeboxed spikes |
| T2 | Stated preference: **backend in Go with Gin**. Recorded openly as a bias, to be confirmed or rejected by evidence, not assumed. | C | Team |
| T3 | Nobody has shipped a mobile application. Whatever mobile technology is chosen is new to the whole team, and mobile is owned by one person (Jean-Marc, also on backend). Learning curve and documentation quality weigh heavily for mobile. | C | Team |
| T4 | Three of four members have shipped with React. This lowers the risk of React-based options for the web client, but G2 still excludes using Next.js as a full-stack framework. | C | Team |
| T5 | Backend capacity is about 2.5 people (Jean-Marc, Liam, part of Lucas). The backend stack must allow 5+ connectors and the engine to be built in parallel by people with different backgrounds. | C | Team |
| T6 | Mixed machines (Linux, Windows, macOS). Builds and scripts must work on all three: containers for every build step, no host-specific tooling, consistent line endings. | F+C | Team |
| T7 | One member uses an **Apple Silicon (ARM) Mac**. Every image we build or depend on must run on both `amd64` and `arm64` (multi-architecture images, or base images that publish both). A technology whose toolchain or images are amd64-only is eliminated. | F | Team |
| T8 | Team database experience: **MySQL, PostgreSQL, SQLite**. Choosing one of these lowers the persistence risk. A database nobody has used must justify its learning cost against S2. | C | Team |

## 9. Schedule

| ID | Constraint | Type | Source |
|---|---|---|---|
| S1 | Project started the week of 2026-11-23. **Milestone 1 (Plan) presentation: 2026-11-30.** | F | Subject -Milestone 1, Team |
| S2 | **MVP** ≈ four weeks after the start (estimate: ~2026-12-21). This falls just before the winter break, so effective working time is likely shorter. | F+C | Subject -Milestone 2 |
| S3 | Limited time to learn new technology: every new technology in the stack must pay for itself before the MVP. | C | S2, T1–T8 |

The MVP date is an estimate until confirmed (see Q1).

## 9b. Deployment target

| ID | Constraint | Type | Source |
|---|---|---|---|
| P1 | The deployment target must run **long-lived processes**: the hook scheduler/worker (B7) must keep running with no inbound traffic. Platforms that put free services to sleep when idle are eliminated for the server. | F | B7 |
| P2 | The target must run **published container images** pulled from a registry, never build on the target, and allow an automatic rollback to the previous image tag (X1, X3, X4). | F | SYS-RELEASE |
| P3 | The database must persist for the whole project (several months). Free databases that expire after a fixed period are eliminated. | F | D1–D4 |
| P4 | Academic project: the target must cost nothing for the team, using free tiers or student credits. | F | Team |

**Decided (to be recorded in an ADR):** one small Linux virtual machine on **Azure for Students**, running the same Docker Compose stack as local development and pulling tagged images from GitHub Container Registry (GHCR). Azure for Students provides cloud credit with no credit card required, which satisfies P4. Fallback if the Azure credit is unavailable or runs out: a DigitalOcean droplet paid with GitHub Student Developer Pack credit.

| ID | Consequence of this choice | Type | Source |
|---|---|---|---|
| P5 | The credit is limited and consumed by every resource: the VM must stay small, and unused resources (extra VMs, disks, public IPs) must be deleted. Credit consumption is checked regularly by the deployment owner. | C | P4 |
| P6 | The Azure subscription belongs to one student account. Access for the other members and for the CI pipeline (deployment key or service principal) must be set up and documented, and the account owner is a single point of failure. | C | Team, O4 |
| P7 | We operate the VM ourselves: OS updates, firewall, HTTPS certificates and Docker installation are our responsibility, unlike a managed platform. | C | P1, P2 |

Considered and rejected for the server:

- **Netlify**: static sites and serverless functions only. Cannot run workers or a database (fails P1, P3).
- **Render free tier**: free web services sleep after 15 minutes without traffic, there is no free background worker, and free Postgres expires after 30 days (fails P1, P3).
- **Oracle Cloud Always Free**: free with no time limit, but needs a credit card, free ARM capacity is often unavailable, and the free ARM allowance was recently reduced. Kept as a backup option only.

## 10. Services (tentative)

Tentative set: **GitHub, Google (Gmail / Drive / Calendar), Discord, Spotify, plus a non-OAuth service (timer or weather)**.

| ID | Constraint | Type | Source |
|---|---|---|---|
| SV1 | The backend language should have maintained HTTP clients or SDKs and OAuth2 support for these services, or the APIs must be simple enough to call directly. | C | G5, B6 |
| SV2 | Several providers (e.g. Google, Spotify) restrict which accounts can use an app in development mode: test accounts must be registered in advance for demos and evaluations. Since Google is also our OIDC provider (B5), this applies to **login itself**: an evaluator's Google account must be registered as a test user, or local login must be used for the demo. | C | Provider policies, B5 |
| SV3 | Webhook-based detection needs a public URL, which a local Docker Compose stack does not have: polling must work for every hook, and webhooks are an optimisation. | C | B7, O1 |

## 11. Open questions

| ID | Question | Blocks | Owner |
|---|---|---|---|
| Q1 | Exact MVP date (Milestone 1 confirmed: 2026-11-30). | S2, planning | - |
| Q2 | Who owns the Azure for Students subscription, and how do other members and the CI pipeline get access (P6)? | P5–P7, X1–X4, O4 | Liam |
| Q5 | Final services list and which ones use OAuth2. | G5, SV1, SV2 | - |
| Q6 | Final selection of additional features (revisable once at the MVP). | Section 7 | Team |

### Resolved

| ID | Answer | Recorded in |
|---|---|---|
| Q3 | Yes, one member uses an Apple Silicon Mac. | T7 |
| Q4 | Team has used MySQL, PostgreSQL and SQLite. | T8 |
| Q7 | Google, for now. | B5, SV2 |

---

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-11-29 | First draft from the subject, the additional features catalogue and team answers. | Jean-Marc |
| 2026-11-29 | Milestone 1 date confirmed; added T7 (ARM Mac), T8 (database experience), deployment constraints P1–P4 with a proposed target; Google as OIDC provider; resolved Q3, Q4, Q7. | Jean-Marc |
| 2026-11-29 | Deployment target decided: Azure for Students VM (DigitalOcean as fallback); added consequences P5 to P7. | Jean-Marc |
