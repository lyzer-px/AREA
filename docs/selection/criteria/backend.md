# Backend selection criteria

| | |
|---|---|
| **Status** | Locked on 2026-12-02 |
| **Last updated** | 2026-12-02 |
| **Owner** | Jean-Marc |
| **Rules** | See [README](README.md) (weights, scores, locking) |
| **Constraints** | [constraints](../../requirements/constraints.md) |

## Summary

| ID | Criterion | Weight | Traces to |
|---|---|---|---|
| [BC1](#bc1-openapi-contract-weight-3) | OpenAPI contract | 3 | [B2](../../requirements/constraints.md#b2), [B3](../../requirements/constraints.md#b3), [G4](../../requirements/constraints.md#g4) |
| [BC2](#bc2-background-work-weight-3) | Background work | 3 | [B7](../../requirements/constraints.md#b7), [B8](../../requirements/constraints.md#b8), [X9](../../requirements/constraints.md#x9) |
| [BC3](#bc3-security-weight-3) | Security | 3 | [G6](../../requirements/constraints.md#g6), [B4](../../requirements/constraints.md#b4), [B12](../../requirements/constraints.md#b12), [X8](../../requirements/constraints.md#x8), [X10](../../requirements/constraints.md#x10) |
| [BC4](#bc4-team-learning-cost-weight-3) | Team learning cost | 3 | [S2](../../requirements/constraints.md#s2), [S3](../../requirements/constraints.md#s3) |
| [BC5](#bc5-auth-and-integration-ecosystem-weight-2) | Auth and integration ecosystem | 2 | [B5](../../requirements/constraints.md#b5), [B6](../../requirements/constraints.md#b6), [SV1](../../requirements/constraints.md#sv1) |
| [BC6](#bc6-engine-modelling-weight-2) | Engine modelling | 2 | [B9](../../requirements/constraints.md#b9), [B10](../../requirements/constraints.md#b10), [B11](../../requirements/constraints.md#b11), [B13](../../requirements/constraints.md#b13), [B14](../../requirements/constraints.md#b14), [B16](../../requirements/constraints.md#b16) |
| [BC7](#bc7-testing-and-tooling-weight-2) | Testing and tooling | 2 | [B15](../../requirements/constraints.md#b15), [O3](../../requirements/constraints.md#o3) |
| [BC8](#bc8-container-fit-weight-1) | Container fit | 1 | [O1](../../requirements/constraints.md#o1), [X1](../../requirements/constraints.md#x1), [P5](../../requirements/constraints.md#p5) |

Sum of weights: **19**. Maximum weighted total: **95**.

### Deliberately not a criterion

- **Raw performance (requests per second, latency).** AREA mostly waits on third-party APIs and runs a small number of users. Every realistic candidate is fast enough, so performance would not separate them in a way that matters for this project. It may still be measured in the spikes as information.
- **Popularity.** It only matters through what it produces (libraries, documentation, answers), which [BC4](#bc4-team-learning-cost-weight-3) and [BC5](#bc5-auth-and-integration-ecosystem-weight-2) already measure.

---

## BC1. OpenAPI contract (weight 3)

**Question:** how well does the stack let us serve an OpenAPI description that stays true to the implementation, and prove it with tests?

**Traces to:** [B2](../../requirements/constraints.md#b2) (serve OpenAPI + browsable UI, errors included), [B3](../../requirements/constraints.md#b3) (tests fail on disagreement), [G4](../../requirements/constraints.md#g4) (the spec is the contract between client and server developers).

**Why weight 3:** the clients are built in parallel against this contract. A spec that drifts from the code breaks both clients and fails an explicit requirement.

| Score | Anchor |
|---|---|
| 1 | No generation or validation tooling: the spec is written and maintained by hand, with nothing checking it against the code. |
| 3 | A third-party library generates the spec (from annotations or code) or generates server code from the spec, but contract tests need extra tools and manual setup. |
| 5 | First-class support: the spec is generated from the types or the code is generated from the spec, a documentation UI is built in, and request/response validation or contract testing is available with little setup. |

**Evidence to collect in the spike:** code, dependencies and workarounds needed to serve `/openapi.json` and a docs UI for `/ping`; whether the documented error responses appear in the spec; how a mismatch would be detected.

---

## BC2. Background work (weight 3)

**Question:** how easily can the server run hooks (polling schedulers, workers) next to the HTTP API, reliably and with clean shutdown?

**Traces to:** [B7](../../requirements/constraints.md#b7) (hooks run with no client open), [B8](../../requirements/constraints.md#b8) (no duplicate processing; scheduling is a documented decision), [X9](../../requirements/constraints.md#x9) (the health endpoint reports what runs the hooks).

**Why weight 3:** hooks are the core of the product. If they are fragile, nothing triggers.

| Score | Anchor |
|---|---|
| 1 | Long-running background work needs a separate runtime, external process manager or workarounds the language is not designed for. |
| 3 | Possible with standard tools or a well-known library, but concurrency or shutdown needs care and boilerplate. |
| 5 | Native concurrency primitives and mature scheduling libraries: a ticker and a worker pool run next to the HTTP server in a few lines, with graceful shutdown. |

**Evidence to collect in the spike:** code and dependencies needed to add a background task logging every N seconds while `/ping` still answers; behaviour on `docker stop` (clean shutdown or killed).

---

## BC3. Security (weight 3)

**Question:** how well does the stack help us build and maintain a secure server?

**Traces to:** [G6](../../requirements/constraints.md#g6) (selection must evaluate security), [B4](../../requirements/constraints.md#b4) (password storage), [B12](../../requirements/constraints.md#b12) (no evaluation of user code), [X8](../../requirements/constraints.md#x8) (no secrets in logs), [X10](../../requirements/constraints.md#x10) (no stack traces or connection strings exposed).

**Why weight 3:** required explicitly in every selection document, and the product stores third-party credentials for its users.

Sub-points to consider when scoring:
- dependency vulnerability scanning tool available and easy to run in CI
- number and severity of known vulnerabilities in the framework and its usual dependencies
- secure defaults (error pages without stack traces, safe handling of headers and input)
- maintained libraries for password hashing (argon2id or bcrypt) and for authenticated encryption
- size of the dependency tree (each dependency is attack surface)

| Score | Anchor |
|---|---|
| 1 | No dependency audit tool, unsafe defaults (stack traces exposed by default), or a recent history of serious unpatched vulnerabilities. |
| 3 | Audit tooling exists through third parties; defaults are acceptable once configured; large dependency tree to watch. |
| 5 | Official audit tooling, secure defaults out of the box, small dependency tree, maintained crypto and hashing libraries. |

**Evidence to collect in the spike:** run the audit tool on the spike and record the result; count the direct and transitive dependencies; trigger an error and check what the response exposes.

---

## BC4. Team learning cost (weight 3)

**Question:** how long until **our** team (not developers in general) is productive with this stack?

**Traces to:** [S2](../../requirements/constraints.md#s2) (MVP about four weeks after the start), [S3](../../requirements/constraints.md#s3) (new technology must pay for itself before the MVP).

**Why weight 3:** with a fixed MVP date, a stack the team cannot learn in time puts the whole schedule at risk.

| Score | Anchor |
|---|---|
| 1 | Nobody in the team knows the language or its paradigm; the spike did not reach `/ping`. |
| 3 | At least one member knows the language; others need about a week to contribute; the spike reached `/ping` with some struggle. |
| 5 | Several members already know it, or the spike reached all checkpoints with clear documentation and little friction. |

**Bias warning:** the spike author's prior experience strongly affects this score. Each scorer states their own experience with the candidate next to their score.

**Evidence to collect in the spike:** checkpoints reached and skipped; main obstacles met (from the spike's `README.md`); quality of the official documentation for the problems met.

---

## BC5. Auth and integration ecosystem (weight 2)

**Question:** how much existing, maintained code can we reuse for OIDC login, OAuth 2.0 delegated access and the third-party services?

**Traces to:** [B5](../../requirements/constraints.md#b5) (OIDC with Google), [B6](../../requirements/constraints.md#b6) (OAuth 2.0 with token refresh), [SV1](../../requirements/constraints.md#sv1) (libraries or SDKs for the tentative services: GitHub, Google, Discord, Spotify).

**Why weight 2:** it saves a lot of time, but all these APIs are plain HTTP + JSON, so the worst case is writing clients by hand.

| Score | Anchor |
|---|---|
| 1 | No maintained OAuth2/OIDC library; every provider and service must be implemented by hand. |
| 3 | Generic OAuth2/OIDC libraries exist; service SDKs exist for some providers, others are called by hand. |
| 5 | Mature OAuth2/OIDC libraries with token refresh, and official or well-maintained SDKs for most of the tentative services. |

**Evidence to collect:** list the library or SDK found for each provider, with its last release date. Optional spike checkpoint: one OAuth2 login with GitHub.

---

## BC6. Engine modelling (weight 2)

**Question:** how cleanly can the language express the workflow engine: node types behind a common interface, declared output keys, save-time validation and a registry of connectors?

**Traces to:** [B9](../../requirements/constraints.md#b9) to [B11](../../requirements/constraints.md#b11) (workflow structure, validation at save time, declared keys), [B13](../../requirements/constraints.md#b13) (machine-readable catalogue), [B14](../../requirements/constraints.md#b14) (extensibility, `HOWTOCONTRIBUTE.md`), [B16](../../requirements/constraints.md#b16) (business logic behind abstractions).

**Why weight 2:** this shapes the code we will write most, but any mainstream language can do it with more or less ceremony.

| Score | Anchor |
|---|---|
| 1 | No interfaces or equivalent, weak typing makes validation fragile, JSON schema handling must be built from scratch. |
| 3 | Interfaces and JSON handling are available, but validation and registration need a lot of boilerplate. |
| 5 | Interfaces or traits, typed (de)serialization, JSON Schema validation libraries; adding a node type is one new file plus one registration line. |

**Evidence to collect:** optional spike checkpoint: a `Node` interface with two implementations, registered at start-up and listed by an endpoint.

---

## BC7. Testing and tooling (weight 2)

**Question:** how good are the test framework, linter and CI integration?

**Traces to:** [B15](../../requirements/constraints.md#b15) (unit and functional tests on success and failure paths), [O3](../../requirements/constraints.md#o3) (lint, test and build on every contribution).

**Why weight 2:** needed from the MVP onwards, but every mainstream stack has something usable.

| Score | Anchor |
|---|---|
| 1 | No standard test framework or linter; CI setup is manual and fragile. |
| 3 | Third-party test framework and linter, standard GitHub Actions setup with some configuration. |
| 5 | Built-in test runner and formatter, mature linter, ready-made GitHub Actions; HTTP handlers are easy to test without starting a server. |

**Evidence to collect in the spike:** one test for `/ping` and one lint run; configuration needed to make both run in a GitHub Actions workflow.

---

## BC8. Container fit (weight 1)

**Question:** how well does the stack fit our containers and our small deployment VM?

**Traces to:** [O1](../../requirements/constraints.md#o1) (Docker Compose), [X1](../../requirements/constraints.md#x1) (images built and published on every merge), [P5](../../requirements/constraints.md#p5) (small VM on limited student credit).

**Why weight 1:** almost every modern stack runs in Docker. This criterion separates close candidates but should never decide alone.

| Score | Anchor |
|---|---|
| 1 | Large image (over 1 GB), no official arm64 base image, high memory use at idle. |
| 3 | Medium image (a few hundred MB), multi-architecture base images available, moderate memory use. |
| 5 | Small image (under 50 MB, e.g. a static binary on a minimal base), trivial multi-architecture builds, low memory use at idle. |

**Evidence to collect in the spike:** final image size, idle memory (`docker stats`), and whether the image builds for both `linux/amd64` and `linux/arm64`.

---

## Scoring sheet template

Copy into `docs/selection/scoring/backend/<member>.md` and fill alone.

| Criterion | Weight | Candidate A | Candidate B | Candidate C |
|---|---|---|---|---|
| [BC1](#bc1-openapi-contract-weight-3) OpenAPI contract | 3 | | | |
| [BC2](#bc2-background-work-weight-3) Background work | 3 | | | |
| [BC3](#bc3-security-weight-3) Security | 3 | | | |
| [BC4](#bc4-team-learning-cost-weight-3) Team learning cost | 3 | | | |
| [BC5](#bc5-auth-and-integration-ecosystem-weight-2) Auth and integrations | 2 | | | |
| [BC6](#bc6-engine-modelling-weight-2) Engine modelling | 2 | | | |
| [BC7](#bc7-testing-and-tooling-weight-2) Testing and tooling | 2 | | | |
| [BC8](#bc8-container-fit-weight-1) Container fit | 1 | | | |
| **Weighted total (/95)** | | | | |

Below the table, one line per score explaining it and pointing to its evidence. State your own prior experience with each candidate.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-11-30 | First draft: 8 criteria, weights confirmed by Jean-Marc. | Jean-Marc |
| 2026-12-02 | References to T1, T2, T5 and T7 removed from BC4 and BC8: those constraints no longer exist. Locked before scoring. | Jean-Marc |
| 2026-12-02 | Scoring sheets moved to `scoring/backend/<member>.md`. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
