# Spike: Go + Gin

| | |
|---|---|
| **Technology** | Go + Gin, with Huma for OpenAPI (record exact versions below) |
| **Run by** | Jean-Marc |
| **Prior experience** | Has shipped with Go and Gin (baseline, see [distance](../distance.md)) |
| **Date** | 2026-12-02 |
| **Protocol** | [distance](../distance.md) |

This file has one section per exploration done with Go. The first one, `server/`, is the common target shared by every backend candidate. Add a section for every other exploration (one subfolder each).

---

## Exploration: `server/` (common target)

### Versions

| Tool | Version |
|---|---|
| Go | 1.27.4 on the machine and in the build image |
| Gin | 1.12.0 |
| Huma | 2.41.0, with its Gin adapter `humagin` |
| golangci-lint, govulncheck | 2.15.0, 1.10.0 |
| Docker | 29.10.1, buildx 0.39.1 |
| Base images | `golang:1.27.4-alpine` (build), `scratch` (final) |

### How to run

```sh
# from docs/selection/studies/back-end/go/server/
PORT=9090 go run .                                   # server, port 8080 by default
go test ./...                                        # tests
go vet ./... && golangci-lint run                    # linters
docker build -t spike-go .                           # image
docker run --rm -p 8080:8080 spike-go                # container
```

The tools are installed with `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0` and `go install golang.org/x/vuln/cmd/govulncheck@v1.10.0`.

### Checkpoints

