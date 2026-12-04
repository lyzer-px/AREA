# Front-end spikes: protocol and distance

| | |
|---|---|
| **Status** | Protocol fixed, then reduced on 2026-12-04 - spikes written, not run |
| **Last updated** | 2026-12-04 |
| **Owner** | Liam |
| **Criteria** | [web](../../criteria/web.md) |

This file has two parts. The **protocol** is fixed before any spike is run and is not changed afterwards. The **results** are filled in after the last spike.

The three spikes were written on a machine with no Node.js and no Docker. Their code exists, but no checkpoint has been verified yet. A spike counts as run only when the verification commands below have been run and their results recorded in its `README.md`.

---

## Part 1. Protocol

### Candidates

Two server-side rendering (SSR) frameworks and one client-side rendering (CSR) framework. React is the CSR candidate, so that the CSR and SSR comparison inside React (Vite against Next.js) is not mixed with a change of library. Nuxt brings a second SSR framework from another ecosystem, Vue.

| Folder | Framework | Rendering | Library | Run by | Prior experience of the person running it |
|---|---|---|---|---|---|
| [nuxt/](nuxt/README.md) | Nuxt 4 | Server (SSR) | Vue 3 | Liam | Never shipped with Vue or Nuxt (see [constraints](../../../requirements/constraints.md#8-team-constraints)) |
| [react-vite/](react-vite/README.md) | Vite, with React Router | Client (CSR) | React 19 | Liam | **Has shipped with React** |
| [nextjs/](nextjs/README.md) | Next.js 16, App Router | Server (SSR) | React 19 | Liam | Has shipped with React, never with Next.js |

**What a spike builds:** one page, `/`, with a heading and one line of text. No login, no dashboard, no builder, no API. The spike proves how each framework renders, builds, tests, lints and packages a page. The product's features (builder, accessibility, two languages, generated client) are judged from documentation in the [scoring](../../scoring/web/README.md), not tested in code.

**Why Next.js is included although it is already chosen:** [ADR 0013](../../../decisions/0013-nextjs-web-client.md) chose it before any spike. It must face the same test as the others, rather than be assumed. Lucas and Edouard have shipped with Next.js; Liam has not, so Liam's run is closer to what a newcomer would reach.

### Run order

1. Nuxt
2. React + Vite
3. Next.js

**Why this order:** later runs benefit from what was learned in earlier ones (same target, same commands). Running the least familiar candidate first spares it the fatigue. The current choice runs last, so the experience gained helps the others more than it.

### Rules

- A spike ends when every checkpoint is either reached or skipped.
- A checkpoint may be skipped when it is blocked. Skipped checkpoints score no points, and the blocker is recorded in the technology's `README.md`.
- Write the technology's `README.md` immediately after the spike ends, while the details are fresh.

### Common target: checkpoints

Every candidate aims at the same checkpoints, in this order. A checkpoint counts as reached only if its verification succeeds. Partially done counts as not reached. Commands assume the spike on port 3000.

| # | Checkpoint | Verification | Points | Criterion |
|---|---|---|---|---|
| F1 | `/` answers on the port read from `PORT` (default 3000) and shows "AREA" and one line of text in a browser | `curl -s -o /dev/null -w '%{http_code}' localhost:3000/` prints `200`, and the browser shows the text | 1 | Bootstrap |
| F2 | The text is in the HTML the server sends, before any script runs | `curl -s localhost:3000/ \| grep -c 'Hello from'` prints 1 or more | 2 | WC9 |
| F3 | A Dockerfile builds an image whose container passes F1 | `docker build -t spike-web-<tech> .` from `<tech>/app/`, then `docker run --rm -p 3000:3000 spike-web-<tech>` and F1's command | 1 | WC8 |
| F4 | One automated test passes, and the linter runs without errors | `npm test` and `npm run lint` both exit with code 0 | 1 | O3 |

Maximum: **5 points**.

### Measurements (after the spike)

Taken after the spike ends, on what exists at that moment, **without changing any code**. A measurement that needs a missing artifact is recorded as "n/a".

| Measurement | Command (same for the three) | Criterion |
|---|---|---|
| Dependency audit | `npm audit` | WC4 |
| Dependencies (direct / total) | `package.json` ; `npm ls --all --parseable \| wc -l` (minus 1 for the project) | WC4 |
| First-load JavaScript of `/` | The browser's network panel, cache disabled: transferred size of the `.js` files | WC8, WC9 |
| Build time | `time npm run build`, after `npm install` | WC3 |
| Image size | `docker images spike-web-<tech>` | WC8 |
| Idle memory | `docker stats --no-stream` after 1 minute idle | WC8 |
| arm64 build | `docker buildx build --platform linux/arm64 .` from `<tech>/app/`, succeeds or fails | WC8 |

### Definition of distance

**Distance travelled = the number of checkpoint points reached (out of 17).**

**Why this definition:**
- Distance should measure **how much was proven**, not how much code was written.
- The points mirror the criteria: F2 is worth 2 like WC9, the criterion that separates client-side and server-side rendering. Docker (F3) is worth 1, like WC8. The bootstrap (F1) and test and lint (F4, required by O3) are worth 1 each.
- WC1, WC2, WC4, WC5 and WC6 have no checkpoint: the page is too small to test them. They are scored from documentation. WC3 is informed by the distance, the obstacles and the build time.
- Every point is backed by a verification, so anyone can check it by rerunning the spike.

**Expected difference:** F2 is the checkpoint that tells CSR and SSR apart. A client-side app answers every URL with the same `index.html`, which holds only `<div id="root">`; the text appears once the script has run. So the React + Vite spike is expected **not** to reach F2. That is a result, not a failure of the spike: it is what WC9 measures.

**Secondary indicators** (used to explain distance, never added to it):
- main obstacles met, and the blocker behind each skipped checkpoint;
- number of times an error message or the official documentation was not enough and an outside search was needed.

### Known biases

| Bias | Effect | Mitigation |
|---|---|---|
| React experience in the team | Next.js and React + Vite reach further, and with fewer obstacles, than Nuxt would for the same newcomer | Stated next to each WC3 score. Nuxt runs first |
| Same person, same session | Later runs reuse what was learned; fatigue grows | Current choice last (see run order) |
| Code written before the run | The three spikes were written on 2026-12-04, before any tool could run them | Every fix made during the run is recorded in the spike's `README.md` |
| Framework against library | Results reflect Next.js, Nuxt and Vite with React Router, not React or Vue in general | Stated in each conclusion |
| One page of text | Nothing about the builder, forms, sessions or languages is tested in code | Those criteria are scored from documentation, and say so |

---

## Part 2. Results

*To fill in after the three spikes. Details live in the `README.md` of each technology folder.*

### Distance

| Checkpoint | Points | Nuxt | React + Vite | Next.js |
|---|---|---|---|---|
| F1 Page on `PORT` | 1 | not run | not run | not run |
| F2 Text in the server HTML | 2 | not run | not run | not run |
| F3 Docker | 1 | not run | not run | not run |
| F4 Test + lint | 1 | not run | not run | not run |
| **Distance (/5)** | | | | |

In each cell: `reached`, `skipped`, or `not reached`.

### Measurements

| Measurement | Nuxt | React + Vite | Next.js |
|---|---|---|---|
| Audit findings | | | |
| Dependencies (direct / total) | | | |
| First-load JavaScript of `/` | | | |
| Build time | | | |
| Image size | | | |
| Idle memory | | | |
| arm64 build | | | |

### Main obstacles

| Candidate | Biggest obstacle |
|---|---|
| Nuxt | |
| React + Vite | |
| Next.js | |

### Reading

*Three to five sentences: what the distances say, what they do not say (biases above), and which criteria they inform. No final choice here: the choice is made in the [scoring](../../scoring/web/README.md).*

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | Protocol fixed: candidates, run order, checkpoints F1 to F9, measurements, definition of distance. The three spikes and the mock API written, not run. | Liam |
| 2026-12-04 | Target reduced to one page of text: checkpoints F1 to F4 (5 points), mock API removed. Login, dashboard, builder, languages and generated client are no longer tested in code. | Liam |
