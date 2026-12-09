# Spike: Rust + Axum

| | |
|---|---|
| **Technology** | Rust + Axum (record exact versions below) |
| **Run by** | Jean-Marc |
| **Prior experience** | Never shipped with Rust/Axum |
| **Date** | 2026-12-01 |
| **Protocol** | [distance](../distance.md) |

This file has one section per exploration done with Rust. The first one, `server/`, is the common target shared by every backend candidate. Add a section for every other exploration (one subfolder each).

---

## Exploration: `server/` (common target)

### Versions

| Tool | Version |
|---|---|
| Rust | rustc 1.100.1, cargo 1.100.1 |
| Axum | 0.8.9 |
| aide | 0.15.1 (with schemars 0.9.0) |
| Tokio | 1.54.1 |
| tower, serde_json (tests only) | 0.5.3, 1.0.154 |
| Docker | 29.10.1, buildx 0.39.1 |
| Base images | `rust:1.100.1-slim-trixie` (build), `scratch` (final) |

### How to run

```sh
# from docs/selection/studies/back-end/rust/server/
PORT=9090 cargo run                                  # server, port 8080 by default
cargo test                                           # tests
cargo clippy --all-targets -- -D warnings            # linter, any warning is an error
docker build -t spike-rust .                         # image
docker run --rm -p 8080:8080 spike-rust              # container
```

### Checkpoints

| # | Checkpoint | Result | Notes |
|---|---|---|---|
| [C1](../distance.md#c1) | Port from `PORT` | reached | `PORT=9090`: `/ping` answers on 9090; default is 8080 |
| [C2](../distance.md#c2) | `GET /ping` returns `{"status":"ok"}` | reached | Exact body checked on port 8080 |
| [C3](../distance.md#c3) | OpenAPI spec + docs UI | reached | Spec path: `/openapi.json` (OpenAPI 3.1.0). Docs UI: `/docs` (Swagger UI) |
| [C4](../distance.md#c4) | Background task every 5 s | reached | Ticks at 16:16:49, :54 and :59 while 11 of 11 `/ping` calls answered |
| [C5](../distance.md#c5) | Docker image answers `/ping` | reached | Exact body returned by the container |
| [C6](../distance.md#c6) | Test passes + linter runs | reached | 2 tests pass (`/ping`, and the spec lists `/ping`); Clippy exits 0 with `-D warnings` |

**Distance:** 11 / 11

### When the spike ended (mandatory)

- **Where I was:** all six checkpoints pass. The server has one documented route, `/ping`, built with `axum` and `aide`, a background task, a clean stop, two tests and a Docker image.
- **Main obstacles:** the `aide` doc wasn't really straightforward. It changes the style and the code structure quite a bit from just using `axum`. Moving the router into `app()` did not compile at first: I returned `ApiRouter`, but `axum::serve` needs the `Router` that `finish_api` gives back, and a final `;` made the function return nothing.
- **What I would need to go further:** Read more documentation on `aide` or explore more OpenAPI documentation tools. Document the error responses, and test the arm64 image on an ARM machine. The background task is cancelled on shutdown: a real hook should finish its current job first.

### Measurements (after the spike, no code changed)

| Measurement | Command | Result |
|---|---|---|
| Dependency audit | `cargo audit` | 0 vulnerabilities, 0 warnings (exit 0, 76 crate dependencies scanned in `Cargo.lock`, 1593 advisories loaded, cargo-audit 0.23.0, 2026-12-01) |
| Dependencies (direct / total) | `cargo tree --depth 1` ; `cargo tree --prefix none \| sed 's/ (\*)$//' \| sort -u \| wc -l` (minus 1 for `server` itself) | 5 / 65. Plus 2 direct dependencies for tests only (`serde_json`, `tower`) |
| Image size | `docker images spike-rust` | 6.2 MB on disk (amd64; 1.52 MB of content). The binary is 4.7 MB |
| Idle memory | `docker stats --no-stream` after 62 s idle | 2.4 MiB, 0.00% CPU |
| arm64 build | `docker buildx build --platform linux/arm64 .` | Succeeds (cross-compiled; the binary is ELF aarch64, static). Not run on an ARM machine |

### Observations per criterion

Facts noticed during the spike that support a score. Each line: what was observed, and where (file, command or link).

| Criterion | Observation |
|---|---|
| [BC1](../../../criteria/backend.md#bc1-openapi-contract-weight-3) OpenAPI contract | OpenAPI is not part of Axum: added with `aide`. The 200 response and the `Ping` schema are inferred from the Rust types and doc comments (`curl localhost:8080/openapi.json`). Only the 200 response is in the spec: no error response was declared. |
| [BC2](../../../criteria/backend.md#bc2-background-work-weight-3) Background work | A ticker in one function and one `tokio::spawn` line (`server/src/main.rs`); it needed Tokio's `time` feature, no new crate. `SIGTERM` and Ctrl+C are handled with `tokio::select!` and `with_graceful_shutdown` (Tokio's `signal` feature): exit 0 in 2 to 3 ms natively, and `docker stop` takes about 0.5 s with exit code 0. The task is cancelled with `abort()`, not drained. A task spawned after `axum::serve(...).await` never starts, with no warning. |
| [BC3](../../../criteria/backend.md#bc3-security-weight-3) Security | `cargo audit` reports 0 vulnerabilities. The image is built on `scratch`, with no shell or package, and runs as user 10001 (`docker image inspect`). |
| [BC4](../../../criteria/backend.md#bc4-team-learning-cost-weight-3) Team learning cost | The learning cost is pretty high, even using an AI for fast research. Because you have to be pretty comfortable in Rust with notions like crates, packages, functional programming, traits, references and smart pointers |
| [BC5](../../../criteria/backend.md#bc5-auth-and-integration-ecosystem-weight-2) Auth and integrations | |
| [BC6](../../../criteria/backend.md#bc6-engine-modelling-weight-2) Engine modelling | |
| [BC7](../../../criteria/backend.md#bc7-testing-and-tooling-weight-2) Testing and tooling | Two tests run the router without opening a port, through `tower`'s `oneshot`; one parses the served spec and checks `/ping`. `cargo test`, `cargo clippy` and `cargo fmt` need no configuration. `tower` and `serde_json` had to be added for the tests. Writing a test in Rust doesn't need a ton of overhead configuration, and is kind of simple. |
| [BC8](../../../criteria/backend.md#bc8-container-fit-weight-1) Container fit | 6.2 MB image, 2.4 MiB idle. One Dockerfile builds amd64 and arm64, with cross-compilation and no emulator. `tokio::signal::unix` exists only on Unix, so the server as written is not expected to compile on native Windows (not tested). |

---

## Changelog

| Date | Change |
|---|---|
| 2026-11-30 | Template created. |
| 2026-12-01 | Moved from `spikes/rust/SPIKE.md`. Spike `server/` run: C1 to C3 reached. |
| 2026-12-01 | C4 to C6 reached: background task, Docker image, tests and linter. Measurements and BC2, BC3, BC7, BC8 observations recorded. |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. |
