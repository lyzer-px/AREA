# Backend spikes: protocol and distance

| | |
|---|---|
| **Status** | Protocol fixed - Rust run, Python and Go not run yet |
| **Last updated** | 2026-12-01 |
| **Owner** | Jean-Marc |
| **Criteria** | [backend](../../criteria/backend.md) |

This file has two parts. The **protocol** is fixed before any spike starts and is not changed afterwards. The **results** are filled in after the last spike.

---

## Part 1. Protocol

### Candidates

| Folder | Language | Framework | Run by | Prior experience of the person running it |
|---|---|---|---|---|
| [rust/](rust/README.md) | Rust | Axum | Jean-Marc | Never shipped with Rust/Axum |
| [python/](python/README.md) | Python | FastAPI | Jean-Marc | Never shipped with Python/FastAPI |
| [go/](go/README.md) | Go | Gin | Jean-Marc | **Has shipped with Go and Gin** |

**Why Go is included although it was already shipped (T1):** only one member has used Go; the rest of the backend team (Liam, Luca) has not. Go is also the stated preference (T2), so it must face the same test as the others rather than be assumed. Its result is treated as a **baseline**: it shows what an experienced developer reaches, not what a newcomer would (see "Known biases").

**Why one person runs all three:** no time to distribute the spikes before the team review. The other members are expected to run or rerun spikes for the other layers, so that every member takes part in exploration.

### Run order

1. Rust + Axum
2. Python + FastAPI
3. Go + Gin

**Why this order:** in a single session, later runs benefit from experience gained in earlier ones (same target, same commands) and suffer from fatigue. Running the familiar technology last means the advantage from experience goes to the unfamiliar candidates, and fatigue falls on the candidate that needs the least thinking.

### Rules

- A spike ends when every checkpoint is either reached or skipped.
- A checkpoint may be skipped when it is blocked. Skipped checkpoints score no points, and the blocker is recorded in the technology's `README.md`.
- Write the technology's `README.md` immediately after the spike ends, while the details are fresh.

### Common target: checkpoints

Every candidate aims at the same checkpoints, in this order. A checkpoint counts as reached only if its verification command succeeds. Partially done counts as not reached.

