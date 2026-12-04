# Spike: Nuxt

| | |
|---|---|
| **Technology** | Nuxt 4 with Vue 3 and TypeScript |
| **Rendering** | Server (SSR). The node editor is wrapped in `<ClientOnly>` |
| **Run by** | Liam |
| **Prior experience** | Never shipped with Vue or Nuxt. Nobody in the team has ([constraints](../../../../requirements/constraints.md#8-team-constraints)) |
| **Date** | Written on 2026-12-04, not run |
| **Protocol** | [distance](../distance.md) |

This file has one section per exploration done with Nuxt. The first one, `app/`, is the common target shared by every front-end candidate. Add a section for every other exploration (one subfolder each).

---

## Exploration: `app/` (common target)

### Versions

Pinned in `package.json`. Latest versions read from registry.npmjs.org on 2026-12-04, except ESLint and TypeScript (see the note).

| Package | Version |
|---|---|
| `nuxt` | 4.7.1 |
| `vue`, `vue-router` | 3.5.47, 5.6.1 |
| `@vue-flow/core` (Vue Flow) | 1.48.2 |
| `@nuxtjs/i18n` | 10.8.0 |
| `openapi-fetch`, `openapi-typescript` | 0.17.0, 7.13.0 |
| `vitest`, `@vue/test-utils`, `@vitejs/plugin-vue`, `happy-dom` | 5.1.2, 2.6.0, 6.1.1, 21.0.4 |
| `eslint`, `@nuxt/eslint`, `eslint-plugin-vuejs-accessibility` | 9.39.5, 1.17.0, 2.6.3 |
| `typescript`, `vue-tsc` | 6.0.3, 3.3.14 |
| Node.js | 22, in the build image (`node:22-alpine`) |

**Note:** ESLint 9.39.5 and TypeScript 6.0.3 are pinned instead of the latest (10.16.0 and 7.0.2): `typescript-eslint` 8.74.0 accepts TypeScript below 6.1, and `eslint-plugin-jsx-a11y` 6.10.2 accepts ESLint up to 9. The same pins are used in the three spikes.

### How to run

```sh
# 1. the mock API, from docs/selection/studies/front-end/mock-api/
node server.mjs                                   # port 8080

# 2. the spike, from docs/selection/studies/front-end/nuxt/app/
npm install                                       # first run: also writes package-lock.json, to commit
npm run dev                                       # port 3000, or PORT; NUXT_API_URL defaults to http://localhost:8080
npm test                                          # tests
npm run lint                                      # linter
npm run typecheck                                 # generates the client, then checks types

# 3. the image, from docs/selection/studies/front-end/
docker network create spike-web                   # once
docker build -t spike-web-mock-api mock-api
docker run --rm -d --name mock-api --network spike-web spike-web-mock-api
docker build -f nuxt/app/Dockerfile -t spike-web-nuxt .
docker run --rm -p 3000:3000 --network spike-web -e NUXT_API_URL=http://mock-api:8080 spike-web-nuxt
```

Log in with any non-empty username and password.

### Files

| File | Role |
|---|---|
| `nuxt.config.ts` | Modules, the i18n setup and `runtimeConfig.apiUrl` (overridden by `NUXT_API_URL`) |
| `server/routes/api/[...path].ts` | Forwards `/api/*` to the API (Nitro `proxyRequest`) |
| `app/middleware/auth.ts` | The session gate, used by `/dashboard` (F2) |
| `app/composables/useApi.ts` | The generated client, for the server (cookie relayed) and for the browser (`/api`) |
| `app/app.vue` | `<html lang>`, the menu and the language switcher |
| `app/pages/index.vue`, `login.vue`, `dashboard.vue` | The three pages |
| `app/components/WorkflowBuilder.vue` | The node editor (F3) |
| `app/components/WorkflowList.vue` and its test | The list, and the test for F7 (F9) |
| `app/components/LanguageSwitcher.vue`, `i18n/locales/` | Two languages (F5) |
| `Dockerfile` | `.output` on `node:22-alpine`, non-root (F8) |

### Checkpoints

| # | Checkpoint | Result | Notes |
|---|---|---|---|
| F1 | `/` answers on `PORT` | not run | `nuxt dev` and `.output/server/index.mjs` read `PORT` |
| F2 | `/dashboard` without a session is refused before it is sent | not run | `app/middleware/auth.ts` calls `/me` with the request's cookie; on the server, `navigateTo("/login")` answers a redirect. Expected: reached |
| F3 | Builder: 3 nodes, link drawn with the mouse, keyboard | not run | Vue Flow (`@vue-flow/core` 1.48.2) in `app/components/WorkflowBuilder.vue`, inside `<ClientOnly>` |
| F4 | `/login`: no axe violation, keyboard only | not run | Labels tied to inputs, one `<h1>`, `<main>`, `lang` on `<html>` through `useHead` |
| F5 | English and French, with a switcher | not run | `@nuxtjs/i18n` with `strategy: "no_prefix"`: the locale is kept in the `i18n_locale` cookie, which the server reads |
| F6 | Generated client calls `/ping` | not run | `openapi-fetch` in `app/composables/useApi.ts`; `/` fetches `/ping` in `useAsyncData`, on the server |
| F7 | `<script>` name shown as text | not run | `{{ }}` escapes text. The list is rendered on the server, so `curl` sees it. Also covered by the test |
| F8 | Docker image passes F1 | not run | `nuxt build` writes `.output/`, with its own `node_modules`; only that folder goes into the final image |
| F9 | Test passes + linter runs | not run | `app/components/WorkflowList.test.ts` with Vitest and `@vue/test-utils`, without starting Nuxt; `eslint .` from `@nuxt/eslint` plus `vuejs-accessibility` |

**Distance:** not run / 17

### When the spike ended (mandatory)

- **Where I was:** the code for every checkpoint is written, on 2026-12-04, but none was run: the machine had no Node.js and no Docker.
- **Main obstacles:** *to fill in after the run.*
- **What I would need to go further:** *to fill in after the run.* Expected: check that `useApi()` keeps the Nuxt context in every place it is called.

### Measurements (after the spike, no code changed)

| Measurement | Command | Result |
|---|---|---|
| Dependency audit | `npm audit` | not run |
| Dependencies (direct / total) | `package.json` ; `npm ls --all --parseable \| wc -l` (minus 1) | 6 direct, 10 dev / not run |
| First-load JavaScript of `/login` | Network panel, cache disabled | not run |
| `<label>` in the HTML of `/login` | `curl -s localhost:3000/login \| grep -c '<label'` | not run. Expected: 2 (the form is in the server HTML) |
| Image size | `docker images spike-web-nuxt` | not run |
| Idle memory | `docker stats --no-stream` after 1 minute idle | not run |
| arm64 build | `docker buildx build --platform linux/arm64 -f nuxt/app/Dockerfile .` | not run |

### Observations per criterion

Facts noticed while writing the spike, from the code and the official documentation. They are not run yet: each one must be checked during the run, and corrected here if wrong.

| Criterion | Observation |
|---|---|
| WC1 Accessibility | `@nuxt/eslint` has no accessibility rules; they are added with `eslint-plugin-vuejs-accessibility`, a community plugin. The first HTML holds the whole login form. Vue Flow has an ARIA label setting ([`AriaLabelConfig`](https://vueflow.dev/api-reference/types/aria-label-config), read 2026-12-04), but no accessibility guide like React Flow's. |
| WC2 Workflow builder | Vue Flow: nodes, edges, handles and custom nodes, close to React Flow's model. A link drawn with the mouse needs `onConnect` and `addEdges`. Background and controls are separate packages (`@vue-flow/background`, `@vue-flow/controls`), not added here. |
| WC3 Team learning cost | Nobody in the team has shipped Vue. New to learn: single-file components, the `<script setup>` syntax, refs, Nuxt's auto-imports and its folders, `useAsyncData`, route middleware. Auto-imports make the code short, but it is less clear where a function comes from. |
| WC4 Security | `{{ }}` escapes text; raw HTML needs `v-html`. The session cookie never reaches a script. The audit and dependency count are to measure. |
| WC5 API client | The same `openapi-typescript` and `openapi-fetch` as the other spikes. `useApi()` must be called where the Nuxt context exists (before an `await`), or `useRequestHeaders` fails. |
| WC6 Internationalization | `@nuxtjs/i18n` (vue-i18n): lazy-loaded locale files, pluralization, a cookie the server reads, and `setLocale` for the switcher. |
| WC8 Build and container | A Node.js server at run time. `.output/` holds the server and only the dependencies it uses. The image size is to measure. |
| WC9 Rendering and session gating | Server rendering by default. Route middleware runs on the server for the first request, so `/dashboard` is refused before any HTML is sent. Components that need the browser go in `<ClientOnly>`. |

---

## Changelog

| Date | Change |
|---|---|
| 2026-12-04 | Spike `app/` written: code for F1 to F9, not run. `@nuxt/test-utils` left out: the test mounts a plain Vue component. |
