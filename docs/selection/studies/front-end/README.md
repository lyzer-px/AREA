# Front-end study

| | |
|---|---|
| **Status** | In progress - spikes written, not run; scoring started |
| **Last updated** | 2026-12-04 |
| **Owner** | Liam |
| **Constraints** | [constraints](../../../requirements/constraints.md) |
| **Criteria** | [web](../../criteria/web.md) |
| **Decision** | [ADR 0008](../../../decisions/0008-react-web-client.md), [ADR 0013](../../../decisions/0013-nextjs-web-client.md), to be confirmed or changed by the [scoring](../../scoring/web/README.md) |

## Context

The web client is one of the two clients of the HTTP API. It holds no business rule: rules live in the server (G3), and the web client is a separate codebase (G2). It has to:

- host the workflow builder: nodes, their links and the data mapping are edited on the web only (W2);
- meet WCAG 2 level AA, with an audit report (W3);
- run the main flow in at least two languages, from registration to AREA creation (W4);
- sign users in, with a password or with Google through OIDC (B4, B5), and keep the session in an httpOnly cookie that the API creates and checks ([ADR 0010](../../../decisions/0010-server-side-sessions.md));
- call the API through a client generated from its OpenAPI description ([ADR 0012](../../../decisions/0012-generated-api-clients.md));
- be built as an image on every merge, and run in Docker Compose (X1, O1).

