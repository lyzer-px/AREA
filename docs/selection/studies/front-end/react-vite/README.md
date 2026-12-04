# Spike: React + Vite

| | |
|---|---|
| **Technology** | Vite 8 with React 19, React Router and TypeScript |
| **Rendering** | Client (CSR). The server sends static files; every page is drawn in the browser |
| **Run by** | Liam |
| **Prior experience** | Has shipped with React. Liam, Lucas and Edouard have ([constraints](../../../../requirements/constraints.md#8-team-constraints)) |
| **Date** | Written on 2026-12-04, not run |
| **Protocol** | [distance](../distance.md) |

This file has one section per exploration done with React. The first one, `app/`, is the common target shared by every front-end candidate. Add a section for every other exploration (one subfolder each).

---

## Exploration: `app/` (common target)

### Versions

Pinned in `package.json`. Latest versions read from registry.npmjs.org on 2026-12-04, except ESLint and TypeScript (see the note).

| Package | Version |
|---|---|
| `vite`, `@vitejs/plugin-react` | 8.4.1, 6.3.1 |
| `react`, `react-dom` | 19.3.1 |
| `react-router` | 8.5.3 |
| `@xyflow/react` (React Flow) | 13.0.3 |
| `i18next`, `react-i18next` | 27.2.11, 18.0.3 |
| `openapi-fetch`, `openapi-typescript` | 0.17.0, 7.13.0 |
| `vitest`, `@testing-library/react`, `jsdom` | 5.1.2, 16.3.3, 31.0.1 |
| `eslint`, `typescript-eslint`, `eslint-plugin-jsx-a11y`, `eslint-plugin-react-hooks` | 9.39.5, 8.74.0, 6.10.2, 7.1.1 |
| `typescript` | 6.0.3 |
| `nginxinc/nginx-unprivileged` | `alpine`, the run-time image |
| Node.js | 22, in the build image (`node:22-alpine`) |

**Note:** ESLint 9.39.5 and TypeScript 6.0.3 are pinned instead of the latest (10.16.0 and 7.0.2): `typescript-eslint` 8.74.0 accepts TypeScript below 6.1, and `eslint-plugin-jsx-a11y` 6.10.2 accepts ESLint up to 9. The same pins are used in the three spikes.

### How to run

```sh
# 1. the mock API, from docs/selection/studies/front-end/mock-api/
node server.mjs                                   # port 8080

# 2. the spike, from docs/selection/studies/front-end/react-vite/app/
npm install                                       # first run: also writes package-lock.json, to commit
npm run dev                                       # port 3000, or PORT; Vite forwards /api to AREA_API_URL
npm test                                          # tests
npm run lint                                      # linter
npm run typecheck                                 # generates the client, then checks types

# 3. the image, from docs/selection/studies/front-end/
docker network create spike-web                   # once
docker build -t spike-web-mock-api mock-api
docker run --rm -d --name mock-api --network spike-web spike-web-mock-api
docker build -f react-vite/app/Dockerfile -t spike-web-react-vite .
docker run --rm -p 3000:3000 --network spike-web spike-web-react-vite
```

Log in with any non-empty username and password.

### Files

| File | Role |
|---|---|
| `index.html` | The one page sent for every URL |
| `src/main.tsx` | The routes, with `RequireSession` around `/dashboard` |
| `src/components/RequireSession.tsx` | The session gate, in the browser (F2) |
| `src/pages/Home.tsx`, `Login.tsx`, `Dashboard.tsx` | The three pages; each fetches its data after it is drawn |
| `src/components/Builder.tsx` | The node editor (F3) |
| `src/components/WorkflowList.tsx` and its test | The list, and the test for F7 (F9) |
| `src/components/LanguageSwitcher.tsx`, `src/i18n.ts`, `src/locales/` | Two languages (F5) |
| `src/api.ts` | The generated client, calling `/api` |
| `vite.config.ts` | The development server, its `/api` forwarding, and Vitest |
| `nginx.conf.template`, `Dockerfile` | Static files and the `/api` forwarding, on `nginx-unprivileged` (F8) |

### Checkpoints

| # | Checkpoint | Result | Notes |
|---|---|---|---|
| F1 | `/` answers on `PORT` | not run | `vite` reads `PORT` in `vite.config.ts`; in the image, nginx listens on `PORT` (default 3000) |
| F2 | `/dashboard` without a session is refused before it is sent | not run | **Expected: not reached.** Every URL gets the same `index.html` with status 200. `RequireSession` calls `/me` only once the script runs, then redirects in the browser. The dashboard's data is never sent without a session, since the API refuses it, but the page and its code are |
| F3 | Builder: 3 nodes, link drawn with the mouse, keyboard | not run | React Flow (`@xyflow/react` 13.0.3), the same component as the Next.js spike |
| F4 | `/login`: no axe violation, keyboard only | not run | Labels tied to inputs, one `<h1>`, `<main>`. The audit tool must run the script to see the form |
| F5 | English and French, with a switcher | not run | `react-i18next`, with the choice in `localStorage`. The text is translated in the browser; `curl` cannot check it |
| F6 | Generated client calls `/ping` | not run | `openapi-fetch`, every call from the browser to `/api` |
| F7 | `<script>` name shown as text | not run | JSX escapes text. Checked in the browser and by the test; `curl` sees no list, because the HTML is empty |
| F8 | Docker image passes F1 | not run | `vite build` writes static files to `dist/`, served by nginx, which also forwards `/api/*` to `AREA_API_URL` |
| F9 | Test passes + linter runs | not run | `src/components/WorkflowList.test.tsx`; `eslint .` with `typescript-eslint`, `react-hooks` and the full recommended set of `jsx-a11y` |

**Distance:** not run / 17

### When the spike ended (mandatory)

- **Where I was:** the code for every checkpoint is written, on 2026-12-04, but none was run: the machine had no Node.js and no Docker.
- **Main obstacles:** *to fill in after the run.*
- **What I would need to go further:** *to fill in after the run.* Expected: F2 needs a server in front of the static files that checks the session, which is what an SSR framework provides.

### Measurements (after the spike, no code changed)

| Measurement | Command | Result |
|---|---|---|
| Dependency audit | `npm audit` | not run |
| Dependencies (direct / total) | `package.json` ; `npm ls --all --parseable \| wc -l` (minus 1) | 7 direct, 15 dev / not run |
| First-load JavaScript of `/login` | Network panel, cache disabled | not run |
| `<label>` in the HTML of `/login` | `curl -s localhost:3000/login \| grep -c '<label'` | not run. Expected: 0 (the HTML holds only `<div id="root">`) |
| Image size | `docker images spike-web-react-vite` | not run |
| Idle memory | `docker stats --no-stream` after 1 minute idle | not run |
| arm64 build | `docker buildx build --platform linux/arm64 -f react-vite/app/Dockerfile .` | not run |

### Observations per criterion

Facts noticed while writing the spike, from the code and the official documentation. They are not run yet: each one must be checked during the run, and corrected here if wrong.

| Criterion | Observation |
|---|---|
| WC1 Accessibility | The full recommended set of `eslint-plugin-jsx-a11y` is used, with no conflict. React Flow documents keyboard focus and ARIA labels ([React Flow accessibility](https://reactflow.dev/learn/advanced-use/accessibility), read 2026-12-04). The `lang` attribute is set by the script, so the first HTML always says `en`. |
| WC2 Workflow builder | React Flow, the same as Next.js. No `"use client"` split: everything already runs in the browser. |
| WC3 Team learning cost | The smallest set of new ideas: React, React Router and Vite, which three members already know. No server code in the web client. |
| WC4 Security | JSX escapes text. The session cookie never reaches a script. The browser downloads the code of every page, protected or not; it holds no secret, since rules live in the server (G3). The audit and dependency count are to measure. |
| WC5 API client | `openapi-typescript` and `openapi-fetch`, browser only. |
| WC6 Internationalization | `react-i18next`, the most used React i18n library: interpolation, plurals and language switching. The first HTML is not translated. |
| WC8 Build and container | Static files behind nginx, no Node.js at run time. The image size is to measure. |
| WC9 Rendering and session gating | The HTML is the same empty shell for every URL. The session is checked in the browser, after the script has loaded, which is anchor 1. A protected route shows a loading state, then redirects. |

---

## Changelog

| Date | Change |
|---|---|
| 2026-12-04 | Spike `app/` written: code for F1 to F9, not run. |
