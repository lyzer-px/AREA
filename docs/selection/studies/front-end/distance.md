# Front-end spikes: protocol and distance

| | |
|---|---|
| **Status** | Protocol fixed - spikes written, not run |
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

**Why Next.js is included although it is already chosen:** [ADR 0013](../../../decisions/0013-nextjs-web-client.md) chose it before any spike. It must face the same test as the others, rather than be assumed. Lucas and Edouard have shipped with Next.js; Liam has not, so Liam's run is closer to what a newcomer would reach.

### Run order

1. Nuxt
2. React + Vite
3. Next.js

**Why this order:** later runs benefit from what was learned in earlier ones (same target, same mock API, same commands). Running the least familiar candidate first gives it nothing to learn from, but also no fatigue. The current choice runs last, so the experience gained helps the others more than it.

### Rules

- A spike ends when every checkpoint is either reached or skipped.
- A checkpoint may be skipped when it is blocked. Skipped checkpoints score no points, and the blocker is recorded in the technology's `README.md`.
- Every spike calls the same [mock API](mock-api/README.md), through `/api/*` on its own origin.
- Write the technology's `README.md` immediately after the spike ends, while the details are fresh.

### Common target: checkpoints

Every candidate aims at the same checkpoints, in this order. A checkpoint counts as reached only if its verification succeeds. Partially done counts as not reached. Commands assume the spike on port 3000 and the mock API on port 8080.

| # | Checkpoint | Verification | Points | Criterion |
|---|---|---|---|---|
| F1 | The app answers `/` on the port read from `PORT` (default 3000) | `curl -s -o /dev/null -w '%{http_code}' localhost:3000/` prints `200` | 1 | Bootstrap |
| F2 | `/dashboard` without a session never sends the dashboard | `curl -si localhost:3000/dashboard` answers a redirect (3xx) to `/login`, and its body does not contain the dashboard title | 2 | WC9 |
| F3 | The builder shows 3 connected nodes; a link can be drawn with the mouse; nodes can be reached with the keyboard | In a browser, logged in: drag from one handle to another, then `Tab` to a node and move it with the arrow keys. Record the library and its version | 3 | WC2 |
| F4 | `/login` has no axe violation, and the form can be filled and sent with the keyboard only | `npx @axe-core/cli@4.14.1 http://localhost:3000/login --exit` exits with 0, then the form is sent with `Tab` and `Enter` | 3 | WC1 |
| F5 | `/login` in English and French, with a switcher | Click "Français": the page is in French. SSR: `curl -s localhost:3000/login -H '<locale cookie>'` holds `Connexion`. CSR: checked in the browser | 2 | WC6 |
| F6 | A typed client generated from `mock-api/openapi.json` calls `/ping`, and `/` shows the status | `npm run typecheck` exits with 0, and `/` shows "API status: ok" | 2 | WC5 |
| F7 | A workflow name `<script>alert("xss")</script>` from the API is shown as text | Logged in, `/dashboard` shows the name as text and no alert opens. SSR: `curl -s localhost:3000/dashboard -H 'cookie: session=demo'` holds `&lt;script&gt;` | 2 | WC4 |
| F8 | A Dockerfile builds an image whose container passes F1 | `docker build -f <tech>/app/Dockerfile -t spike-web-<tech> .` from `front-end/`, then `docker run` on the `spike-web` network and F1's command | 1 | WC8 |
| F9 | One automated test passes, and the linter runs without errors | `npm test` and `npm run lint` both exit with code 0 | 1 | O3 |

Maximum: **17 points**.

The locale cookie for F5 is `NEXT_LOCALE=fr` for Next.js and `i18n_locale=fr` for Nuxt.

### Measurements (after the spike)

Taken after the spike ends, on what exists at that moment, **without changing any code**. A measurement that needs a missing artifact is recorded as "n/a".

