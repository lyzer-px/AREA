# Back-end scoring: Jean-Marc

| | |
|---|---|
| **Status** | Filled on 2026-12-02 |
| **Last updated** | 2026-12-02 |
| **Owner** | Jean-Marc |
| **Criteria** | [backend](../../criteria/backend.md), locked on 2026-12-02 |
| **Rules** | [criteria README](../../criteria/README.md#rules) |
| **Evidence** | [Rust](../../studies/back-end/rust/README.md), [Python](../../studies/back-end/python/README.md), [Go](../../studies/back-end/go/README.md), [distance](../../studies/back-end/distance.md), [benchmark](../../studies/back-end/benchmark.md) |

Scores go from 1 to 5. Each criterion's anchors for 1, 3 and 5 are in [backend](../../criteria/backend.md); 2 and 4 sit between two anchors. Every score needs a reason that points to its evidence.

## Prior experience

State your own experience with each candidate before scoring.

| Candidate | My experience |
|---|---|
| Rust + Axum | Never shipped with Rust or Axum. The spike was my first Rust server |
| Python + FastAPI | Never shipped with Python or FastAPI |
| Go + Gin + Huma | Has shipped with Go and Gin. Never used Huma before the spike |

## Scores

| Criterion | Weight | Rust + Axum | Python + FastAPI | Go + Gin + Huma |
|---|---|---|---|---|
| [BC1](../../criteria/backend.md#bc1-openapi-contract-weight-3) OpenAPI contract | 3 | 3 | 3 | 5 |
| [BC2](../../criteria/backend.md#bc2-background-work-weight-3) Background work | 3 | 4 | 5 | 4 |
| [BC3](../../criteria/backend.md#bc3-security-weight-3) Security | 3 | 4 | 3 | 4 |
| [BC4](../../criteria/backend.md#bc4-team-learning-cost-weight-3) Team learning cost | 3 | 2 | 5 | 4 |
| [BC5](../../criteria/backend.md#bc5-auth-and-integration-ecosystem-weight-2) Auth and integrations | 2 | 3 | 5 | 4 |
| [BC6](../../criteria/backend.md#bc6-engine-modelling-weight-2) Engine modelling | 2 | 4 | 3 | 5 |
| [BC7](../../criteria/backend.md#bc7-testing-and-tooling-weight-2) Testing and tooling | 2 | 5 | 5 | 5 |
| [BC8](../../criteria/backend.md#bc8-container-fit-weight-1) Container fit | 1 | 5 | 3 | 5 |
| **Weighted total (/95)** | | **68** | **77** | **84** |
| **Percentage of 95** | | 71.6 % | 81.1 % | 88.4 % |

Weighted total: `sum(weight x score)`, in the order [BC1](../../criteria/backend.md#bc1-openapi-contract-weight-3) to [BC8](../../criteria/backend.md#bc8-container-fit-weight-1):

- Rust + Axum: 3x3 + 3x4 + 3x4 + 3x2 + 2x3 + 2x4 + 2x5 + 1x5 = **68** (71.6 %)
- Python + FastAPI: 3x3 + 3x5 + 3x3 + 3x5 + 2x5 + 2x3 + 2x5 + 1x3 = **77** (81.1 %)
- Go + Gin + Huma: 3x5 + 3x4 + 3x4 + 3x4 + 2x4 + 2x5 + 2x5 + 1x5 = **84** (88.4 %)

## Reasons

One line per score: why this number, and where the evidence is (spike record, measurement, or documentation below).

### BC1 OpenAPI contract

| Candidate | Score | Reason | Evidence |
|---|---|---|---|
| Rust + Axum | 3 | OpenAPI comes from a third-party crate, `aide`, which changes the code structure. The schema is generated from the types, but no error response was declared and the contract test was written by hand. | [Rust record](../../studies/back-end/rust/README.md#observations-per-criterion) |
| Python + FastAPI | 3 | Generation and the docs UI are built in, but `/ping` documents only an implicit 200, with no error response. The docs UI loads from a CDN, and the contract test was written by hand. | [Python record](../../studies/back-end/python/README.md#observations-per-criterion) |
| Go + Gin + Huma | 5 | The spec is generated from structs and tags, every operation documents a `default` error model (RFC 9457), and Huma validates requests against its schemas. The docs UI is pinned with integrity hashes. | [Go record](../../studies/back-end/go/README.md#observations-per-criterion) |

### BC2 Background work

| Candidate | Score | Reason | Evidence |
|---|---|---|---|
| Rust + Axum | 4 | `tokio::spawn` with an interval takes a few lines, but the signal handling and graceful shutdown were written by hand. A task spawned after `serve` silently never ran. | [Rust record](../../studies/back-end/rust/README.md#observations-per-criterion) |
| Python + FastAPI | 5 | The task is started and cancelled in the lifespan in a few lines, and Uvicorn handles Ctrl+C, `SIGTERM` and the graceful shutdown with no extra code. | [Python record](../../studies/back-end/python/README.md#observations-per-criterion) |
| Go + Gin + Huma | 4 | A goroutine, a ticker and `select` from the standard library, and a graceful shutdown with `signal.NotifyContext` and `http.Server.Shutdown`. The shutdown code needs care, and `main` does not wait for the task. | [Go record](../../studies/back-end/go/README.md#observations-per-criterion) |

### BC3 Security

| Candidate | Score | Reason | Evidence |
|---|---|---|---|
| Rust + Axum | 4 | `cargo audit` reports 0 vulnerabilities, `Cargo.lock` pins every crate with a hash, 65 dependencies in total, and the image is `scratch`, non-root. `argon2` from RustCrypto is maintained. Error responses were not tested. | [Rust measurements](../../studies/back-end/rust/README.md#measurements-after-the-spike-no-code-changed) |
| Python + FastAPI | 3 | `pip-audit` finds none and the tree is small (14), but only direct dependencies are pinned, with no lock file. The image keeps a shell and pip, and the docs page loads scripts from a CDN. Error responses were not tested. | [Python measurements](../../studies/back-end/python/README.md#measurements-after-the-spike-no-code-changed) |
| Go + Gin + Huma | 4 | `govulncheck` is official and checks reachable code: none found. `go.sum` pins every module, the image is `scratch`, non-root, and `x/crypto/argon2` comes from the Go project. But 20 modules are linked, some unused. Error responses were not tested. | [Go measurements](../../studies/back-end/go/README.md#measurements-after-the-spike-no-code-changed) |

### BC4 Team learning cost

| Candidate | Score | Reason | Evidence |
|---|---|---|---|
| Rust + Axum | 2 | Nobody in the team has shipped Rust. The spike reached 11 / 11 only with step-by-step guidance, and needed crates, traits, references and smart pointers. | [Rust record](../../studies/back-end/rust/README.md#observations-per-criterion) |
| Python + FastAPI | 5 | All checkpoints were reached with little friction: the code is short and readable, and the lifespan was the only new idea. | [Python record](../../studies/back-end/python/README.md#observations-per-criterion) |
| Go + Gin + Huma | 4 | One member has shipped Go and Gin. The syntax is simple, but goroutines, channels, contexts and Huma's model need learning. | [Go record](../../studies/back-end/go/README.md#observations-per-criterion) |

### BC5 Auth and integrations

| Candidate | Score | Reason | Evidence |
|---|---|---|---|
| Rust + Axum | 3 | Generic `oauth2` and `openidconnect` crates exist, but every service SDK is community-made, and the Google one is generated. | [BC5 libraries](#bc5-libraries-per-need) |
| Python + FastAPI | 5 | `Authlib` covers OAuth 2.0 and OpenID Connect, Google publishes an official SDK, and maintained SDKs exist for GitHub, Discord and Spotify. | [BC5 libraries](#bc5-libraries-per-need) |
| Go + Gin + Huma | 4 | `golang.org/x/oauth2`, `go-oidc` and the official Google SDK are maintained, and `go-github` is current. The Discord and Spotify libraries have older releases (2025-05 and 2024-11). | [BC5 libraries](#bc5-libraries-per-need) |

### BC6 Engine modelling

| Candidate | Score | Reason | Evidence |
|---|---|---|---|
| Rust + Axum | 4 | Traits and enums with data express node types well, with `serde`, `schemars` and `jsonschema` for typed JSON and validation. Not tested in code. | [BC6 features](#bc6-language-features-and-libraries) |
| Python + FastAPI | 3 | Abstract classes or `Protocol` and Pydantic are available, but types are not enforced without a separate type checker. Not tested in code. | [BC6 features](#bc6-language-features-and-libraries) |
| Go + Gin + Huma | 5 | Interfaces fit a node registry, and Huma already generates JSON Schema from structs and validates against it; `santhosh-tekuri/jsonschema` covers the rest. Not tested in code. | [BC6 features](#bc6-language-features-and-libraries) |

### BC7 Testing and tooling

| Candidate | Score | Reason | Evidence |
|---|---|---|---|
| Rust + Axum | 5 | `cargo test`, Clippy and rustfmt come with the toolchain and need no configuration. The router is tested without a port through `oneshot`. | [Rust record](../../studies/back-end/rust/README.md#observations-per-criterion) |
| Python + FastAPI | 5 | Tests are plain functions with `assert` and no configuration, `TestClient` calls the app without a port, and Ruff lints and formats with no configuration. | [Python record](../../studies/back-end/python/README.md#observations-per-criterion) |
| Go + Gin + Huma | 5 | `go test`, `go vet` and `gofmt` come with Go, and `httptest` from the standard library calls the router without a port. `golangci-lint` reports 0 issues with no configuration. | [Go record](../../studies/back-end/go/README.md#observations-per-criterion) |

### BC8 Container fit

| Candidate | Score | Reason | Evidence |
|---|---|---|---|
| Rust + Axum | 5 | 6.2 MB image on `scratch`, 2.4 MiB idle, and arm64 builds by cross-compiling, with no emulator. | [Rust measurements](../../studies/back-end/rust/README.md#measurements-after-the-spike-no-code-changed) |
| Python + FastAPI | 3 | 202 MB image, 46.9 MiB idle. The base image exists for arm64, but the build runs `pip install` inside it and needs an emulator; not measured. | [Python measurements](../../studies/back-end/python/README.md#measurements-after-the-spike-no-code-changed) |
| Go + Gin + Huma | 5 | 21.2 MB image on `scratch`, 2.6 MiB idle, and arm64 builds by setting `GOARCH`, with no emulator. | [Go measurements](../../studies/back-end/go/README.md#measurements-after-the-spike-no-code-changed) |

## Evidence from documentation

No spike tested [BC5](../../criteria/backend.md#bc5-auth-and-integration-ecosystem-weight-2) or [BC6](../../criteria/backend.md#bc6-engine-modelling-weight-2), so their evidence is documentation, the weakest kind. Versions and dates were read from the package registries (crates.io, PyPI, the Go module proxy) on 2026-12-02. For crates.io, the date is the crate's last update.

### BC5: libraries per need

| Need | Rust | Python | Go |
|---|---|---|---|
| OAuth 2.0 client | `oauth2` 5.0.0 (2025-01-21) | `Authlib` 1.9.11 (2026-12-02) | `golang.org/x/oauth2` v0.38.0 (2026-11-06), Go project |
| OpenID Connect (Google sign-in) | `openidconnect` 4.1.0 (2026-10-31) | `Authlib` (same package) | `github.com/coreos/go-oidc/v3` v3.21.0 (2026-09-01) |
| GitHub | `octocrab` 0.54.9 (2026-10-31), community | `PyGithub` 2.10.0 (2026-08-20), community | `github.com/google/go-github/v93` v93.0.0 (2026-10-15) |
| Google APIs | `google-gmail1` 7.0.0 (2026-01-01) and `yup-oauth2` 12.1.2 (2026-01-07), community-generated | `google-api-python-client` 2.202.0 (2026-11-10) and `google-auth` 2.63.1 (2026-11-21), official | `google.golang.org/api` v0.317.0 (2026-11-24), official |
| Discord | `serenity` 0.12.5 (2025-12-20), `twilight-http` 0.18.0 (2026-11-01), community | `discord.py` 2.7.1 (2026-03-03), community | `github.com/bwmarrin/discordgo` v0.29.0 (2025-05-24), community |
| Spotify | `rspotify` 0.16.1 (2026-04-25), community | `spotipy` 2.26.0 (2026-03-03), community | `github.com/zmb3/spotify/v2` v2.4.3 (2024-11-11), community |

"Official" means published by the service's owner or the language's project. All these APIs are plain HTTP and JSON, so any missing SDK can be replaced by direct calls.

### BC6: language features and libraries

| Need | Rust | Python | Go |
|---|---|---|---|
| Common node interface | Traits; enums with data for closed sets of node types | Abstract base classes or `Protocol`; typing checked only with a separate type checker | Interfaces; no enums with data |
| Typed JSON in and out | `serde`; `schemars` 1.2.3 (2026-10-12) generates JSON Schema from types | Pydantic, already used by FastAPI | `encoding/json`; Huma generates JSON Schema from structs |
| JSON Schema validation | `jsonschema` 0.64.1 (2026-12-02) | `jsonschema` 4.26.0 (2026-01-07) | `github.com/santhosh-tekuri/jsonschema/v6` v6.0.3 (2026-06-28); Huma validates requests against its schemas |

No code was written for [BC6](../../criteria/backend.md#bc6-engine-modelling-weight-2): the optional checkpoint (a `Node` interface with two implementations, registered at start-up and listed by an endpoint) was not run.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-02 | Sheet created from the template in [backend](../../criteria/backend.md), with the documentation evidence for BC5 and BC6. | Jean-Marc |
| 2026-12-02 | Scores, reasons, prior experience and totals filled in. | Jean-Marc |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. | Jean-Marc |
