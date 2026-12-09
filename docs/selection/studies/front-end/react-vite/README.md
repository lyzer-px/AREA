# Spike: React + Vite

| | |
|---|---|
| **Technology** | Vite 8 with React 19 and TypeScript |
| **Rendering** | Client (CSR): the server sends static files, and the page is drawn in the browser |
| **Run by** | Liam |
| **Prior experience** | Has shipped with React. Liam, Lucas and Edouard have ([constraints](../../../../requirements/constraints.md#8-team-constraints)) |
| **Date** | Written on 2026-12-04, not run |
| **Protocol** | [distance](../distance.md) |

This file has one section per exploration done with React + Vite. The first one, `app/`, is the common target shared by every front-end candidate: one page, `/`, with a heading and one line of text. Add a section for every other exploration (one subfolder each).

---

## Exploration: `app/` (common target)

### Versions

Pinned in `package.json`. Latest versions read from registry.npmjs.org on 2026-12-04, except ESLint and TypeScript.

| Package | Version |
|---|---|
| `vite`, `@vitejs/plugin-react` | 8.4.1, 6.3.1 |
| `react`, `react-dom` | 19.3.1 |
| `vitest`, `@testing-library/react`, `jsdom` | 5.1.2, 16.3.3, 31.0.1 |
| `eslint`, `typescript-eslint`, `eslint-plugin-react-hooks` | 9.39.5, 8.74.0, 7.1.1 |
| `typescript` | 6.0.3 |
| `nginxinc/nginx-unprivileged` | `alpine`, the run-time image |
| Node.js | 22, in the build image (`node:22-alpine`) |

**Note:** ESLint 9.39.5 and TypeScript 6.0.3 are pinned instead of the latest (10.16.0 and 7.0.2), the same in the three spikes. `typescript-eslint` 8.74.0 accepts TypeScript below 6.1, and `eslint-plugin-jsx-a11y` 6.10.2, which `eslint-config-next` depends on, accepts ESLint up to 9.

### How to run

```sh
# from docs/selection/studies/front-end/react-vite/app/
npm install                                       # first run: also writes package-lock.json, to commit
npm run dev                                       # port 3000, or PORT
npm run build && npm run preview -- --port 3000
curl -s localhost:3000/ | grep -c 'Hello from'    # F2
npm test                                          # tests
npm run lint                                      # linter
npm run typecheck                                 # types

docker build -t spike-web-react-vite .                # image
docker run --rm -p 3000:3000 spike-web-react-vite     # container
```

### Files

| File | Role |
|---|---|
| `index.html` | The one page the server sends: `<div id="root">` and the script |
| `src/main.tsx`, `src/App.tsx` | The script draws the heading and the text in the browser |
| `src/App.test.tsx` | The test (F4) |
| `vite.config.ts` | The development server and Vitest |
| `nginx.conf.template`, `Dockerfile` | Static files on `nginx-unprivileged`, listening on `PORT` (F3) |

### Checkpoints

| # | Checkpoint | Result | Notes |
|---|---|---|---|
| F1 | `/` on `PORT` shows the text | not run | `vite` reads `PORT` in `vite.config.ts`; in the image, nginx listens on `PORT` (default 3000) |
| F2 | The text is in the server HTML | not run | **Expected: not reached.** The HTML holds only `<div id="root">`; the text appears once the script has run |
| F3 | Docker image passes F1 | not run | `vite build` writes static files to `dist/`, served by nginx |
| F4 | Test passes + linter runs | not run | `src/App.test.tsx`; `eslint .` with `typescript-eslint` and `react-hooks` |

**Distance:** not run / 5

### When the spike ended (mandatory)

- **Where I was:** the code for every checkpoint is written, on 2026-12-04, but not run.
- **Main obstacles:** *to fill in after the run.*
- **What I would need to go further:** *to fill in after the run.*

### Measurements (after the spike, no code changed)

| Measurement | Command | Result |
|---|---|---|
| Dependency audit | `npm audit` | not run |
| Dependencies (direct / total) | `package.json` ; `npm ls --all --parseable \| wc -l` (minus 1) | 2 direct, 13 dev / not run |
| First-load JavaScript of `/` | Network panel, cache disabled | not run |
| Build time | `time npm run build` | not run |
| Image size | `docker images spike-web-react-vite` | not run |
| Idle memory | `docker stats --no-stream` after 1 minute idle | not run |
| arm64 build | `docker buildx build --platform linux/arm64 .` | not run |

### Observations per criterion

Facts from the spike code and from the official documentation. The page is one heading and one line of text, so WC1, WC2, WC4, WC5 and WC6 are **not tested in code**: their lines come from documentation only, and say which library would be used.

| Criterion | Observation |
|---|---|
| WC1 Accessibility | Not tested in code. The full recommended set of `eslint-plugin-jsx-a11y` can be added with no conflict. React Flow documents keyboard and screen reader use ([React Flow accessibility](https://reactflow.dev/learn/advanced-use/accessibility), read 2026-12-04). Any text, and a `lang` other than the one in `index.html`, needs the script. |
| WC2 Workflow builder | Not tested in code. React Flow (`@xyflow/react` 13.0.3), with no client/server split: everything already runs in the browser. |
| WC3 Team learning cost | The smallest set of new ideas: React and Vite, which three members already know. No server code in the web client. |
| WC4 Security | JSX escapes text. Static files behind nginx: no JavaScript server to attack. The code of every page reaches every visitor, but holds no secret (G3). The audit and dependency count are to measure. |
| WC5 API client | Not tested in code. `openapi-typescript` and `openapi-fetch`, browser only. |
| WC6 Internationalization | Not tested in code. `react-i18next` 18.0.3: interpolation, plurals and switching at run time. The first HTML is never translated. |
| WC8 Build and container | Static files behind nginx, no Node.js at run time. The image size is to measure. |
| WC9 Rendering and session gating | The HTML is the same shell for every URL; F2 is expected not to be reached. A session could only be checked in the browser, after the script has loaded, which is anchor 1. |

---

## Changelog

| Date | Change |
|---|---|
| 2026-12-04 | Spike `app/` written: code for F1 to F9, not run. |
| 2026-12-04 | Reduced to one page of text, checkpoints F1 to F4. Login, dashboard, builder, languages, generated client and their dependencies removed. React Router, i18next, React Flow, `openapi-fetch` and `jsx-a11y` dropped with them. |
