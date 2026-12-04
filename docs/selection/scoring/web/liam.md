# Web scoring: Liam

| | |
|---|---|
| **Status** | Draft on 2026-12-04 - documentation evidence only, spikes not run. To review once the spikes have run |
| **Last updated** | 2026-12-04 |
| **Owner** | Liam |
| **Criteria** | [web](../../criteria/web.md), locked on 2026-12-04 |
| **Rules** | [criteria README](../../criteria/README.md#rules) |
| **Evidence** | [Nuxt](../../studies/front-end/nuxt/README.md), [React + Vite](../../studies/front-end/react-vite/README.md), [Next.js](../../studies/front-end/nextjs/README.md), [distance](../../studies/front-end/distance.md) |

Scores go from 1 to 5. Each criterion's anchors for 1, 3 and 5 are in [web](../../criteria/web.md); 2 and 4 sit between two anchors. Every score needs a reason that points to its evidence.

**Limit of this sheet:** the three spikes are written but were not run (no Node.js or Docker on the machine). Every score below rests on the spike code as written and on documentation, the weakest kinds of evidence. Image sizes, audits and checkpoints are expected values, not measurements. Each score marked *(to check)* must be confirmed or changed once the spike has run.

## Prior experience

| Candidate | My experience |
|---|---|
| Nuxt | Never shipped with Vue or Nuxt |
| React + Vite | Has shipped with React |
| Next.js | Has shipped with React, never with Next.js |

From the team table in [constraints](../../../requirements/constraints.md#8-team-constraints). To confirm.

## Scores

| Criterion | Weight | Nuxt | React + Vite | Next.js |
|---|---|---|---|---|
| WC1 Accessibility | 3 | 3 | 4 | 4 |
| WC2 Workflow builder support | 3 | 4 | 5 | 5 |
| WC3 Team learning cost | 3 | 2 | 5 | 4 |
| WC4 Security | 2 | 4 | 4 | 3 |
| WC5 API client from OpenAPI | 2 | 4 | 4 | 4 |
| WC6 Internationalization | 2 | 5 | 5 | 5 |
| WC8 Build and container fit | 1 | 4 | 5 | 4 |
| WC9 Rendering and session gating | 2 | 5 | 1 | 5 |
| **Weighted total (/90)** | | **67** | **75** | **77** |
| **Percentage of 90** | | 74.4 % | 83.3 % | 85.6 % |

Weighted total: `sum(weight x score)`, in the order WC1 to WC9:

- Nuxt: 3x3 + 3x4 + 3x2 + 2x4 + 2x4 + 2x5 + 1x4 + 2x5 = **67** (74.4 %)
- React + Vite: 3x4 + 3x5 + 3x5 + 2x4 + 2x4 + 2x5 + 1x5 + 2x1 = **75** (83.3 %)
- Next.js: 3x4 + 3x5 + 3x4 + 2x3 + 2x4 + 2x5 + 1x4 + 2x5 = **77** (85.6 %)

**Reading:** Next.js leads React + Vite by 2 points. The gap rests on WC9, where server rendering scores 5 against 1. React + Vite wins back most of it on team learning cost (WC3) and security (WC4). Nuxt has the same rendering as Next.js, but loses on learning cost, since nobody in the team has shipped Vue. A 2-point gap is within what the spikes could change: WC3 and WC8 must be checked first.

## Reasons

One line per score: why this number, and where the evidence is (spike record, measurement, or documentation below).

### WC1 Accessibility

| Candidate | Score | Reason | Evidence |
|---|---|---|---|
| Nuxt | 3 | No accessibility rules in `@nuxt/eslint`: added with a community plugin. Vue Flow has an ARIA label setting but no accessibility guide. The login form is in the server HTML. *(to check: F4)* | [Nuxt record](../../studies/front-end/nuxt/README.md#observations-per-criterion) |
| React + Vite | 4 | The full recommended set of `jsx-a11y` runs in the linter, and React Flow documents keyboard and screen reader use. But the `lang` attribute and all the text come from the script. *(to check: F4)* | [React + Vite record](../../studies/front-end/react-vite/README.md#observations-per-criterion) |
| Next.js | 4 | `jsx-a11y` comes with `eslint-config-next`, React Flow documents keyboard and screen reader use, and the HTML has its text and `lang`. Which `jsx-a11y` rules are on is not checked yet. *(to check: F4)* | [Next.js record](../../studies/front-end/nextjs/README.md#observations-per-criterion) |

### WC2 Workflow builder support

| Candidate | Score | Reason | Evidence |
|---|---|---|---|
| Nuxt | 4 | Vue Flow has the same model as React Flow: nodes, edges, handles, custom nodes. Background and controls are separate packages, and its documentation is thinner. *(to check: F3)* | [Nuxt record](../../studies/front-end/nuxt/README.md#observations-per-criterion), [library versions](#library-versions) |
| React + Vite | 5 | React Flow: three linked nodes and a link drawn with the mouse in about 50 lines. *(to check: F3)* | [React + Vite record](../../studies/front-end/react-vite/README.md#observations-per-criterion) |
| Next.js | 5 | The same React Flow component, in a `"use client"` file. The page around it stays on the server. *(to check: F3)* | [Next.js record](../../studies/front-end/nextjs/README.md#observations-per-criterion) |

### WC3 Team learning cost

| Candidate | Score | Reason | Evidence |
|---|---|---|---|
| Nuxt | 2 | Nobody in the team has shipped Vue or Nuxt. Single-file components, refs, auto-imports and `useAsyncData` are all new. Not 1: Vue's ideas (components, props, reactive state) are close to React's. *(to check: distance)* | [Nuxt record](../../studies/front-end/nuxt/README.md#observations-per-criterion), [team](../../../requirements/constraints.md#8-team-constraints) |
| React + Vite | 5 | Three members have shipped React. Nothing new beyond React Router and Vite, and no server code. *(to check: distance)* | [React + Vite record](../../studies/front-end/react-vite/README.md#observations-per-criterion), [team](../../../requirements/constraints.md#8-team-constraints) |
| Next.js | 4 | Two members have shipped Next.js, which meets anchor 5. But server and client components, `proxy.ts` (renamed in Next.js 16) and hydration errors are new for the other two. *(to check: distance)* | [Next.js record](../../studies/front-end/nextjs/README.md#observations-per-criterion), [team](../../../requirements/constraints.md#8-team-constraints) |

### WC4 Security

| Candidate | Score | Reason | Evidence |
|---|---|---|---|
| Nuxt | 4 | `{{ }}` escapes by default, `v-html` is the visible opt-out. The cookie stays httpOnly. A Node.js server at run time adds surface. *(to check: `npm audit`, F7)* | [Nuxt record](../../studies/front-end/nuxt/README.md#observations-per-criterion) |
| React + Vite | 4 | JSX escapes by default, `dangerouslySetInnerHTML` is the visible opt-out. Static files behind nginx: no JavaScript server to attack. The code of protected pages reaches every visitor, but holds no secret (G3). *(to check: `npm audit`, F7)* | [React + Vite record](../../studies/front-end/react-vite/README.md#observations-per-criterion) |
| Next.js | 3 | JSX escapes by default. But the server parts had two critical flaws in 2025, both patched. One let a request skip middleware checks, which is where our session gate lives. The other allowed remote code execution through React Server Components. Patched quickly, but this is surface CSR does not have. *(to check: `npm audit`, F7)* | [Security advisories](#security-advisories) |

### WC5 API client from OpenAPI

| Candidate | Score | Reason | Evidence |
|---|---|---|---|
| Nuxt | 4 | `openapi-typescript` and `openapi-fetch` work as is. `useApi()` must be called where the Nuxt context exists. *(to check: F6)* | [Nuxt record](../../studies/front-end/nuxt/README.md#observations-per-criterion) |
| React + Vite | 4 | Same generator, browser only. *(to check: F6)* | [React + Vite record](../../studies/front-end/react-vite/README.md#observations-per-criterion) |
| Next.js | 4 | Same generator, the same client on the server (cookie relayed) and in the browser. *(to check: F6)* | [Next.js record](../../studies/front-end/nextjs/README.md#observations-per-criterion) |

None gets 5: the generated client fits all three, but none wraps it into the framework's data fetching without extra code.

### WC6 Internationalization

| Candidate | Score | Reason | Evidence |
|---|---|---|---|
| Nuxt | 5 | `@nuxtjs/i18n`: locale files, plurals, a cookie read on the server, and `setLocale`. *(to check: F5)* | [Nuxt record](../../studies/front-end/nuxt/README.md#observations-per-criterion) |
| React + Vite | 5 | `react-i18next`: interpolation, plurals, switching at run time. The first HTML is not translated, which WC9 counts. *(to check: F5)* | [React + Vite record](../../studies/front-end/react-vite/README.md#observations-per-criterion) |
| Next.js | 5 | `next-intl`: ICU messages, and a locale read on the server from a cookie. *(to check: F5)* | [Next.js record](../../studies/front-end/nextjs/README.md#observations-per-criterion) |

### WC8 Build and container fit

| Candidate | Score | Reason | Evidence |
|---|---|---|---|
| Nuxt | 4 | `.output/` on `node:22-alpine`, the base image already over 100 MB. Not measured. *(to check: image size, arm64)* | [Nuxt record](../../studies/front-end/nuxt/README.md#measurements-after-the-spike-no-code-changed) |
| React + Vite | 5 | Static files on `nginx-unprivileged:alpine`, no Node.js at run time. Not measured. *(to check: image size, arm64)* | [React + Vite record](../../studies/front-end/react-vite/README.md#measurements-after-the-spike-no-code-changed) |
| Next.js | 4 | Standalone server on `node:22-alpine`. Not measured. *(to check: image size, arm64)* | [Next.js record](../../studies/front-end/nextjs/README.md#measurements-after-the-spike-no-code-changed) |

### WC9 Rendering and session gating

| Candidate | Score | Reason | Evidence |
|---|---|---|---|
| Nuxt | 5 | Server rendering by default. Route middleware runs on the server for the first request and redirects before the page is sent. `<ClientOnly>` for the editor. *(to check: F2)* | [Nuxt record](../../studies/front-end/nuxt/README.md#observations-per-criterion) |
| React + Vite | 1 | Every URL gets the same empty `index.html` with status 200; the session is checked in the browser after the script loads. This is anchor 1, by design. *(to check: F2, expected not reached)* | [React + Vite record](../../studies/front-end/react-vite/README.md#observations-per-criterion) |
| Next.js | 5 | Server rendering by default. `proxy.ts` redirects before any HTML is sent, and the page checks again with the API. `"use client"` for the editor. *(to check: F2)* | [Next.js record](../../studies/front-end/nextjs/README.md#observations-per-criterion) |

## Evidence from documentation

The spikes were not run, so every score above also rests on documentation. Versions were read from registry.npmjs.org on 2026-12-04.

### Library versions

| Need | Nuxt | React + Vite | Next.js |
|---|---|---|---|
| Framework | `nuxt` 4.7.1, `vue` 3.5.47 | `vite` 8.4.1, `react` 19.3.1, `react-router` 8.5.3 | `next` 16.5.0, `react` 19.3.1 |
| Node editor | `@vue-flow/core` 1.48.2 | `@xyflow/react` 13.0.3 | `@xyflow/react` 13.0.3 |
| Two languages | `@nuxtjs/i18n` 10.8.0 | `react-i18next` 18.0.3, `i18next` 27.2.11 | `next-intl` 4.16.3 |
| API client | `openapi-typescript` 7.13.0, `openapi-fetch` 0.17.0 | same | same |
| Accessibility lint | `eslint-plugin-vuejs-accessibility` 2.6.3 (community) | `eslint-plugin-jsx-a11y` 6.10.2 | `eslint-plugin-jsx-a11y`, through `eslint-config-next` 16.5.0 |

### Accessibility documentation

| Library | Page | Read |
|---|---|---|
| React Flow | https://reactflow.dev/learn/advanced-use/accessibility | 2026-12-04 |
| Vue Flow | https://vueflow.dev/api-reference/types/aria-label-config (an option type, no guide) | 2026-12-04 |
| Next.js ESLint | https://nextjs.org/docs/app/api-reference/config/eslint (lists `jsx-a11y` among the included plugins) | 2026-12-04 |

### Security advisories

Read from the NVD on 2026-12-04.

| Advisory | Published | What it affected |
|---|---|---|
| [CVE-2025-29927](https://nvd.nist.gov/vuln/detail/CVE-2025-29927) | 2025-03-21 | Next.js before 12.3.5, 13.5.9, 14.2.25 and 15.2.3: authorization checks in middleware could be bypassed |
| [CVE-2025-55182](https://nvd.nist.gov/vuln/detail/CVE-2025-55182) | 2025-12-03 | React Server Components 19.0.0 to 19.2.0: remote code execution before authentication |

Both are fixed in the versions the spike pins. They count as history: the server side of an SSR framework is code that a CSR build does not run.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | Sheet created from the template in [web](../../criteria/web.md). Draft scores from the spike code and documentation; spikes not run. | Liam |
