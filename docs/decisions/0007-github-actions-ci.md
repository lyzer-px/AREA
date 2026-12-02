# ADR 0007: GitHub Actions for CI

- **Status:** accepted
- **Date:** 2026-11-29

## Context

The subject requires CI that runs the linter, the tests, and the build on every contribution. The repository is hosted on GitHub.

## Decision

CI runs on GitHub Actions. It runs the linter, the tests, and the builds of the server, the web client, and the Android and iOS apps, on every contribution. The iOS app is built on a macOS runner. A merge of a `release-x.x.x` branch into `main` creates a release named `x.x.x`. Every push to `main` is also mirrored, with the same commits, to the team mirror repository. The mirror token is read from repository secrets.

## Alternatives considered

- **GitLab CI and Jenkins.** Not chosen. The repository is on GitHub, so GitHub Actions runs without a second service to host or to keep running. Recorded on 30/11/2026.

## Consequences

- The workflow files live in `.github/workflows/`.
- The iOS build of the Flutter client runs on a macOS runner from GitHub Actions. See the [mobile technology selection](../selection/studies/mobile/README.md).
- Each merge of a `release-x.x.x` branch into `main` creates a release named `x.x.x`, so the release job runs after the builds pass.
- Nobody pushes to `main` or `dev` directly. Changes reach `dev` through pull requests, and `dev` never merges into `main`.
- Release branches are cut from `dev`. A required check (`source_check`) fails any pull request into `main` that does not come from a `release-x.x.x` branch, because branch protection cannot check branch names. The check is added once the pipeline exists.
- A fix for `main` goes through `dev`, then into a new release.
- Images are tagged with the version of their release.
- The server is linted with golangci-lint, the Next.js web client, built from React and TypeScript ([ADR 0013](0013-nextjs-web-client.md)), with ESLint and its TypeScript rules, and the Flutter client with `flutter analyze` and `dart format --set-exit-if-changed`.
- The golangci-lint configuration in `server/.golangci.yml` enables `depguard`, which rejects any import that breaks the layer rules in the [overview](../architecture/overview.md#dependency-rules). A violation fails CI. **Decided.**
- The coverage gate and the generated-client check run in the same workflow. A pull request fails when the generated clients in `web/src/api/` or `mobile/lib/api/` differ from the regenerated code ([ADR 0012](0012-generated-api-clients.md)). **Decided.**
