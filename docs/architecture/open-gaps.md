# Open gaps

These are the gaps between the architecture docs, and the decisions still open. Tick an item when its change is merged.

- [ ] **Run progress.** `interfaces.md` proposes `StepEvent`, `StepObserver`, `Runs.Subscribe` and `GET /runs/{id}/events`. Decide the transport (SSE or WebSocket), and whether `POST /workflows/{id}/run` returns the run ID at once. Owners: AREA-47 (Jean-Marc), AREA-80 (Lucas).
- [ ] **Account routes.** `interfaces.md` now lists register, confirm and password reset. Check the names against the server code when it starts.
- [ ] **Duplicate check.** `flows.md` shows the Hook checking `processed_events`. `interfaces.md` puts that check in `EventSink`. Pick one owner, then update the diagram.
- [ ] **OpenAPI.** Gin does not generate OpenAPI. Decide between a hand-written `openapi.yaml` and a generator.
- [ ] **Layer rule.** Nothing enforces the layer rule yet. A `depguard` rule in the golangci-lint config would fail a build that imports a higher layer. Add it with the first server code, and record it in [ADR 0007](../decisions/0007-github-actions-ci.md).
- [ ] **Signature review.** The team validates the Go sketches before the code is written. No review is recorded yet.
- [ ] **Client folders.** The folder names for layers 7 and 8 (`web/src/api/`, `mobile/lib/api/`) are proposals in [overview](overview.md).
- [ ] **Roadmap owners.** The owner column in [roadmap](../planning/roadmap.md) does not match the Jira reassignments (M1, M3, M4, M5, B1, B3, B7).
