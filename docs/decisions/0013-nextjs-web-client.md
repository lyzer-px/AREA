# ADR 0013: Next.js on top of React for the web client

- **Status:** accepted. Amended by [ADR 0020](0020-browser-calls-the-api.md): the pages call the API from the browser, and the Next.js server never calls it. The decision points and consequences that ADR 0020 replaces are marked below.
- **Date:** 2026-11-30

## Context

The web client is React with TypeScript ([ADR 0008](0008-react-web-client.md)). The landing page and the login page are the first screens a visitor sees. The services, admin and workflow editor pages need a session before they show anything.

A client-only React build sends an almost empty page, runs a script, and only then shows a screen. It checks the session after the page has loaded, so a user without access can see a protected page for a moment before it is refused. Server-side rendering renders the first screen on the server and checks the session before a protected screen is sent.

## Decision

- The web client is built with Next.js, using the App Router, React and TypeScript.
- ~~Pages that read data or check the session are rendered on the server.~~ Replaced by [ADR 0020](0020-browser-calls-the-api.md).
- The workflow editor and the run monitor are client components. React Flow needs the browser.
- ~~The Next.js server calls the HTTP API.~~ Replaced by [ADR 0020](0020-browser-calls-the-api.md): the browser calls it. The Next.js server holds no business rules. **Decided.**

## Alternatives considered

- **React with a client-only build.** The plan of [ADR 0008](0008-react-web-client.md). Simpler to build, but it renders no screen on the server, and the session is checked after the page loads.
- **Flutter Web.** Unchanged from the [front-end selection](../selection/studies/front-end/README.md).

## Consequences

- The web client runs as a Node.js service in Docker Compose. The stack keeps its four services.
- ~~The Next.js server passes the user's session cookie to the HTTP API on each server-side call. It sends no request to PostgreSQL or to an external service, so [principle P2](../architecture/backend/README.md#principles) of the backend still holds.~~ Replaced by [ADR 0020](0020-browser-calls-the-api.md).
- ~~A protected page checks the session on the server before it renders. The API still enforces every rule. The check only stops a page the user cannot use from being sent.~~ Replaced by [ADR 0020](0020-browser-calls-the-api.md).
- CI runs the Next.js build and the linter ([ADR 0007](0007-github-actions-ci.md)). Tests stay in Vitest, with React Testing Library.
- The generated client ([ADR 0012](0012-generated-api-clients.md)) runs in the browser ([ADR 0020](0020-browser-calls-the-api.md)).
- ~~The HTTP API sets the session cookie at sign-in. The Next.js server relays it to the browser, so page scripts never read the token. The API stays the only place that creates and checks sessions, as [ADR 0010](0010-server-side-sessions.md) states for both clients.~~ Replaced by [ADR 0020](0020-browser-calls-the-api.md).
