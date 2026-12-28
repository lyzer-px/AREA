# Mobile client selection criteria

| | |
|---|---|
| **Status** | Draft - to be locked by the whole team before any scoring |
| **Last updated** | 2026-11-30 |
| **Owner** | Jean-Marc |
| **Rules** | See [README](README.md) (weights, scores, locking) |
| **Constraints** | [constraints](../../requirements/constraints.md) |

## Summary

| ID | Criterion | Weight | Traces to |
|---|---|---|---|
| [MC1](#mc1-android-build-pipeline-weight-3) | Android build pipeline | 3 | [MO1](../../requirements/constraints.md#mo1), [O1](../../requirements/constraints.md#o1), [X2](../../requirements/constraints.md#x2), T7 |
| [MC2](#mc2-team-learning-cost-weight-3) | Team learning cost | 3 | T3, [S2](../../requirements/constraints.md#s2), [S3](../../requirements/constraints.md#s3) |
| [MC3](#mc3-accessibility-weight-3) | Accessibility | 3 | [MO4](../../requirements/constraints.md#mo4) |
| [MC4](#mc4-security-and-mobile-login-weight-3) | Security and mobile login | 3 | [G6](../../requirements/constraints.md#g6), [MO5](../../requirements/constraints.md#mo5), [B5](../../requirements/constraints.md#b5) |
| [MC5](#mc5-api-client-from-openapi-weight-2) | API client from OpenAPI | 2 | [G4](../../requirements/constraints.md#g4), [B2](../../requirements/constraints.md#b2) |
| [MC6](#mc6-internationalization-weight-2) | Internationalization | 2 | [MO4](../../requirements/constraints.md#mo4) |
| <a id="mc7"></a>MC7 | *Withdrawn* (code sharing with web, see below) | - | - |

Sum of weights: **16**. Maximum weighted total: **80**.

### Why this layer is weighted toward risk

Nobody in the team has shipped a mobile application, and mobile is owned by one person who also works on the backend (T3). Four of the six criteria carry weight 3 because each one, done badly, could leave the mobile client undeliverable by the MVP.

### Deliberately not a criterion

- **Code sharing with web ([MC7](#mc7), withdrawn on 2026-11-30).** Web and mobile are owned by different members and built in parallel. Both already stay consistent through the OpenAPI contract ([MC5](#mc5-api-client-from-openapi-weight-2)). Shared code would add coupling between the two clients without reducing project risk, and the criterion would favour one technology for a reason the project does not need.
- **Configurable server address ([MO2](../../requirements/constraints.md#mo2)).** Every candidate handles a user-editable setting easily, so it would not separate them. [MO2](../../requirements/constraints.md#mo2) still applies to whichever framework is chosen.
- **iOS support.** A bonus only ([MO1](../../requirements/constraints.md#mo1)). It must not influence the score; it may be mentioned as a tie-breaker in the selection document.
- **Raw performance and animations.** The mobile client lists workflows and execution records. Every candidate is fast enough.

---

## MC1. Android build pipeline (weight 3)

**Question:** how reliably can we produce an installable Android application inside Docker and in CI, on every team machine?

**Traces to:** [MO1](../../requirements/constraints.md#mo1) (installable Android application), [O1](../../requirements/constraints.md#o1) (the whole product builds with Docker Compose, including the APK), [X2](../../requirements/constraints.md#x2) (a release automatically carries the APK), T7 (one member uses an ARM Mac).

**Why weight 3:** without a reproducible APK build, the mobile client fails [O1](../../requirements/constraints.md#o1) and the release pipeline ([X2](../../requirements/constraints.md#x2)), whatever the quality of the app itself. Android build images are frequently amd64-only, which makes builds on the ARM Mac a real risk.

| Score | Anchor |
|---|---|
| 1 | No maintained Docker image or documented container build; the APK can only be built from a configured developer machine. |
| 3 | Community Docker images exist and work in CI (amd64), but local container builds on arm64 fail or need emulation. |
| 5 | Documented container build with maintained images, works in GitHub Actions, and works or has a documented workaround on arm64. |

**Evidence to collect in the spike:** whether a debug APK builds with `docker compose` and what it required; image size; result of the same build on the ARM Mac; install the APK on a device or emulator.

---

## MC2. Team learning cost (weight 3)

**Question:** how long until the mobile owner (and anyone helping) is productive with this framework, starting with no mobile experience?

**Traces to:** T3 (nobody has shipped mobile; one owner shared with backend), [S2](../../requirements/constraints.md#s2) (MVP about four weeks after the start), [S3](../../requirements/constraints.md#s3) (new technology must pay for itself before the MVP).

**Why weight 3:** the mobile owner splits time with the backend. Every day spent learning comes out of both layers.

Sub-points to consider when scoring:
- closeness to a language the team already knows (C++, Go, JavaScript/TypeScript, React)
- quality of official documentation and getting-started path
- tooling friction: emulator setup, hot reload, error messages

| Score | Anchor |
|---|---|
| 1 | New language and new paradigm for the whole team; the spike did not reach its target. |
| 3 | New framework but a familiar language or paradigm; the spike reached its target with some struggle. |
| 5 | Builds on something the team already uses, or the spike reached every checkpoint with clear documentation. |

**Bias warning:** state your own experience next to your score.

**Evidence to collect in the spike:** checkpoints reached and skipped; main obstacles met (from the spike's `README.md`).

---

## MC3. Accessibility (weight 3)

**Question:** how much does the framework help us reach WCAG 2 level AA on Android and prove it in an audit?

**Traces to:** [MO4](../../requirements/constraints.md#mo4) (WCAG AA on the mobile client, with the audit report required for both clients).

**Why weight 3:** explicit requirement, audited on both clients. Cross-platform frameworks differ a lot in how their widgets are exposed to Android's screen reader.

Sub-points to consider when scoring:
- widgets exposed correctly to TalkBack (Android screen reader)
- accessibility labels, roles and focus order controllable from the framework
- support for system font scaling and sufficient touch target sizes
- tooling: Android Accessibility Scanner, framework-specific checks or tests

| Score | Anchor |
|---|---|
| 1 | Widgets are not exposed to TalkBack, or labels cannot be set; no testing support. |
| 3 | TalkBack works with manual labelling; font scaling partly supported; audits done by hand with Android tools. |
| 5 | Widgets accessible by default, labels and semantics easy to set, font scaling respected, accessibility checks available in tests. |

**Evidence to collect in the spike:** navigate the spike screen with TalkBack enabled; run Android Accessibility Scanner and record the findings; set the system font to the largest size and check the layout.

---

## MC4. Security and mobile login (weight 3)

**Question:** how well does the framework support secure login and secure storage on Android?

**Traces to:** [G6](../../requirements/constraints.md#g6) (selection must evaluate security), [MO5](../../requirements/constraints.md#mo5) (local and OIDC login work on mobile), [B5](../../requirements/constraints.md#b5) (OIDC with Google).

**Why weight 3:** OIDC on mobile is harder than in a browser: the login must open in the system browser, return to the app through a redirect, and protect the authorization code (PKCE). Tokens must then be stored where other apps cannot read them. A weak implementation is both a security issue and a failed requirement.

Sub-points to consider when scoring:
- maintained library for OAuth 2.0 / OIDC with PKCE through the system browser
- handling of redirect URIs back into the app (custom scheme or app links)
- secure storage backed by the Android Keystore
- dependency audit tooling and size of the dependency tree

| Score | Anchor |
|---|---|
| 1 | No maintained OIDC library; login would have to use an embedded web view (rejected by Google) or be written by hand; no secure storage. |
| 3 | Community libraries cover OIDC and secure storage, but redirect handling needs native configuration and debugging. |
| 5 | Maintained OIDC library with PKCE and system browser, documented redirect setup, Keystore-backed secure storage, audit tooling available. |

**Evidence to collect in the spike:** complete one Google login on a device or emulator and return to the app; store a token in secure storage and confirm it is not in plain app files; run the dependency audit.

---

## MC5. API client from OpenAPI (weight 2)

**Question:** can we generate a typed API client from the server's OpenAPI description for this framework?

**Traces to:** [G4](../../requirements/constraints.md#g4) (the OpenAPI description is the contract between client and server developers), [B2](../../requirements/constraints.md#b2) (the server serves it).

**Why weight 2:** it turns contract drift into a build error, but a hand-written client remains possible for the limited set of mobile screens.

| Score | Anchor |
|---|---|
| 1 | No generator for this language; the client is written and kept in sync by hand. |
| 3 | A generic generator works, but the output needs adaptation or manual fixes. |
| 5 | Mature generator producing a typed client that is used as is. |

**Evidence to collect in the spike:** generate a client from the backend spike's `/openapi.json` and call `/ping` from the app.

---

## MC6. Internationalization (weight 2)

**Question:** how easily can the mobile client run in at least two languages?

**Traces to:** [MO4](../../requirements/constraints.md#mo4) (two languages on the mobile client, like the web client).

**Why weight 2:** required, but every candidate has a reasonable solution. The difference is convenience and maturity.

| Score | Anchor |
|---|---|
| 1 | No maintained i18n support; translations handled by hand. |
| 3 | Libraries exist but need manual setup for plurals, formats or switching language at runtime. |
| 5 | Official or mature i18n support with plurals, formatting, and following the device language with a manual override. |

**Evidence to collect in the spike:** one screen in two languages, following the device language.

---

## Scoring sheet template

Copy into `docs/selection/scoring/mobile/<member>.md` and fill alone.

| Criterion | Weight | Candidate A | Candidate B | Candidate C |
|---|---|---|---|---|
| [MC1](#mc1-android-build-pipeline-weight-3) Android build pipeline | 3 | | | |
| [MC2](#mc2-team-learning-cost-weight-3) Team learning cost | 3 | | | |
| [MC3](#mc3-accessibility-weight-3) Accessibility | 3 | | | |
| [MC4](#mc4-security-and-mobile-login-weight-3) Security and mobile login | 3 | | | |
| [MC5](#mc5-api-client-from-openapi-weight-2) API client from OpenAPI | 2 | | | |
| [MC6](#mc6-internationalization-weight-2) Internationalization | 2 | | | |
| **Weighted total (/80)** | | | | |

Below the table, one line per score explaining it and pointing to its evidence. State your own prior experience with each candidate.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-11-30 | First draft: 7 criteria proposed, MC7 (code sharing with web) withdrawn, weights confirmed by Jean-Marc. | Jean-Marc |
| 2026-12-02 | Scoring sheets moved to `scoring/mobile/<member>.md`. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
