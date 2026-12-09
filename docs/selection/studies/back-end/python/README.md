# Spike: Python + FastAPI

| | |
|---|---|
| **Technology** | Python + FastAPI (record exact versions below) |
| **Run by** | Jean-Marc |
| **Prior experience** | Never shipped with Python/FastAPI |
| **Date** | 2026-12-02 |
| **Protocol** | [distance](../distance.md) |

This file has one section per exploration done with Python. The first one, `server/`, is the common target shared by every backend candidate. Add a section for every other exploration (one subfolder each).

---

## Exploration: `server/` (common target)

### Versions

| Tool | Version |
|---|---|
| Python | 3.12.3 on the machine, 3.12.16 in the image |
| FastAPI | 0.165.0 (with Starlette 1.10.0 and Pydantic 2.14.4) |
| Uvicorn | 0.55.0 |
| pytest, httpx (tests only) | 9.2.0, 0.29.0 |
| Ruff, pip-audit | 0.17.6, 2.10.1 |
| Docker | 29.10.1, buildx 0.39.1 |
| Base image | `python:3.12.16-slim-trixie` |

### How to run

```sh
# from docs/selection/studies/back-end/python/server/
python3 -m venv .venv && source .venv/bin/activate   # once per terminal: source only
pip install -r requirements-dev.txt                  # runtime and development dependencies
PORT=9090 python main.py                             # server, port 8080 by default
pytest                                               # tests
ruff check . && ruff format --check .                # linter and format check
docker build -t spike-python .                       # image
docker run --rm -p 8080:8080 spike-python            # container
```

### Checkpoints

| # | Checkpoint | Result | Notes |
|---|---|---|---|
| [C1](../distance.md#c1) | Port from `PORT` | reached | `PORT=9191`: `/ping` answers on 9191; default is 8080 |
| [C2](../distance.md#c2) | `GET /ping` returns `{"status":"ok"}` | reached | Exact body checked |
| [C3](../distance.md#c3) | OpenAPI spec + docs UI | reached | Spec path: `/openapi.json` (OpenAPI 3.1.0). Docs UI: `/docs` (Swagger UI), also `/redoc`. Built into FastAPI |
| [C4](../distance.md#c4) | Background task every 5 s | reached | Ticks every 5 s while 11 of 11 `/ping` calls answered |
| [C5](../distance.md#c5) | Docker image answers `/ping` | reached | Exact body returned by the container |
| [C6](../distance.md#c6) | Test passes + linter runs | reached | 2 tests pass (`/ping`, and the spec lists `/ping`); `ruff check` and `ruff format --check` exit 0 |

**Distance:** 11 / 11

### When the spike ended (mandatory)

- **Where I was:** all six checkpoints pass. The server has one documented route, `/ping`, a background task started and stopped by the app's lifespan, two tests and a Docker image. OpenAPI needed no setup.
- **Main obstacles:** nothing major. The lifespan took some understanding: where the background task starts and stops, with `yield` and `asynccontextmanager`. The code is so short that some parts are not clear: nothing in it says that `/ping` answers with status 200, for example.
- **What I would need to go further:** declare the error responses so they appear in the spec, and make the status codes explicit. Add a type checker, since Python's type hints are not checked by default. Maybe try a more explicit web framework.

### Measurements (after the spike, no code changed)

| Measurement | Command | Result |
|---|---|---|
| Dependency audit | `pip-audit -r requirements.txt` | No known vulnerabilities found (exit 0, pip-audit 2.10.1, 2026-12-02) |
| Dependencies (direct / total) | `requirements.txt` ; `docker run --rm spike-python pip list` (minus `pip` itself) | 2 / 14. The development tools are not in the image |
| Image size | `docker images spike-python` | 202 MB on disk (48.9 MB of content). Installed packages take 25 MB |
| Idle memory | `docker stats --no-stream` after 62 s idle | 46.9 MiB, 0.34% CPU |
| arm64 build | `docker buildx build --platform linux/arm64 .` | Skipped. On this machine the build stops at `pip install` with `exec format error`: it runs inside the arm64 image, and no arm64 emulator is set up. To retry on an ARM machine |

### Observations per criterion

Facts noticed during the spike that support a score. Each line: what was observed, and where (file, command or link).

| Criterion | Observation |
|---|---|
| [BC1](../../../criteria/backend.md#bc1-openapi-contract-weight-3) OpenAPI contract | Built into FastAPI: no extra package or setup. `/openapi.json`, `/docs` and `/redoc` are served by default. The `Ping` schema comes from the Pydantic model: its docstring and the `Field` description become schema descriptions; `operation_id` and `summary` appear on the route. Only the 200 response is in the spec, and the 200 is implicit: no line of code states it. The docs page loads Swagger UI from `cdn.jsdelivr.net` (`swagger-ui-dist@5`, major version only) and its icon from `fastapi.tiangolo.com`, so it needs internet access; aide embedded Swagger UI. |
| [BC2](../../../criteria/backend.md#bc2-background-work-weight-3) Background work | `asyncio.create_task` in the lifespan, before `yield`; `task.cancel()` after it. No new dependency, and no signal code: Uvicorn handles Ctrl+C and `SIGTERM`, then runs the lifespan's shutdown. `docker stop` takes about 0.7 s, exit code 0. Run natively, `SIGTERM` shuts down cleanly but the process then exits with code 143, because Uvicorn raises the signal again after shutdown (`uvicorn/server.py`); Ctrl+C exits with 0. The task is cancelled, not drained. `print` needs `flush=True` (or `PYTHONUNBUFFERED`) for lines to appear in `docker logs`. |
| [BC3](../../../criteria/backend.md#bc3-security-weight-3) Security | `pip-audit` finds no known vulnerability. Only the 2 direct dependencies are pinned: pip has no lock file by default, so the 12 others can change between builds. The image runs as user 10001, but keeps a shell and pip (Debian slim). The docs page loads scripts from a third-party CDN. |
| [BC4](../../../criteria/backend.md#bc4-team-learning-cost-weight-3) Team learning cost | Low: easy to read and write, with few new concepts, and much easier than Rust. The lifespan is the main new idea. |
| [BC5](../../../criteria/backend.md#bc5-auth-and-integration-ecosystem-weight-2) Auth and integrations | |
| [BC6](../../../criteria/backend.md#bc6-engine-modelling-weight-2) Engine modelling | |
| [BC7](../../../criteria/backend.md#bc7-testing-and-tooling-weight-2) Testing and tooling | Simple: tests are plain functions with `assert`, with no configuration, and pytest shows the compared values when one fails. `TestClient` calls the app without opening a port; created without `with`, it does not run the lifespan, so the background task does not start in tests. Starlette warns that using `httpx` with its test client is deprecated and asks for `httpx2`, although FastAPI's docs install `httpx`; the spike kept `httpx`. Ruff checks and formats with no configuration. No type checker was run. |
| [BC8](../../../criteria/backend.md#bc8-container-fit-weight-1) Container fit | 202 MB image (48.9 MB of content), 46.9 MiB idle. The base image exists for amd64 and arm64, but this Dockerfile builds arm64 only with an emulator, because `pip install` runs in the target image; not measured. Python is process 1 and handles `docker stop` cleanly. |

---

## Changelog

| Date | Change |
|---|---|
| 2026-11-30 | Template created. |
| 2026-12-01 | Moved from `spikes/python/SPIKE.md`. |
| 2026-12-02 | Spike `server/` run: C1 to C6 reached. Measurements and observations recorded. |
| 2026-12-04 | Rule, criterion, decision and use case IDs linked to where they are defined. |
