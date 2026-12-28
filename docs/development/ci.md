# Continuous integration and releases

The pipeline runs on GitHub Actions ([ADR 0007](../decisions/0007-github-actions-ci.md)). The workflows live in `.github/workflows/`.

## Workflows

| Workflow | Runs on | Jobs |
| --- | --- | --- |
| `ci.yml` | Every pull request, every push to `main` and `dev` | `lint_job`, `build_job`, `mobile`, `test_job`, `functional_job`, `coverage_job`, `mirror_job` |
| `mobile-build.yml` | Called by `ci.yml` and `release.yml` | `apk_job` (Ubuntu), `ios_job` (macOS) |
| `source-check.yml` | Pull requests into `main` | `source_check` |
| `release.yml` | Merge of a pull request into `main` | `release_job`, `publish` |

A component is checked once its entry file exists: `server/go.mod`, `web/package.json`, `mobile/pubspec.yaml`, and a Compose file at the root for `functional_job`. Until then, its steps are skipped.

## Order in `ci.yml`

1. `lint_job`: linters and format checks. Non-blocking: errors show on the pull request, but nothing waits on it and the run still passes.
2. `build_job` and `mobile`: server, web client, images, APK and iOS app. Blocking.
3. `test_job` and `functional_job`: start once the builds pass. Blocking.
4. `coverage_job`: uploads `coverage.html` and writes the total in the run summary. No minimum.
5. `mirror_job`: on a push to `main` only, once everything above passed. `pixta-dev/repository-mirroring-action` pushes `main` and the tags.

## What each job checks

| Job | Server | Web | Mobile |
| --- | --- | --- | --- |
| `lint_job` | golangci-lint (with `depguard`), `gofmt -l` | `npm run lint`, `npm run format:check` if it exists | `flutter analyze`, `dart format --set-exit-if-changed` |
| `test_job` | `go test -race` with a coverage profile | `npm test` | `flutter test` |
| `coverage_job` | `coverage.html`, total in the run summary | | |
| `build_job` | `go build ./...`, image build | `npm run build`, image build | |
| `apk_job`, `ios_job` | | | Release APK, unsigned iOS build |

- `functional_job` starts the stack with `docker compose up -d`, waits for `GET /openapi.json` on port 8080 (`GET /health` once UC-X5 exists), then runs every `.hurl` file in `tests/functional/`.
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
| Settings, Secrets and variables, Actions, Secrets | `FULL_MIRROR_URL`: the mirror SSH URL, such as `git@github.com:<org>/<repo>.git` |
| Settings, Secrets and variables, Actions, Variables | `USERNAME`: the owner of this repository (`lyzer-px`), so `mirror_job` does not run on the mirror |
| Settings, Rules, Rulesets | Import `.github/rulesets/main.json` and `.github/rulesets/dev.json` (see below) |

Create the key pair with `ssh-keygen -t ed25519 -N "" -C area-mirror -f area-mirror`. `area-mirror.pub` is the deploy key, and `area-mirror` is the secret.

## Branch rules

`.github/rulesets/` holds one ruleset per protected branch. Both apply to everyone, admins included.

| Rule | `main` | `dev` |
| --- | --- | --- |
| Direct push | blocked | blocked |
| Changes only through a pull request | yes | yes |
| Source branch | `release-x.x.x` only, so `dev` cannot merge | any |
| Approvals, from someone other than the last pusher | 1 | 1 |
| Review threads resolved before merge | yes | yes |
| Force push and deletion | blocked | blocked |
| Merge methods | merge commit only, for the changelog | merge, squash, rebase |
| Required checks | `source_check`, `build_job`, `test_job`, `coverage_job` | `build_job`, `test_job`, `coverage_job` |

To apply them, in Settings, Rules, Rulesets, choose New ruleset, then Import a ruleset, and pick the file. Or, as a repository admin:

```bash
gh api -X POST repos/lyzer-px/AREA/rulesets --input .github/rulesets/main.json
gh api -X POST repos/lyzer-px/AREA/rulesets --input .github/rulesets/dev.json
```

`lint_job` is not required, so lint errors never block a merge.

A ruleset cannot filter by source branch, so `source_check` does it. It runs on `pull_request_target`, from the copy of `source-check.yml` on `main`, so a pull request cannot change the check to pass.

Add `functional_job`, `mobile / apk_job` and `mobile / ios_job` to the required checks once the Compose file and the Flutter project exist. A required check that never runs blocks every merge.
