# Spike: Next.js

| | |
|---|---|
| **Technology** | Next.js 16 with the App Router, React 19 and TypeScript |
| **Rendering** | Server (SSR) |
| **Run by** | Liam |
| **Prior experience** | Has shipped with React, never with Next.js. Lucas and Edouard have shipped with Next.js ([constraints](../../../../requirements/constraints.md#8-team-constraints)) |
| **Date** | Written on 2026-12-04, not run |
| **Protocol** | [distance](../distance.md) |

This file has one section per exploration done with Next.js. The first one, `app/`, is the common target shared by every front-end candidate: one page, `/`, with a heading and one line of text. Add a section for every other exploration (one subfolder each).

---

## Exploration: `app/` (common target)

### Versions

Pinned in `package.json`. Latest versions read from registry.npmjs.org on 2026-12-04, except ESLint and TypeScript.

| Package | Version |
|---|---|
| `next` | 16.5.0 |
| `react`, `react-dom` | 19.3.1 |
| `vitest`, `@testing-library/react`, `@vitejs/plugin-react`, `jsdom` | 5.1.2, 16.3.3, 6.3.1, 31.0.1 |
| `eslint`, `eslint-config-next` | 9.39.5, 16.5.0 |
| `typescript` | 6.0.3 |
| Node.js | 22, in the build image (`node:22-alpine`) |

**Note:** ESLint 9.39.5 and TypeScript 6.0.3 are pinned instead of the latest (10.16.0 and 7.0.2), the same in the three spikes. `typescript-eslint` 8.74.0 accepts TypeScript below 6.1, and `eslint-plugin-jsx-a11y` 6.10.2, which `eslint-config-next` depends on, accepts ESLint up to 9.

### How to run

```sh
# from docs/selection/studies/front-end/nextjs/app/
npm install                                       # first run: also writes package-lock.json, to commit
npm run dev                                       # port 3000, or PORT
npm run build && node .next/standalone/server.js # the image also copies .next/static
curl -s localhost:3000/ | grep -c 'Hello from'    # F2
npm test                                          # tests
npm run lint                                      # linter
npm run typecheck                                 # types

docker build -t spike-web-nextjs .                # image
docker run --rm -p 3000:3000 spike-web-nextjs     # container
```

### Files

| File | Role |
|---|---|
| `app/layout.tsx` | `<html lang="en">` around every page |
| `app/page.tsx` | `/`: a server component with the heading and the text |
| `app/page.test.tsx` | The test (F4) |
| `next.config.ts` | `output: "standalone"`, for a small image |
| `Dockerfile` | Standalone build on `node:22-alpine`, non-root (F3) |

### Checkpoints

| # | Checkpoint | Result | Notes |
|---|---|---|---|
| F1 | `/` on `PORT` shows the text | not run | `next dev` and `node server.js` (standalone) read `PORT` |
| F2 | The text is in the server HTML | not run | The page is a server component, so the text is in the HTML. Expected: reached |
| F3 | Docker image passes F1 | not run | `output: "standalone"`, then `node server.js` on `node:22-alpine` |
| F4 | Test passes + linter runs | not run | `app/page.test.tsx` renders the page without a browser; `eslint .` with `eslint-config-next` |

**Distance:** not run / 5

### When the spike ended (mandatory)

- **Where I was:** the code for every checkpoint is written, on 2026-12-04, but not run.
- **Main obstacles:** *to fill in after the run.*
- **What I would need to go further:** *to fill in after the run.*

### Measurements (after the spike, no code changed)

| Measurement | Command | Result |
|---|---|---|
| Dependency audit | `npm audit` | not run |
| Dependencies (direct / total) | `package.json` ; `npm ls --all --parseable \| wc -l` (minus 1) | 3 direct, 10 dev / not run |
| First-load JavaScript of `/` | Network panel, cache disabled | not run |
| Build time | `time npm run build` | not run |
| Image size | `docker images spike-web-nextjs` | not run |
| Idle memory | `docker stats --no-stream` after 1 minute idle | not run |
| arm64 build | `docker buildx build --platform linux/arm64 .` | not run |

### Observations per criterion

Facts from the spike code and from the official documentation. The page is one heading and one line of text, so WC1, WC2, WC4, WC5 and WC6 are **not tested in code**: their lines come from documentation only, and say which library would be used.

| Criterion | Observation |
|---|---|
| WC1 Accessibility | Not tested in code. `eslint-config-next` includes `eslint-plugin-jsx-a11y` ([Next.js ESLint docs](https://nextjs.org/docs/app/api-reference/config/eslint), read 2026-12-04). React Flow documents keyboard and screen reader use ([React Flow accessibility](https://reactflow.dev/learn/advanced-use/accessibility), read 2026-12-04). |
| WC2 Workflow builder | Not tested in code. React Flow (`@xyflow/react` 13.0.3) would run in a `"use client"` component; the rest of the page stays on the server. |
| WC3 Team learning cost | React itself is known. New to learn: the split between server and client components, `proxy.ts` (Next.js 16 renamed `middleware.ts`), async `cookies()`. Older answers found online can be wrong after the rename. |
| WC4 Security | JSX escapes text; raw HTML needs `dangerouslySetInnerHTML`. Not tested in code. Two critical advisories in 2025 hit the server side (see [Liam's sheet](../../../scoring/web/liam.md#security-advisories)). The audit and dependency count are to measure. |
| WC5 API client | Not tested in code. `openapi-typescript` and `openapi-fetch` work on the server and in the browser. |
| WC6 Internationalization | Not tested in code. `next-intl` 4.16.3: ICU messages, locale readable on the server from a cookie. |
| WC8 Build and container | A Node.js server at run time. `output: "standalone"` copies only the files the server needs. The image size is to measure. |
| WC9 Rendering and session gating | Server rendering by default (App Router): the page is a server component. A server-side session gate is documented (`proxy.ts`), but not tested in code: F2 checks only that the text is in the HTML. |

---

## Changelog

| Date | Change |
|---|---|
| 2026-12-04 | Spike `app/` written: code for F1 to F9, not run. |
| 2026-12-04 | Reduced to one page of text, checkpoints F1 to F4. Login, dashboard, builder, languages, generated client and their dependencies removed. `package.json` overrides for `openapi-typescript` dropped with it. |
