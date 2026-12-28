# ADR 0008: React with TypeScript for the web client

- **Status:** accepted. Extended by [ADR 0013](0013-nextjs-web-client.md), which adds Next.js as the framework.
- **Date:** 2026-11-29

## Context

The web client hosts the workflow builder. The builder needs a node editor with drag and drop and linking with the mouse. The web client must meet WCAG AA and at least two languages. The mobile client is Flutter. The [front-end selection](../selection/studies/front-end/README.md) compares React with TypeScript and Flutter Web.

## Decision

The web client is built with React and TypeScript. [ADR 0013](0013-nextjs-web-client.md) adds Next.js as its framework, for server-side rendering.

## Alternatives considered

- Flutter Web: shares Dart and widgets with the mobile client, but has fewer ready-made node-editor libraries.

## Consequences

- The UI is written twice: once for the web (React) and once for mobile (Flutter).
- The libraries are chosen on the [front-end selection](../selection/studies/front-end/README.md) page: React Flow for the node editor, TanStack Query for API data, Vitest for tests, and an httpOnly cookie for the session token.
