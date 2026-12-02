# Spike: Go + Gin

| | |
|---|---|
| **Technology** | Go + Gin (record exact versions below) |
| **Run by** | Jean-Marc |
| **Prior experience** | Has shipped with Go and Gin (baseline, see [distance](../distance.md)) |
| **Date** | |
| **Protocol** | [distance](../distance.md) |

This file has one section per exploration done with Go. The first one, `server/`, is the common target shared by every backend candidate. Add a section for every other exploration (one subfolder each).

---

## Exploration: `server/` (common target)

### Versions

| Tool | Version |
|---|---|
| Go | |
| Gin | |
| Docker | |

### How to run

```sh
# from docs/selection/studies/back-end/go/server
# exact commands to start the server, run the test, run the linter, build the image
```

### Checkpoints

| # | Checkpoint | Result | Notes |
|---|---|---|---|
| C1 | Port from `PORT` | reached / skipped / not reached | |
| C2 | `GET /ping` returns `{"status":"ok"}` | | |
| C3 | OpenAPI spec + docs UI | | Spec path: |
| C4 | Background task every 5 s | | |
| C5 | Docker image answers `/ping` | | |
| C6 | Test passes + linter runs | | |

**Distance:** __ / 11

### When the spike ended (mandatory)

- **Where I was:**
- **Main obstacles:**
- **What I would need to go further:**

### Measurements (after the spike, no code changed)

| Measurement | Command | Result |
|---|---|---|
| Dependency audit | `govulncheck ./...` | |
| Dependencies (direct / total) | `go list -m all \| wc -l` | |
| Image size | `docker images spike-go` | |
| Idle memory | `docker stats --no-stream` | |
| arm64 build | `docker buildx build --platform linux/arm64 .` | succeeds / fails (error) |

### Observations per criterion

Facts noticed during the spike that support a score. Each line: what was observed, and where (file, command or link).

| Criterion | Observation |
|---|---|
| BC1 OpenAPI contract | |
| BC2 Background work | |
| BC3 Security | |
| BC4 Team learning cost | |
| BC5 Auth and integrations | |
| BC6 Engine modelling | |
| BC7 Testing and tooling | |
| BC8 Container fit | |

Leave a row empty rather than guess.

---

## Exploration: `<name>/` (copy this section for each extra exploration)

| | |
|---|---|
| **Question** | What this exploration tries to prove, in one sentence |
| **Criteria informed** | e.g. BC2, PC4 |
| **Date** | |

### How to run

```sh
# from docs/selection/studies/back-end/go/<name>
```

### What was observed

### What it proves (and what it does not)

---

## Changelog

| Date | Change |
|---|---|
| 2026-11-30 | Template created. |
| 2026-12-01 | Moved from `spikes/go/SPIKE.md`. |
