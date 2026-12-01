# Continuous integration and releases

The pipeline runs on GitHub Actions ([ADR 0007](../decisions/0007-github-actions-ci.md)). The workflows live in `.github/workflows/`.

## Workflows

| Workflow | Runs on | Jobs |
| --- | --- | --- |
| `ci.yml` | Every pull request, every push to `main` and `dev` | `lint_job`, `build_job`, `mobile`, `test_job`, `functional_job`, `coverage_job`, `mirror_job` |
| `mobile-build.yml` | Called by `ci.yml` and `release.yml` | `apk_job` (Ubuntu), `ios_job` (macOS) |
| `release.yml` | Pull requests into `main` | `source_check`, then on merge: `release_job`, `publish` |

A component is checked once its entry file exists: `server/go.mod`, `web/package.json`, `mobile/pubspec.yaml`, and a Compose file at the root for `functional_job`. Until then, its steps are skipped.

## Order in `ci.yml`

1. `lint_job`: linters and format checks. Non-blocking: errors show on the pull request, but nothing waits on it and the run still passes.
2. `build_job` and `mobile`: server, web client, images, APK and iOS app. Blocking.
3. `test_job` and `functional_job`: start once the builds pass. Blocking.
4. `coverage_job`: uploads `coverage.html` and fails below 80%. Blocking.
5. `mirror_job`: on a push to `main` only, once everything above passed.

## What each job checks

| Job | Server | Web | Mobile |
| --- | --- | --- | --- |
| `lint_job` | golangci-lint (with `depguard`), `gofmt -l` | `npm run lint`, `npm run format:check` if it exists | `flutter analyze`, `dart format --set-exit-if-changed` |
| `test_job` | `go test -race` with a coverage profile | `npm test` | `flutter test` |
| `coverage_job` | `coverage.html`, gate at 80% | | |
| `build_job` | `go build ./...`, image build | `npm run build`, image build | |
| `apk_job`, `ios_job` | | | Release APK, unsigned iOS build |

- `functional_job` starts the stack with `docker compose up -d`, waits for `GET /health` on port 8080, then runs every `.hurl` file in `tests/functional/`.
- The test results are in the run summary. `coverage.html` is in the `coverage` artifact of each run.
- The APK and the iOS build are the `area-android-apk` and `area-ios-build` artifacts of each run.

## Releases

1. Cut `release-x.x.x` from `dev`.
2. Open a pull request from `release-x.x.x` into `main`. `source_check` fails for any other source branch.
3. Merge it with a merge commit, not a squash, so the next changelog starts at this release.

The merge then:

- pushes `ghcr.io/lyzer-px/area-server:x.x.x` and `ghcr.io/lyzer-px/area-web:x.x.x` (needs `server/Dockerfile` and `web/Dockerfile`),
- builds the APK and the iOS app,
- creates the GitHub release `x.x.x`, with the image references, the changelog since the previous release, the APK and the iOS build.

## Setup, once

| Where | What |
| --- | --- |
| Mirror repository, Settings, Deploy keys | The public key, with **Allow write access** checked |
| Settings, Secrets and variables, Actions, Secrets | `GIT_SSH_PRIVATE_KEY`: the private key, without a passphrase |
| Settings, Secrets and variables, Actions, Secrets | `FULL_MIRROR_URL`, or `MIRROR_URL` when it is not set: the mirror SSH URL, such as `git@github.com:<org>/<repo>.git` |
| Settings, Secrets and variables, Actions, Variables | `MIRROR_KNOWN_HOSTS`: only for a mirror not on github.com, the output of `ssh-keyscan <host>` |
| Settings, Branches, `main` | Required checks: `source_check`, `build_job`, `test_job`, `coverage_job` |
| Settings, Branches, `dev` | Required checks: `build_job`, `test_job`, `coverage_job` |

Create the key pair with `ssh-keygen -t ed25519 -N "" -C area-mirror -f area-mirror`. `area-mirror.pub` is the deploy key, and `area-mirror` is the secret.

Add `functional_job`, `mobile / apk_job` and `mobile / ios_job` to the required checks once the Compose file and the Flutter project exist. A required check that never runs blocks every merge.