| # | Checkpoint | Verification | Points | Criterion |
|---|---|---|---|---|
| <a id="c1"></a>C1 | The server listens on the port read from the `PORT` environment variable (default 8080) | `PORT=9090 <run command>` then `curl -s localhost:9090/ping` answers | 1 | Bootstrap |
| <a id="c2"></a>C2 | `GET /ping` returns exactly `{"status":"ok"}` | `test "$(curl -s localhost:8080/ping)" = '{"status":"ok"}' && echo OK` | 1 | Bootstrap |
| <a id="c3"></a>C3 | An OpenAPI description is served and a documentation UI lists `/ping` | `curl -s localhost:8080/<spec path> \| grep /ping`, and the docs UI opens in a browser | 3 | [BC1](../../criteria/backend.md#bc1-openapi-contract-weight-3) |
| <a id="c4"></a>C4 | A background task logs a line every 5 seconds while `/ping` keeps answering | Logs show the periodic line; `curl /ping` still answers during it | 3 | [BC2](../../criteria/backend.md#bc2-background-work-weight-3) |
| <a id="c5"></a>C5 | A Dockerfile builds an image whose container answers `/ping` | `docker build -t spike-<tech> .` then `docker run -p 8080:8080 spike-<tech>` and [C2](#c2)'s command | 1 | [BC8](../../criteria/backend.md#bc8-container-fit-weight-1) |
| <a id="c6"></a>C6 | One automated test for `/ping` passes, and the linter runs without errors | The test command and the lint command both exit with code 0 | 2 | [BC7](../../criteria/backend.md#bc7-testing-and-tooling-weight-2) |

Maximum: **11 points**.

### Measurements (after the spike)

Taken after the spike ends, on what exists at that moment, **without changing any code**. They record the state of the spike; they do not extend it. A measurement that needs a missing artifact (e.g. image size with no Dockerfile) is recorded as "n/a".

| Measurement | Go | Python | Rust | Criterion |
|---|---|---|---|---|
| Dependency audit | `govulncheck ./...` | `pip-audit` | `cargo audit` | [BC3](../../criteria/backend.md#bc3-security-weight-3) |
| Dependency count (direct / total) | `go list -m all` | `pip list` in the image | `cargo tree` | [BC3](../../criteria/backend.md#bc3-security-weight-3) |
| Image size | `docker images spike-<tech>` | same | same | [BC8](../../criteria/backend.md#bc8-container-fit-weight-1) |
| Idle memory | `docker stats --no-stream` after 1 minute idle | same | same | [BC8](../../criteria/backend.md#bc8-container-fit-weight-1) |
| arm64 build | `docker buildx build --platform linux/arm64 .` succeeds or fails | same | same | [BC8](../../criteria/backend.md#bc8-container-fit-weight-1), T7 |

### Definition of distance

**Distance travelled = the number of checkpoint points reached (out of 11).**

**Why this definition:**
- Distance should measure **how much of what matters to AREA was proven**, not how much code was written. Lines of code reward verbose languages.
- The points mirror the criteria weights: OpenAPI ([C3](#c3)) and background work ([C4](#c4)) are worth 3 because [BC1](../../criteria/backend.md#bc1-openapi-contract-weight-3) and [BC2](../../criteria/backend.md#bc2-background-work-weight-3) are weight 3; tests and lint ([C6](#c6)) are worth 2 like [BC7](../../criteria/backend.md#bc7-testing-and-tooling-weight-2); Docker ([C5](#c5)) is worth 1 like [BC8](../../criteria/backend.md#bc8-container-fit-weight-1). The two bootstrap checkpoints ([C1](#c1), [C2](#c2)) are worth 1 each: they are the minimum, not the differentiator.
- Every point is backed by a verification command, so anyone can check it by rerunning the spike.

**Secondary indicators** (used to explain distance, never added to it):
- main obstacles met and the blocker behind each skipped checkpoint;
- number of times an error message or the official documentation was not enough and an outside search was needed.

### Known biases

| Bias | Effect | Mitigation |
|---|---|---|
| Prior experience with Go and Gin | Go reaches further, and with fewer obstacles, than a newcomer would | Go is labelled a baseline; its distance is not compared directly with the others |
| Same person, same session | Later runs reuse knowledge from earlier ones; fatigue grows | Familiar technology last (see run order) |
| Framework choice within a language | Results reflect Axum, FastAPI and Gin, not Rust, Python and Go in general | Stated in each conclusion; other frameworks are out of scope |

---

## Part 2. Results

*To fill in after the three spikes. Details live in the `README.md` of each technology folder.*

### Distance

| Checkpoint | Points | Rust + Axum | Python + FastAPI | Go + Gin (baseline) |
|---|---|---|---|---|
| [C1](#c1) env port | 1 | | | |
| [C2](#c2) /ping | 1 | | | |
| [C3](#c3) OpenAPI | 3 | | | |
| [C4](#c4) background task | 3 | | | |
| [C5](#c5) Docker | 1 | | | |
| [C6](#c6) test + lint | 2 | | | |
| **Distance (/11)** | | | | |

In each cell: `reached`, `skipped`, or `not reached`.

### Measurements

| Measurement | Rust + Axum | Python + FastAPI | Go + Gin |
|---|---|---|---|
| Audit findings | | | |
| Dependencies (direct / total) | | | |
| Image size | | | |
| Idle memory | | | |
| arm64 build | | | |

### Main obstacles

| Candidate | Biggest obstacle |
|---|---|
| Rust + Axum | |
| Python + FastAPI | |
| Go + Gin | |

### Reading

*Three to five sentences: what the distances say, what they do not say (biases above), and which criteria they inform. No final choice here: the choice is made in the scoring matrices and `docs/selection/scoring/RECOMMENDATION.md`.*

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-11-30 | Protocol fixed: candidates, run order, checkpoints C1 to C6, measurements, definition of distance. | Jean-Marc |
| 2026-12-01 | Moved from `spikes/DISTANCE.md`. Rust spike run. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
