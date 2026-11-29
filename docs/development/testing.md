# Testing

This page explains how unit tests are written and run in AREA. Functional tests are listed as open at the end.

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

`go test -cover ./...` prints the share of lines that the tests run. The target is **Open**.

## Mobile client (Flutter)

- **Tool:** `flutter test`, built into the Flutter SDK.
- **Location:** `mobile/test/`.
- The table rules above apply, with Dart lists in place of Go slices.

## Web client

**Open.** The test tool depends on the front-end choice. See the [front-end selection](../study/front-end.md).

## Continuous integration

Every test runs on GitHub Actions on every contribution. See [ADR 0007](../decisions/0007-github-actions-ci.md).

## Fuzzing

**Proposed.** The tool is not chosen yet; the server is Go, so Go's built-in fuzzing (`go test -fuzz`) is the candidate.

- Each MVP route has one fuzz target.
- A target sends random and malformed input, and checks that the server does not crash.
- A failing input is saved with its response, so it can be replayed.

## Open points

- The coverage target.
- The functional test tool and its folder.
- The web client test tool.