The full list is in [constraints](../../../requirements/constraints.md#4-web-client). The mobile client is studied in [mobile](../mobile/README.md).

This folder collects the evidence on each candidate. The final comparison is done in [scoring](../../scoring/web/README.md).

## Client-side or server-side rendering

The first question is where the pages are drawn. The rest of the study compares frameworks on both sides of it.

- **Client-side rendering (CSR).** The server sends the same almost empty `index.html` for every URL, with the application's script. The script draws the page, then calls the API. The image holds only static files.
- **Server-side rendering (SSR).** A Node.js server draws each page on request, with the data it needs, and sends full HTML. The browser then takes over the page for interaction (hydration). Parts that need the browser, such as the node editor, still run only in the browser.

| Point | CSR (React + Vite) | SSR (Next.js, Nuxt) | Criterion |
|---|---|---|---|
| First screen | Drawn after the script has loaded and the API has answered. The HTML holds no text | Sent as HTML, with its text and data | WC9, W1 |
| Protected page without a session | The page and its code are sent with status 200. The script checks `/me`, then redirects; a loading state shows in the meantime | The server checks `/me` and answers a redirect: the page is never sent | WC9, G3 |
| Session cookie | httpOnly, sent by the browser to `/api` on the same origin | Same, and also relayed by the server to the API on server-side calls | WC4, ADR 0010 |
| Escaping of API data | By React | By React or Vue, on the server and in the browser | WC4 |
| Language of the first screen | Chosen by the script; the HTML is always in the default language | Chosen on the server from a cookie; the HTML is already translated | WC6 |
| Accessibility audit | The tool must run the script to see anything | The tool sees the content in the HTML. Both need the script for interaction | WC1 |
| Node editor | Runs as is | Must be marked as client-only (`"use client"`, `<ClientOnly>`) | WC2 |
| Run time in Compose | Static files behind nginx. No Node.js | A Node.js service, which also forwards `/api` | WC8 |
| Risk against G2 | None: no server code | The server must stay a rendering layer: no rule, no database, no third-party call | G2, G3 |
| What the team learns | React, React Router, Vite | Also: server and client components, server middleware, hydration errors | WC3 |
| Search engines | Not needed: every page except the landing page needs a session | Same | None |

### Why server-side rendering

We keep server-side rendering. The protected screens (services, workflows, admin) are refused by the server before any HTML is sent, instead of being sent and then hidden by a script. The first screen arrives already drawn and already translated. Both are what [ADR 0013](../../../decisions/0013-nextjs-web-client.md) was taken for, and what criterion [WC9](../../criteria/web.md#wc9-rendering-and-session-gating-weight-2) scores. Client-side rendering cannot reach them without a server in front of the static files that checks the session. That server is what an SSR framework already is.

G2 still holds, because the rendering server is limited to rendering. It draws pages, forwards `/api/*`, and relays the session cookie. It holds no business rule, never reaches PostgreSQL or a third-party service, and the API still checks every call ([ADR 0013](../../../decisions/0013-nextjs-web-client.md#consequences)). The web client stays its own codebase, image and Compose service.

The cost is real, and accepted:

- one more Node.js service at run time, with a larger image than static files (WC8, to measure);
- a split between server and client components that the team must learn, and hydration errors to understand (WC3);
- the node editor runs only in the browser, as with CSR, so it gains nothing from SSR.

The risk for the API is the same either way: the API checks every call. What SSR changes is what reaches the browser, and how fast the first screen appears. This is why WC9 has weight 2, not 3.

The spikes measure this choice instead of assuming it. Checkpoint F2 in [distance](distance.md) checks the session gate, and the measurements record the first-load JavaScript, the HTML sent with scripts off, and the image sizes.

## Candidates studied

Two SSR frameworks and one CSR framework. React + Vite is the CSR candidate, so that CSR and SSR are compared inside React, against Next.js. Nuxt is the second SSR framework, from another ecosystem (Vue).

| Candidate | Rendering | Library | Spike |
|---|---|---|---|
| [nextjs/](nextjs/README.md) | Server | React 19 | Written, not run: - / 17 |
| [nuxt/](nuxt/README.md) | Server | Vue 3 | Written, not run: - / 17 |
| [react-vite/](react-vite/README.md) | Client | React 19 | Written, not run: - / 17 |

The three spikes build the same screens (`/`, `/login`, `/dashboard` with the workflow list and a three-node builder) against the same [mock API](mock-api/README.md). Each uses the same generated client (`openapi-typescript` and `openapi-fetch`). The libraries differ only where the framework imposes them:

| Need | Next.js | Nuxt | React + Vite |
|---|---|---|---|
| Node editor | React Flow (`@xyflow/react`) | Vue Flow (`@vue-flow/core`) | React Flow (`@xyflow/react`) |
| Two languages | `next-intl` | `@nuxtjs/i18n` | `react-i18next` |
| Session gate | `proxy.ts`, on the server | Route middleware, on the server for the first request | A component, in the browser |
| `/api` forwarding | `proxy.ts` | A Nitro server route | Vite in development, nginx in the image |
| Tests and lint | Vitest, Testing Library, `eslint-config-next` | Vitest, Vue Test Utils, `@nuxt/eslint`, `vuejs-accessibility` | Vitest, Testing Library, `typescript-eslint`, `jsx-a11y` |
| Image | `node:22-alpine`, standalone server | `node:22-alpine`, `.output` | `nginx-unprivileged:alpine`, static files |

## Pages

| Page | What it holds |
| --- | --- |
| [nextjs/](nextjs/README.md), [nuxt/](nuxt/README.md), [react-vite/](react-vite/README.md) | What was built with each candidate, how to run it, and what was observed |
| [distance.md](distance.md) | The protocol of the spikes (checkpoints F1 to F9), and how far each one went |
| [mock-api/](mock-api/README.md) | The small API the three spikes call |
| [Criteria](../../criteria/web.md) | What each candidate is scored on |
| [Scoring](../../scoring/web/README.md) | The members' scoring sheets |

## Libraries of the current decision

[ADR 0008](../../../decisions/0008-react-web-client.md) points here. With Next.js, as decided in [ADR 0013](../../../decisions/0013-nextjs-web-client.md):

- **Framework:** Next.js, with the App Router, React and TypeScript.
- **Node editor:** React Flow, in a client component, since it needs the browser.
- **API data:** TanStack Query. The editor keeps its own state in React Flow.
- **Tests:** Vitest, with React Testing Library.
- **Session token:** an httpOnly, Secure, SameSite cookie. The HTTP API sets it at sign-in, and the Next.js server relays it to the browser. It is never kept in local storage, so page scripts cannot read it.

The spikes do not use TanStack Query: they fetch once per page, and it would not separate the candidates.

## Other frameworks compared

These frameworks were compared from documentation only, before the spikes. Nuxt now has a spike; the others were not kept. The criteria, in order: performance, relevance to the project, and fit with the project's needs. No benchmark was measured for this section. The official js-framework-benchmark results were not reachable. Performance is judged from each framework's architecture and release notes.

| Framework | 1. Performance | 2. Relevance to the project | 3. Fit with the needs |
| --- | --- | --- | --- |
| Next.js (React), chosen | Server rendering of the first screen. Not measured. | Largest ecosystem, about 9.2 M weekly npm downloads (secondary source). React is already chosen. | The App Router is the default. Server Components and Server Actions are stable. |
| Nuxt (Vue) | Vue 3.6 brings Vapor Mode, which renders without a virtual DOM. Sources disagree on the release date. | Smaller ecosystem than React. | SSR, CSR and prerendering in Nuxt 4. |
| SvelteKit (Svelte) | Svelte 5 is stable. Small output. Not measured. | Smaller job market. About 420 K weekly npm downloads (secondary source). | SvelteKit 3 and sv 1.0 were released in October 2026. |
| Angular | Zone.js is no longer included in new projects from Angular 21 (November 2025). | Large enterprise ecosystem. | One major release per year from Angular 22.1. |
| SolidStart (Solid) | Fine-grained reactivity without a virtual DOM. Benchmark claims not verified. | Small ecosystem. | SolidStart is in maintenance or retired (sources differ). High risk for server rendering. |


**Reading:** Next.js stays the safest choice for server rendering and the ecosystem. Nuxt and SvelteKit are solid, but they leave React, against [ADR 0013](../../../decisions/0013-nextjs-web-client.md). SolidStart is a high risk.

### Sources

- Next.js, App Router default: https://dev.to/devtoolpicks/nextjs-vs-nuxt-vs-sveltekit-for-indie-hackers-in-2026-4c7h
- Next.js and SvelteKit npm downloads, secondary: https://dev.to/royce_fabbd83cb268312e928/nextjs-vs-sveltekit-vs-nuxt-for-saas-2026-536h
- Nuxt 4 rendering modes: https://naturaily.com/blog/nuxt-vs-next
- Vue 3.6 release date, secondary, in Chinese: https://juejin.cn/post/7662256328783200319
- Vue 3.6 beta status, conflicting: https://versionlog.com/vuejs/3.6/
- Svelte 5 stable: https://svelte.dev/blog/svelte-5-is-alive
- SvelteKit 3 and sv 1.0, October 2026: https://svelte.dev/blog
- Angular 21, zoneless by default: https://arc.dev/employer-blog/?p=4981
- Angular 22.1 release cycle: https://certificates.dev/blog/whats-new-in-angular-211
- SolidStart maintenance: https://byteiota.com/solidstart-2-0-drop-vinxi-migrate-to-vite-8-now/
- SolidStart retired, Solid 2.0 stable: https://alternativeto.net/news/2026/11/solid-2-0-reaches-stable-after-five-years-rebuilding-async-into-its-reactive-core/
- Limits of js-framework-benchmark: https://nolanlawson.com/2024/10/13/the-greatness-and-limitations-of-the-js-framework-benchmark/

## Open points

- Run the three spikes, in the order given in [distance](distance.md), and fill in their results.
- Each member fills a [scoring sheet](../../scoring/web/README.md).
- If the scoring confirms Next.js, ADR 0013 stands. If it does not, a new ADR records the change (G7).

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-11-29 | First version, evaluated against performance, ease of writing and documentation. Open points resolved. | Liam |
| 2026-11-30 | Web client moved to Next.js, session cookie decided, five web and five mobile frameworks compared, criteria reordered. | Liam |
| 2026-12-01 | Moved from `docs/study/front-end.md`. | Jean-Marc |
| 2026-12-04 | Rewritten in the shape of the back-end study: context, CSR against SSR and why SSR, three candidates (Next.js, Nuxt, React + Vite) with spikes and a mock API, protocol in `distance.md`. Flutter Web dropped from the candidates: it was refused in ADR 0008, and the web criteria do not fit it. Mobile frameworks moved to the [mobile study](../mobile/README.md). | Liam |
