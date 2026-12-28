# Back-end study

| | |
|---|---|
| **Status** | In progress - spikes and scoring not finished |
| **Last updated** | 2026-12-02 |
| **Owner** | Jean-Marc |
| **Constraints** | [constraints](../../../requirements/constraints.md) |
| **Criteria** | [backend](../../criteria/backend.md) |
| **Decision** | [ADR 0001](../../../decisions/0001-go-server.md), [ADR 0005](../../../decisions/0005-gin-http-framework.md), to be confirmed or changed by the [scoring](../../scoring/README.md) |

## Context

The application server holds all the business logic. Both clients use it through one HTTP API. It has to:

- serve the API with its OpenAPI description, which is the contract with the two clients;
- detect Actions with hooks, with no client open;
- run the workflows, node by node;
- sign users in, and keep the delegated credentials of their services;
- run in Docker Compose, next to the database.

The full list is in [constraints](../../../requirements/constraints.md#2-application-server).

This folder collects the evidence on each stack. It does not compare or choose: that is done in [scoring](../../scoring/README.md).

## Stacks studied

| Stack | Language | Framework | Spike |
| --- | --- | --- | --- |
| [go/](go/README.md) | Go | Gin, with Huma for OpenAPI | Run: 11 / 11 |
| [python/](python/README.md) | Python | FastAPI | Run: 11 / 11 |
| [rust/](rust/README.md) | Rust | Axum | Run: 11 / 11 |

## Pages

| Page | What it holds |
| --- | --- |
| [go/](go/README.md), [python/](python/README.md), [rust/](rust/README.md) | What was tested with each stack, how to run it, and what was observed |
| [distance.md](distance.md) | The protocol of the spikes, and how far each one went |
| [benchmark.md](benchmark.md) | Requests per second and latency of the three spikes on `GET /ping`, for information |
| [bench/](bench/README.md) | The load generator and script that produced the benchmark |
| [Criteria](../../criteria/backend.md) | What each stack is scored on |
| [Scoring](../../scoring/README.md) | The comparison and the recommendation |

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-11-29 | First version, then evaluated against performance, ease of writing and documentation. | Liam |
| 2026-11-30 | Benchmark results for FastAPI, Actix Web and Gin added. | Liam |
| 2026-11-30 | Comparison of the ways to organize a web API added. | Liam |
| 2026-12-01 | Moved from `docs/study/back-end.md`. | Jean-Marc |
| 2026-12-01 | Comparison and choice removed: they are done in scoring. The page presents the context, the stacks and the links. | Jean-Marc |
| 2026-12-02 | The three spikes run. Benchmark redone on them; its tools added in `bench/`. | Jean-Marc |
