# Spike: Next.js

| | |
|---|---|
| **Technology** | Next.js 16 with the App Router, React 19 and TypeScript |
| **Rendering** | Server (SSR). The node editor is a client component |
| **Run by** | Liam |
| **Prior experience** | Has shipped with React, never with Next.js. Lucas and Edouard have shipped with Next.js ([constraints](../../../../requirements/constraints.md#8-team-constraints)) |
| **Date** | Written on 2026-12-04, not run |
| **Protocol** | [distance](../distance.md) |

This file has one section per exploration done with Next.js. The first one, `app/`, is the common target shared by every front-end candidate. Add a section for every other exploration (one subfolder each).

---

## Exploration: `app/` (common target)

### Versions

Pinned in `package.json`. Latest versions read from registry.npmjs.org on 2026-12-04, except ESLint and TypeScript (see the note).

| Package | Version |
|---|---|
| `next` | 16.5.0 |
| `react`, `react-dom` | 19.3.1 |
| `@xyflow/react` (React Flow) | 13.0.3 |
| `next-intl` | 4.16.3 |
| `openapi-fetch`, `openapi-typescript` | 0.17.0, 7.13.0 |
| `vitest`, `@testing-library/react`, `jsdom` | 5.1.2, 16.3.3, 31.0.1 |
| `eslint`, `eslint-config-next` | 9.39.5, 16.5.0 |
| `typescript` | 6.0.3 |
| Node.js | 22, in the build image (`node:22-alpine`) |

**Note:** ESLint 9.39.5 and TypeScript 6.0.3 are pinned instead of the latest (10.16.0 and 7.0.2): `typescript-eslint` 8.74.0 accepts TypeScript below 6.1, and `eslint-plugin-jsx-a11y` 6.10.2 accepts ESLint up to 9. The same pins are used in the three spikes.

### How to run

```sh
# 1. the mock API, from docs/selection/studies/front-end/mock-api/
node server.mjs                                   # port 8080

# 2. the spike, from docs/selection/studies/front-end/nextjs/app/
npm install                                       # first run: also writes package-lock.json, to commit
npm run dev                                       # port 3000, or PORT; AREA_API_URL defaults to http://localhost:8080
npm test                                          # tests
npm run lint                                      # linter
npm run typecheck                                 # generates the client, then checks types

# 3. the image, from docs/selection/studies/front-end/
docker network create spike-web                   # once
docker build -t spike-web-mock-api mock-api
docker run --rm -d --name mock-api --network spike-web spike-web-mock-api
docker build -f nextjs/app/Dockerfile -t spike-web-nextjs .
docker run --rm -p 3000:3000 --network spike-web -e AREA_API_URL=http://mock-api:8080 spike-web-nextjs
```

Log in with any non-empty username and password.

### Files

| File | Role |
|---|---|
| `proxy.ts` | Forwards `/api/*` to the API, and the session gate for `/dashboard` (F2). Next.js 16 renamed `middleware.ts` to `proxy.ts` |
| `app/layout.tsx` | `<html lang>`, the menu and the language switcher |
| `app/page.tsx` | `/`, with the API status rendered on the server (F1, F6) |
| `app/login/page.tsx`, `components/LoginForm.tsx` | `/login`. The form is a client component; the page around it is rendered on the server |
| `app/dashboard/page.tsx` | `/dashboard`: the workflow list fetched on the server with the user's cookie, then the builder |
| `components/Builder.tsx` | The node editor (F3), client component |
| `components/WorkflowList.tsx` and its test | The list, and the test for F7 (F9) |
| `components/LanguageSwitcher.tsx`, `i18n/request.ts`, `messages/` | Two languages (F5) |
| `lib/api.ts` | The generated client, for the server (cookie relayed) and for the browser (`/api`) |
| `Dockerfile` | Standalone build on `node:22-alpine`, non-root (F8) |

### Checkpoints

| # | Checkpoint | Result | Notes |
|---|---|---|---|
| F1 | `/` answers on `PORT` | not run | `next dev` and `node server.js` (standalone) read `PORT` |
| F2 | `/dashboard` without a session is refused before it is sent | not run | `proxy.ts` calls the API's `/me` with the request's cookie and answers a redirect to `/login` when it is refused. Expected: reached |
| F3 | Builder: 3 nodes, link drawn with the mouse, keyboard | not run | React Flow (`@xyflow/react` 13.0.3) in `components/Builder.tsx`, a `"use client"` component |
| F4 | `/login`: no axe violation, keyboard only | not run | Labels tied to inputs, one `<h1>`, `<main>`, `lang` on `<html>` |
| F5 | English and French, with a switcher | not run | `next-intl`, without a language in the URL: the locale is read from the `NEXT_LOCALE` cookie in `i18n/request.ts`. The switcher sets the cookie and calls `router.refresh()` |
| F6 | Generated client calls `/ping` | not run | `openapi-fetch`, with `/` rendered on the server from `serverApi().GET("/ping")` |
| F7 | `<script>` name shown as text | not run | JSX escapes text. The list is rendered on the server, so `curl` sees it. Also covered by the test |
| F8 | Docker image passes F1 | not run | `output: "standalone"`, then `node server.js` on `node:22-alpine` |
| F9 | Test passes + linter runs | not run | `components/WorkflowList.test.tsx` checks F7 without a browser; `eslint .` with `eslint-config-next` |

**Distance:** not run / 17

### When the spike ended (mandatory)

- **Where I was:** the code for every checkpoint is written, on 2026-12-04, but none was run: the machine had no Node.js and no Docker.
- **Main obstacles:** *to fill in after the run.*
- **What I would need to go further:** *to fill in after the run.* Expected: replace the `/api` forwarding in `proxy.ts` with the real API's URL and its OIDC redirects.

### Measurements (after the spike, no code changed)

| Measurement | Command | Result |
|---|---|---|
| Dependency audit | `npm audit` | not run |
| Dependencies (direct / total) | `package.json` ; `npm ls --all --parseable \| wc -l` (minus 1) | 6 direct, 11 dev / not run |
| First-load JavaScript of `/login` | Network panel, cache disabled | not run |
| `<label>` in the HTML of `/login` | `curl -s localhost:3000/login \| grep -c '<label'` | not run. Expected: 2 (the form is in the server HTML) |
| Image size | `docker images spike-web-nextjs` | not run |
| Idle memory | `docker stats --no-stream` after 1 minute idle | not run |
| arm64 build | `docker buildx build --platform linux/arm64 -f nextjs/app/Dockerfile .` | not run |

### Observations per criterion

Facts noticed while writing the spike, from the code and the official documentation. They are not run yet: each one must be checked during the run, and corrected here if wrong.

| Criterion | Observation |
|---|---|
| WC1 Accessibility | `eslint-config-next` includes `eslint-plugin-jsx-a11y` ([Next.js ESLint docs](https://nextjs.org/docs/app/api-reference/config/eslint), read 2026-12-04). Which of its rules are on is to check with `npx eslint --print-config app/page.tsx`. Adding the plugin's recommended set on top may fail, because the plugin is already registered; to check during the run. The first HTML holds the whole login form, so an audit tool sees it without running the script. React Flow documents keyboard focus and ARIA labels for nodes and edges ([React Flow accessibility](https://reactflow.dev/learn/advanced-use/accessibility), read 2026-12-04). |
| WC2 Workflow builder | React Flow: nodes, edges, handles and custom node components, with `addEdge` for a link drawn with the mouse. Three nodes and their links take about 50 lines. It needs the browser, so it lives in a `"use client"` file; the rest of the page stays on the server. |
| WC3 Team learning cost | React itself is known. New to learn: the split between server and client components, `proxy.ts`, async `cookies()`, and that a server component cannot use hooks. The API changed in Next.js 16 (`middleware.ts` renamed `proxy.ts`), so older answers found online can be wrong. |
| WC4 Security | JSX escapes text; raw HTML needs `dangerouslySetInnerHTML`, which is visibly dangerous. The session cookie never reaches a script: the browser sends it to `/api`, and the server relays it to the API. The audit and dependency count are to measure. |
| WC5 API client | `openapi-typescript` generates the types, `openapi-fetch` calls with them. The same client works on the server (absolute URL, cookie relayed) and in the browser (`/api`). |
| WC6 Internationalization | `next-intl` with messages per locale, ICU interpolation, and a locale read on the server from a cookie, so the first HTML is in the right language. |
| WC8 Build and container | A Node.js server at run time. `output: "standalone"` copies only the files the server needs. The image size is to measure. |
| WC9 Rendering and session gating | Server rendering by default (App Router). `proxy.ts` refuses `/dashboard` before any HTML is sent, and the page checks again with the API. Pages are server components unless marked `"use client"`. |

---

## Changelog

| Date | Change |
|---|---|
| 2026-12-04 | Spike `app/` written: code for F1 to F9, not run. |
