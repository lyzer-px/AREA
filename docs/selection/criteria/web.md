# Web client selection criteria

| | |
|---|---|
| **Status** | Locked on 2026-12-04 - to be confirmed by the whole team |
| **Last updated** | 2026-12-04 |
| **Owner** | Jean-Marc |
| **Rules** | See [README](README.md) (weights, scores, locking) |
| **Constraints** | [constraints](../../requirements/constraints.md) |

## Summary

| ID | Criterion | Weight | Traces to |
|---|---|---|---|
| WC1 | Accessibility | 3 | W3 |
| WC2 | Workflow builder support | 3 | W2 |
| WC3 | Team learning cost | 3 | S2, S3, team (§8) |
| WC4 | Security | 2 | G6, B5 |
| WC5 | API client from OpenAPI | 2 | G4, B2 |
| WC6 | Internationalization | 2 | W4 |
| WC7 | *Withdrawn* (testing and tooling, see below) | - | - |
| WC8 | Build and container fit | 1 | X1, O1, P5 |
| WC9 | Rendering and session gating | 2 | G2, G3, W1, B5 |

Sum of weights: **18**. Maximum weighted total: **90**.

### Deliberately not a criterion

- **Testing and tooling (WC7, withdrawn on 2026-11-30).** Every mainstream web framework (React, Vue, Svelte, Angular) uses the same tools: Vitest or Jest, ESLint, standard GitHub Actions workflows. The criterion would not separate the candidates. Constraint O3 still applies to whichever framework is chosen.
- **Full-stack frameworks used as full-stack** (Next.js, Nuxt, SvelteKit with server logic). Not a criterion: they are filtered out by G2. A server-side rendering framework is allowed as a **rendering layer only**: its server renders pages and relays the session cookie to the HTTP API, holds no business rule, and never calls the database or a third-party service ([ADR 0013](../../decisions/0013-nextjs-web-client.md)). The web client stays a separate codebase from the server, as G2 asks. The selection document must state this limit. WC9 scores what server rendering brings.
- **Raw rendering performance.** The web client shows forms, lists and one builder for a few users. Every candidate is fast enough.

---

## WC1. Accessibility (weight 3)

**Question:** how much does the framework and its ecosystem help us reach WCAG 2 level AA and prove it in an audit?

**Traces to:** W3 (WCAG AA, with a committed audit report: method, tool, screens, fixes, unfixed issues).

**Why weight 3:** it is an explicit requirement evaluated on both clients, and retrofitting accessibility late is expensive, especially on a drag-and-drop builder.

Sub-points to consider when scoring:
- accessible component libraries (keyboard navigation, focus management, ARIA handled for us)
- accessibility lint rules that run in CI
- automated audit tools that integrate with the framework (axe, Lighthouse)
- accessibility of the builder library candidates (keyboard alternative to drag and drop)

| Score | Anchor |
|---|---|
| 1 | No accessible component library and no lint rules; everything must be built and checked by hand. |
| 3 | Accessible components and audit tools exist, but lint rules or builder accessibility need extra work. |
| 5 | Mature accessible component libraries, accessibility lint rules in CI, and audit tools that run against the app with little setup. |

**Evidence to collect in the spike:** run an axe or Lighthouse audit on one form page and record the number of issues; navigate the page with the keyboard only.

---

## WC2. Workflow builder support (weight 3)

**Question:** how well can we build the workflow builder (nodes, their order, one condition with two branches, key-path mapping between nodes) with existing libraries?

**Traces to:** W2 (the builder is web only; its form is free but must be justified).

**Why weight 3:** the builder is the most complex screen in the product and the one evaluators will use. Building it without a library would take a large share of the web effort.

| Score | Anchor |
|---|---|
| 1 | No maintained library for node editors or reorderable lists; the builder must be written from scratch. |
| 3 | Generic drag-and-drop or list libraries exist; a node editor must be assembled from them. |
| 5 | A mature, maintained node-editor or flow library (e.g. a canvas with nodes, edges and custom node components), plus good form libraries for node configuration. |

