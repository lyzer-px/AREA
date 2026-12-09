# Testing

This page explains how unit tests are written and run in AREA. Integration, functional and manual tests follow the unit tests, and run in the last sprint.

## Server (Go)

- **Tool:** the Go `testing` package. No other library is needed.
- **Run all unit tests:** from the `server/` folder, run `go test ./...`.
- **Fake services:** use `net/http/httptest` to start a fake HTTP server. Unit tests never call a real service.

### Table-driven tests

Every unit test for a function uses a table. One row is one case.

1. Each row has a `name`, the inputs, the expected output, and `wantErr`. Set `wantErr` to `true` when an error is expected.
2. Run each row with `t.Run(tc.name, ...)`, so a failing row shows its name.
3. The table holds data only. Put no logic inside the rows.
4. Name the test `Test` followed by the function name.

Example:

```go
func TestSenderAddress(t *testing.T) {
    tests := []struct {
        name    string
        from    string
        want    string
        wantErr bool
    }{
        {name: "name and address", from: "Ada <ada@example.com>", want: "ada@example.com"},
        {name: "bare address", from: "ada@example.com", want: "ada@example.com"},
        {name: "empty", from: "", wantErr: true},
    }
    for _, tc := range tests {
        t.Run(tc.name, func(t *testing.T) {
            got, err := SenderAddress(tc.from)
            if (err != nil) != tc.wantErr {
                t.Fatalf("error = %v, wantErr %v", err, tc.wantErr)
            }
            if got != tc.want {
                t.Errorf("got %q, want %q", got, tc.want)
            }
        })
    }
}
```

### What to test

- At least one success case for each function.
- One case for each error the function can return.
- Each failure path described in the feature's documentation.

### Coverage

`go test -cover ./...` prints the share of lines that the tests run. The target is **80% of lines**.

In CI, the test job writes a coverage profile with `go test -coverprofile=coverage.out ./...` from `server/`. The coverage step turns it into `coverage.html` with `go tool cover -html=coverage.out -o coverage.html`, and uploads that file as a downloadable artifact of every run. CI writes the total in the run summary but does not fail on it.

## Mobile client (Flutter)

- **Tool:** `flutter test`, built into the Flutter SDK.
- **Location:** `mobile/test/`.
- The table rules above apply, with Dart lists in place of Go slices.

## Web client

- **Tool:** Vitest, with React Testing Library. The tool is chosen on the [front-end selection](../selection/studies/front-end/README.md) page.
- **Location:** next to each component, as `*.test.tsx`.
- **Server rendering:** a request to each route returns HTML that contains its screen name ([ADR 0013](../decisions/0013-nextjs-web-client.md)).
- **Run:** `npm test` in `web/`.

## Integration tests

- **Tool:** `go test`, in `server/integration/`.
- **Scope:** the server, PostgreSQL and the workflow engine together, called through the HTTP routes.
- **Setup:** start PostgreSQL and Mailpit with `docker compose up -d`. Each test creates its own database and removes it at the end.
- **Rows:** one row per scenario, using the table rules above.

## Functional tests

- **Tool:** Hurl, with one `.hurl` file per user flow in `tests/functional/`.
- **Scope:** the whole stack from `docker compose up -d`, called the way a user calls it.
- **Flows:** one file each for accounts, workflows, services and runs.
- **Run:** by `functional_job` on every pull request, and by hand before the demo.

## Manual tests

Manual tests are checks a person runs by hand, on a device or in a browser. Each check is one row. Record the date and the tester in the test story.

| Check | Do | Expect |
| --- | --- | --- |
| Android | Install the APK, log in and open the workflow list. | The workflow list opens. |
| iOS | Install the iOS build, log in and open the workflow list. | The workflow list opens. |
| Web | Switch language on each screen of the main flow, then save a workflow. | Every screen changes language, and the workflow saves. |
| Demo | Run the demo workflow twice, live. | The mail arrives, then the reactions run. |

## Performance benchmarks

Benchmarks run in the last sprint, on the stack from Docker Compose. Two kinds:

| Kind | Tool | What it measures |
| --- | --- | --- |
| Go benchmarks | `go test -bench` in `server/` | Time and allocations of workflow validation, and of one run of the demo workflow with four reactions, against fake services. |
| HTTP load | k6, with one script in `tests/load/` | Latency (p95), requests per second, and error rate for `GET /health`, `GET /workflows`, `GET /workflows/{id}`, and `POST /workflows/{id}`. |

Rules:

- Each result records the date, the machine, the command, and the number, in [benchmarks](benchmarks.md).
- The numbers are compared with the previous run. No pass mark is set.
- Benchmarks run by hand, not in CI, because load results need a stable machine.

## Continuous integration

Every test runs on GitHub Actions on every contribution. See [ADR 0007](../decisions/0007-github-actions-ci.md).

## Fuzzing

**Decided.** The tool is Go's built-in fuzzing (`go test -fuzz`). The fuzzer saves and replays each input that causes a crash or a 5xx.

- Each MVP route has one fuzz target.
- A target sends random and malformed input, and checks that the server does not crash.
- A failing input is saved with its response, so it can be replayed.

### Run the fuzzer

The harness is in `server/internal/fuzz/`. It has one target per route of the [MVP routes table](../architecture/interfaces.md#http-routes-mvp). Each target sends a random path parameter, query, content type and body. A target is skipped when `AREA_FUZZ_URL` is not set.

1. Start the stack: `docker compose up --build`.
2. From `server/`, fuzz one target: `AREA_FUZZ_URL=http://localhost:8080 go test -run '^$' -fuzz '^FuzzLogin$' -fuzztime 60s -parallel 1 ./internal/fuzz`. Go fuzzes one target per run. Keep `-parallel 1`: with several workers, an input that kills the server also fails the inputs other workers have in flight, and those are saved too.
3. After each input, the target sends `GET /health`. A panic, a 5xx, a dropped connection (502), a request longer than 10 seconds (504), or a `GET /health` that does not answer 200 stops the target. If `GET /health` already fails before an input, the target stops without saving it: restart the server, then fuzz again. The input and the response are saved in `server/internal/fuzz/testdata/failures/<target>/<hash>.json`. Go also saves the input in `testdata/fuzz/<target>/`.
4. Commit the saved files with the fix. `AREA_FUZZ_URL=http://localhost:8080 go test -run TestReplay ./internal/fuzz` sends each saved failure again, and fails while one still crashes, answers 5xx, or leaves `GET /health` failing.