| # | Checkpoint | Result | Notes |
|---|---|---|---|
| [C1](../distance.md#c1) | Port from `PORT` | reached | `PORT=9191`: `/ping` answers on 9191; default is 8080 |
| [C2](../distance.md#c2) | `GET /ping` returns `{"status":"ok"}` | reached | Exact body checked, once Huma's `$schema` field was turned off. The body ends with a newline |
| [C3](../distance.md#c3) | OpenAPI spec + docs UI | reached | Spec path: `/openapi.json` (OpenAPI 3.1.0), also `/openapi.yaml`. Docs UI: `/docs` (Stoplight Elements) |
| [C4](../distance.md#c4) | Background task every 5 s | reached | Ticks every 5 s while 11 of 11 `/ping` calls answered |
| [C5](../distance.md#c5) | Docker image answers `/ping` | reached | Exact body returned by the container |
| [C6](../distance.md#c6) | Test passes + linter runs | reached | 2 tests pass (`/ping`, and the spec lists `/ping`); `go vet` and `golangci-lint run` report 0 issues |

**Distance:** 11 / 11

### When the spike ended (mandatory)

- **Where I was:** all six checkpoints pass. The server has one documented route, `/ping`, registered through Huma on a Gin router, a background goroutine, a graceful shutdown, two tests and a Docker image.
- **Main obstacles:** goroutines and channels are a bit unusual. Catching the signals and stopping the server took some understanding: `signal.NotifyContext`, contexts, `<-ctx.Done()`, `select` and `srv.Shutdown`.
- **What I would need to go further:** make `main` wait for the background goroutine before exiting, with a `sync.WaitGroup`. Declare error responses with Huma's error helpers, and check that the spec documents them. Serve the docs UI without the `unpkg.com` CDN.

### Measurements (after the spike, no code changed)

| Measurement | Command | Result |
|---|---|---|
| Dependency audit | `govulncheck ./...` | No vulnerabilities found (exit 0, govulncheck 1.10.0, 2026-12-02) |
| Dependencies (direct / total) | `go.mod` ; `go list -m all \| wc -l` (minus 1 for the module itself) | 2 / 86. Only 20 modules are linked into the binary (`go version -m`): the rest are required by Huma's other adapters and by tests |
| Image size | `docker images spike-go` | 21.2 MB on disk (5.78 MB of content). The binary is 15.4 MB, stripped |
| Idle memory | `docker stats --no-stream` after 62 s idle | 2.6 MiB, 0.00% CPU |
| arm64 build | `docker buildx build --platform linux/arm64 .` | Succeeds (cross-compiled with `GOARCH`; the binary is ELF aarch64, static). Not run on an ARM machine |

### Observations per criterion

Facts noticed during the spike that support a score. Each line: what was observed, and where (file, command or link).

| Criterion | Observation |
|---|---|
| [BC1](../../../criteria/backend.md#bc1-openapi-contract-weight-3) OpenAPI contract | OpenAPI is not part of Gin: added with Huma. Routes are registered through `huma.Register` with a `huma.Operation` (ID, method, path, summary) and typed input and output structs; Gin only routes. The `doc` and `example` struct tags end up in the schema. Huma declares a `default` error response (`ErrorModel`, RFC 9457 problem details) on every operation, unlike aide and FastAPI. By default, Huma adds a `$schema` field to every JSON response, which breaks [C2](../distance.md#c2): `config.CreateHooks = nil` turns it off. It also serves `/openapi.yaml`, OpenAPI 3.0 versions of the spec and `/schemas/{name}`. The docs page loads Stoplight Elements from `unpkg.com`, with a pinned version and integrity hashes, so it needs internet access. Explicit and readable: the operation, the output struct and the tags say what the spec will show. More verbose than FastAPI for the same route. |
| [BC2](../../../criteria/backend.md#bc2-background-work-weight-3) Background work | A goroutine with a `time.Ticker` and `select`; all from the standard library. `signal.NotifyContext` turns Ctrl+C and `SIGTERM` into one cancelled context, which stops both the task and the server. `router.Run` cannot stop gracefully, so `main` uses `http.Server` and `Shutdown`, which waits up to 5 s for requests in progress. Natively, `SIGTERM` exits with code 0; `docker stop` takes about 0.5 s with exit code 0. The task returns by itself on `ctx.Done()` instead of being aborted, but `main` does not wait for it. |
| [BC3](../../../criteria/backend.md#bc3-security-weight-3) Security | `govulncheck` finds no vulnerability; it reports only vulnerable code the program can reach. `go.sum` pins every module with a hash. The binary links 20 modules, among them `quic-go`, the MongoDB driver and protobuf, which this server does not use. The image is built on `scratch`, with no shell or package, and runs as user 10001. |
| [BC4](../../../criteria/backend.md#bc4-team-learning-cost-weight-3) Team learning cost | Medium: the syntax is simple, but concurrency (goroutines, channels, contexts) and Huma's model need learning. Run by someone who had already shipped with Go and Gin, but not with Huma: see the baseline in [distance](../distance.md). |
| [BC5](../../../criteria/backend.md#bc5-auth-and-integration-ecosystem-weight-2) Auth and integrations | |
| [BC6](../../../criteria/backend.md#bc6-engine-modelling-weight-2) Engine modelling | |
| [BC7](../../../criteria/backend.md#bc7-testing-and-tooling-weight-2) Testing and tooling | Simple: `net/http/httptest` from the standard library calls the router without a port, so there is no test dependency. `go test`, `go vet` and `gofmt` come with Go; `golangci-lint` is installed separately and reports 0 issues with its default linters and no configuration. A test file must end in `_test.go`: named otherwise, it is compiled into the server and no test is found. Gin prints its debug output in test logs unless `gin.SetMode(gin.TestMode)` is set. |
| [BC8](../../../criteria/backend.md#bc8-container-fit-weight-1) Container fit | 21.2 MB image, 2.6 MiB idle. One Dockerfile builds amd64 and arm64 by setting `GOOS` and `GOARCH`, with no emulator. `GIN_MODE=release` in the image turns off Gin's debug output. |

---

## Changelog

| Date | Change |
|---|---|
| 2026-11-30 | Template created. |
| 2026-12-01 | Moved from `spikes/go/SPIKE.md`. |
| 2026-12-02 | Spike `server/` run with Huma: C1 to C6 reached. Measurements and observations recorded. |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. |