**Evidence to collect in the spike:** code needed to display three connected nodes and reorder or reconnect them; name and last release date of the library used.

---

## WC3. Team learning cost (weight 3)

**Question:** how long until **our** web team is productive with this framework?

**Traces to:** the team table in [constraints](../../requirements/constraints.md#8-team-constraints) (Liam, Lucas and Edouard have shipped React; Lucas and Edouard have shipped Next.js), S2 (MVP about four weeks after the start), S3 (new technology must pay for itself before the MVP).

**Why weight 3:** the web client carries the builder, accessibility and i18n before the MVP. Losing a week to learning is a real schedule risk.

**Note:** unlike persistence, this criterion separates the candidates here: React has been shipped by three members and Next.js by two, while nobody has shipped Vue, Svelte or Angular.

| Score | Anchor |
|---|---|
| 1 | Nobody in the team knows the framework or its paradigm; the spike did not reach its target. |
| 3 | One member knows it, or it is close to something the team knows; others need about a week. |
| 5 | Several members have shipped with it, or the spike reached every checkpoint with little friction. |

**Bias warning:** prior experience strongly drives this score. Each scorer states their own experience next to their score.

**Evidence to collect in the spike:** checkpoints reached and skipped; main obstacles met (from the spike's `README.md`).

---

## WC4. Security (weight 2)

**Question:** how well does the framework protect the browser side of the product?

**Traces to:** G6 (selection must evaluate security), B5 (OIDC login with Google, which goes through the browser).

**Why weight 2:** business logic and secrets live on the server (G3), which limits what the web client can expose. The browser still handles login redirects and session tokens, and renders user-supplied data (workflow names, service results).

Sub-points to consider when scoring:
- output escaped by default (protection against XSS); how easy it is to bypass by mistake
- guidance or libraries for handling OIDC redirects and storing session tokens safely
- dependency audit tool and size of the dependency tree
- Content Security Policy compatibility of the build output

| Score | Anchor |
|---|---|
| 1 | No escaping by default; injecting user data into the page is the normal way of rendering. |
| 3 | Escapes by default, but raw HTML injection is easy to reach for; large dependency tree to audit. |
| 5 | Escapes by default with an explicit, visibly dangerous opt-out; documented patterns for auth flows; audit tooling and a moderate dependency tree. |

**Evidence to collect in the spike:** render a string containing `<script>` from the API and check it is shown as text; run the dependency audit on the spike and record the result.

---

## WC5. API client from OpenAPI (weight 2)

**Question:** can we generate a typed API client from the server's OpenAPI description, so the web client breaks at build time when the contract changes?

**Traces to:** G4 (the OpenAPI description is the contract between client and server developers), B2 (the server serves it).

**Why weight 2:** it turns contract drift into a compile error instead of a runtime bug, but a hand-written client is possible.

| Score | Anchor |
|---|---|
| 1 | No generator for this framework or language; the client is written and kept in sync by hand. |
| 3 | A generic generator works, but the output needs wrapping to fit the framework's data fetching. |
| 5 | Mature generators produce typed clients (and optionally data-fetching hooks) that fit the framework directly. |

**Evidence to collect in the spike:** generate a client from the backend spike's `/openapi.json` and call `/ping` through it.

---

## WC6. Internationalization (weight 2)

**Question:** how easily can the web client run in at least two languages across the whole main flow?

**Traces to:** W4 (two languages, from registration to AREA creation).

**Why weight 2:** required, but well-understood. Every candidate has some library; the difference is maturity and convenience.

| Score | Anchor |
|---|---|
| 1 | No maintained i18n library; translations must be handled by hand. |
| 3 | Maintained libraries exist but need manual wiring for plurals, dates or language switching. |
| 5 | Mature, widely used i18n libraries with plurals, interpolation, date and number formatting, and runtime language switching. |

**Evidence to collect in the spike:** one page in two languages with a language switcher.

---

## WC8. Build and container fit (weight 1)

**Question:** how well does the web client fit our image pipeline and our small deployment VM?

**Traces to:** X1 (server and web client images built and published on every merge), O1 (Docker Compose), P5 (small VM on limited credit).

**Why weight 1:** every candidate builds into an image, either static files behind a small web server (client-side rendering) or a Node.js server (server-side rendering). This separates close candidates but should never decide alone. Needing a Node.js server is not a fault in itself: WC9 scores what it brings, and this criterion scores what it costs.

| Score | Anchor |
|---|---|
| 1 | Image over 500 MB, no straightforward arm64 build, or high memory use at idle. |
| 3 | Image of a few hundred MB, arm64 build with extra configuration, moderate memory use. |
| 5 | Small image (static files under 50 MB, or a standalone Node.js server under 200 MB), arm64 from the same Dockerfile, low memory use at idle. |

**Evidence to collect in the spike:** final image size, idle memory (`docker stats`), and whether the image builds for both `linux/amd64` and `linux/arm64`.

---

## WC9. Rendering and session gating (weight 2)

**Question:** is the first screen rendered on the server, and is a protected page refused **before** its HTML is sent?

**Traces to:** G3 (rules live in the server: the web client must not show what the API would refuse), W1 (common browsers: the first screen should not depend on a large script), B5 (the OIDC login goes through redirects, which a server can answer directly), [ADR 0013](../../decisions/0013-nextjs-web-client.md) (the reason Next.js was added), G2 (the rendering server stays a rendering layer, see above).

**Why weight 2:** this is what separates client-side rendering from server-side rendering. A client-only build sends the same empty page for every URL, then checks the session in the browser, so a user without access can see a protected screen for a moment. The API still refuses every call, so the risk is what the screen reveals and how it looks, not data loss. Important, but not critical.

Sub-points to consider when scoring:
- the HTML of the first response holds the screen text (readable with scripts turned off)
- a protected URL answers with a redirect to the login page when the session cookie is missing or refused by the API
- the session cookie stays httpOnly: the page scripts never read it
- the node editor, which needs the browser, still works as a client-only part of the page

| Score | Anchor |
|---|---|
| 1 | The HTML is an empty shell for every URL; the session is checked in the browser after the page has loaded. |
| 3 | Server rendering or a server-side guard is possible, but needs extra wiring (a separate server, a proxy rule, or a third-party plugin). |
| 5 | Server rendering by default, with a documented server-side middleware or route guard that redirects before any protected HTML is sent, and client-only components for the parts that need the browser. |

**Evidence to collect in the spike:** `curl -si /dashboard` with no cookie (redirect, or a 200 empty shell); `curl -s /login` (whether the HTML holds the login text).

---

## Scoring sheet template

Copy into `docs/selection/scoring/web/<member>.md` and fill alone.

| Criterion | Weight | Candidate A | Candidate B | Candidate C |
|---|---|---|---|---|
| WC1 Accessibility | 3 | | | |
| WC2 Workflow builder support | 3 | | | |
| WC3 Team learning cost | 3 | | | |
| WC4 Security | 2 | | | |
| WC5 API client from OpenAPI | 2 | | | |
| WC6 Internationalization | 2 | | | |
| WC8 Build and container fit | 1 | | | |
| WC9 Rendering and session gating | 2 | | | |
| **Weighted total (/90)** | | | | |

Below the table, one line per score explaining it and pointing to its evidence. State your own prior experience with each candidate.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-11-30 | First draft: 8 criteria proposed, WC7 (testing and tooling) withdrawn, weights confirmed by Jean-Marc. | Jean-Marc |
| 2026-12-02 | Scoring sheets moved to `scoring/web/<member>.md`. | Jean-Marc |
| 2026-12-04 | WC9 (rendering and session gating, weight 2) added, to compare client-side and server-side rendering. G2 note reworded: a server-side rendering framework is allowed as a rendering layer only. WC8 anchors reworded so that a Node.js server is scored on its size, not refused. References to T4 and T7 replaced (those constraints no longer exist). Sum of weights 18, maximum 90. Locked before scoring; the team must confirm the lock. | Liam |
