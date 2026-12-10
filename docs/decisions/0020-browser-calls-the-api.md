# ADR 0020: The web client calls the API from the browser

- **Status:** accepted. Amends [ADR 0013](0013-nextjs-web-client.md): Next.js stays, but its server no longer calls the API.
- **Date:** 2026-12-10

## Context

[ADR 0013](0013-nextjs-web-client.md) had the Next.js server call the HTTP API, passing on the user's session cookie, and check the session before sending a protected page.

The API sets the `area_session` cookie on its own host, without `Domain` ([3.7 Sessions in the browser](../architecture/backend/security.md#sessions-in-the-browser)). In production the web client and the API are two subdomains, `app.` and `api.` ([3.8](../architecture/backend/configuration-and-deployment.md)). The browser sends the cookie to `api.` only, so the Next.js server on `app.` never receives it. It cannot call the API for the user, and it cannot check the session.

Giving the cookie a `Domain` would send it to every subdomain, and the Next.js server would then hold every user's session token. Relaying the cookie through a Next.js route would put the token in a second place, against [ADR 0010](0010-server-side-sessions.md).

## Decision

- The pages are client components. They call the API **from the browser**, at `AREA_SERVER_URL`, with `credentials: "include"`, through the generated client of [ADR 0012](0012-generated-api-clients.md) and TanStack Query.
- The API checks every request, as before. A page that gets 401 goes to `/sign-in`.
- The Next.js server serves the pages and nothing else. It never calls the API.
- The root layout reads `AREA_SERVER_URL` from the environment at request time and gives it to the pages, so one image runs on every host. `AREA_API_URL` is removed.
- The API exposes `Retry-After` to the web client's origin (CORS `Access-Control-Expose-Headers`), so the sign-in page can say how long to wait.

## Alternatives considered

- **Keep ADR 0013, with a cookie `Domain`.** Works across subdomains, but every subdomain, the Next.js server included, then receives the session token.
- **A Next.js route that forwards each call to the API.** One origin for the browser, but the Next.js server holds and relays every token, and each call crosses two servers.

## Consequences

- A signed-in page shows a short loading state before its data, instead of arriving rendered. Only the page's frame is rendered on the server.
- A visitor may receive a signed-in page's frame before the 401 sends them to `/sign-in`. The page holds no data until the API answers, so nothing leaks.
- The session token never reaches the Next.js server or a page script: the cookie stays `HttpOnly`, and the browser sends it to the API alone.
- CORS on the API stays the only gate between the two origins: it allows `AREA_PUBLIC_URL` alone, with credentials.