| Measurement | Command (same for the three) | Criterion |
|---|---|---|
| Dependency audit | `npm audit` | WC4 |
| Dependencies (direct / total) | `package.json` ; `npm ls --all --parseable \| wc -l` (minus 1 for the project) | WC4 |
| First-load JavaScript of `/login` | The browser's network panel, cache disabled: transferred size of the `.js` files | WC8, WC9 |
| HTML of `/login` with scripts off | `curl -s localhost:3000/login \| grep -c '<label'` (0 means the form is drawn by the script) | WC9 |
| Image size | `docker images spike-web-<tech>` | WC8 |
| Idle memory | `docker stats --no-stream` after 1 minute idle | WC8 |
| arm64 build | `docker buildx build --platform linux/arm64 -f <tech>/app/Dockerfile .` succeeds or fails | WC8 |

### Definition of distance

**Distance travelled = the number of checkpoint points reached (out of 17).**

**Why this definition:**
- Distance should measure **how much of what matters to the web client was proven**, not how much code was written.
- The points mirror the criteria weights: accessibility (F4) and the builder (F3) are worth 3 because WC1 and WC2 are weight 3. Session gating (F2), i18n (F5), the generated client (F6) and escaping (F7) are worth 2, like WC9, WC6, WC5 and WC4. Docker (F8) is worth 1, like WC8. The bootstrap (F1) and test and lint (F9, required by O3 but no longer a criterion) are worth 1 each.
- WC3 (team learning cost) has no checkpoint: the distance as a whole, and the obstacles below, are its evidence.
- Every point is backed by a verification, so anyone can check it by rerunning the spike.

**Expected difference:** F2 is the checkpoint that tells CSR and SSR apart. A client-side app answers every URL with the same `index.html` and status 200, then checks the session in the browser. So the React + Vite spike is expected **not** to reach F2. That is a result, not a failure of the spike: it is what WC9 measures.

**Secondary indicators** (used to explain distance, never added to it):
- main obstacles met, and the blocker behind each skipped checkpoint;
- number of times an error message or the official documentation was not enough and an outside search was needed.

### Known biases

| Bias | Effect | Mitigation |
|---|---|---|
| React experience in the team | Next.js and React + Vite reach further, and with fewer obstacles, than Nuxt would for the same newcomer | Stated next to each WC3 score. Nuxt runs first |
| Same person, same session | Later runs reuse what was learned; fatigue grows | Current choice last (see run order) |
| Code written before the run | The three spikes were written in one session, on 2026-12-04, before any tool could run them. The run measures how much of that code works, and how much fixing it needs | Every fix made during the run is recorded in the spike's `README.md` |
| Framework against library | Results reflect Next.js, Nuxt and Vite with React Router, not React or Vue in general | Stated in each conclusion |
| A mock API, not the AREA server | No real OIDC redirect, no real error cases | Same mock for the three; the real server is the next step |

---

## Part 2. Results

*To fill in after the three spikes. Details live in the `README.md` of each technology folder.*

### Distance

| Checkpoint | Points | Nuxt | React + Vite | Next.js |
|---|---|---|---|---|
| F1 Bootstrap | 1 | not run | not run | not run |
| F2 Session gate | 2 | not run | not run | not run |
| F3 Builder | 3 | not run | not run | not run |
| F4 Accessibility | 3 | not run | not run | not run |
| F5 Two languages | 2 | not run | not run | not run |
| F6 Generated client | 2 | not run | not run | not run |
| F7 Escaping | 2 | not run | not run | not run |
| F8 Docker | 1 | not run | not run | not run |
| F9 Test + lint | 1 | not run | not run | not run |
| **Distance (/17)** | | | | |

In each cell: `reached`, `skipped`, or `not reached`.

### Measurements

| Measurement | Nuxt | React + Vite | Next.js |
|---|---|---|---|
| Audit findings | | | |
| Dependencies (direct / total) | | | |
| First-load JavaScript of `/login` | | | |
| `<label>` in the HTML of `/login` | | | |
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
