# ADR 0007: GitHub Actions for CI

- **Status:** accepted
- **Date:** TBD

## Context

The subject requires CI that runs the linter, the tests, and the build on every contribution. The repository is hosted on GitHub.

## Decision

CI runs on GitHub Actions. It runs the linter, the tests, and the builds of the server, the web client, and the Android and iOS apps, on every contribution. The iOS app is built on a macOS runner. Every push to `main` creates a release named by its commit. Every push to `main` is also mirrored, with the same commits, to the team mirror repository. The mirror token is read from repository secrets.

## Alternatives considered

Not recorded yet.

## Consequences

- The workflow files live in `.github/workflows/`.
- The iOS build of the Flutter client runs on a macOS runner from GitHub Actions. See the [mobile technology selection](../study/mobile.md).
- Each push to `main` creates a release named by its commit, so the release job runs after the builds pass.
- The server is linted with golangci-lint, and the React web client with ESLint and its TypeScript rules. The Flutter linter is still open, so the CI job for mobile linting is not final.
