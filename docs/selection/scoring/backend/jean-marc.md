# Back-end scoring: Jean-Marc

| | |
|---|---|
| **Status** | To fill - scored alone, before reading any other sheet |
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
| Rust + Axum | |
| Python + FastAPI | |
| Go + Gin + Huma | |

## Scores

| Criterion | Weight | Rust + Axum | Python + FastAPI | Go + Gin + Huma |
|---|---|---|---|---|
| BC1 OpenAPI contract | 3 | 3 | 3 | 5 |
| BC2 Background work | 3 | 4 | 5 | 4 |
| BC3 Security | 3 | | | |
| BC4 Team learning cost | 3 | 2 | 5 | 4 |
| BC5 Auth and integrations | 2 | 3 | 5 | 4 |
| BC6 Engine modelling | 2 | 4 | 3 | 5 |
| BC7 Testing and tooling | 2 | 5 | 5 | 5 |
| BC8 Container fit | 1 | | | |
| **Weighted total (/95)** | | | | |
| **Percentage of 95** | | | | |

Weighted total: `sum(weight x score)`. Example: scores of 4 on every criterion give `4 x 19 = 76`, or 80 %.

## Reasons

One line per score: why this number, and where the evidence is (spike record, measurement, or documentation below).

### BC1 OpenAPI contract

| Candidate | Score | Reason | Evidence |
|---|---|---|---|
| Rust + Axum | | | |
| Python + FastAPI | | | |
| Go + Gin + Huma | | | |

### BC2 Background work

| Candidate | Score | Reason | Evidence |
|---|---|---|---|
| Rust + Axum | | | |
| Python + FastAPI | | | |
| Go + Gin + Huma | | | |

### BC3 Security

| Candidate | Score | Reason | Evidence |
|---|---|---|---|
| Rust + Axum | | | |
| Python + FastAPI | | | |
| Go + Gin + Huma | | | |

### BC4 Team learning cost

| Candidate | Score | Reason | Evidence |
|---|---|---|---|
| Rust + Axum | | | |
| Python + FastAPI | | | |
| Go + Gin + Huma | | | |

### BC5 Auth and integrations

| Candidate | Score | Reason | Evidence |
|---|---|---|---|
| Rust + Axum | | | |
| Python + FastAPI | | | |
| Go + Gin + Huma | | | |

### BC6 Engine modelling

| Candidate | Score | Reason | Evidence |
|---|---|---|---|
| Rust + Axum | | | |
| Python + FastAPI | | | |
| Go + Gin + Huma | | | |

### BC7 Testing and tooling

| Candidate | Score | Reason | Evidence |
|---|---|---|---|
| Rust + Axum | | | |
| Python + FastAPI | | | |
| Go + Gin + Huma | | | |

### BC8 Container fit

| Candidate | Score | Reason | Evidence |
|---|---|---|---|
| Rust + Axum | | | |
| Python + FastAPI | | | |
| Go + Gin + Huma | | | |

## Evidence from documentation

No spike tested BC5 or BC6, so their evidence is documentation, the weakest kind. Versions and dates were read from the package registries (crates.io, PyPI, the Go module proxy) on 2026-12-02. For crates.io, the date is the crate's last update.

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

No code was written for BC6: the optional checkpoint (a `Node` interface with two implementations, registered at start-up and listed by an endpoint) was not run.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-02 | Sheet created from the template in [backend](../../criteria/backend.md), with the documentation evidence for BC5 and BC6. | Jean-Marc |
