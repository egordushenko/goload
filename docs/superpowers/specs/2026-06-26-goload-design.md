# goload v1 Design

## Scope

Build `goload`, a Go 1.23+ CLI HTTP load-testing tool with two execution modes:

- Simple flag mode for one HTTP endpoint.
- YAML scenario mode for multi-step virtual sessions with sequential steps, parallel step groups, variable interpolation, response extraction, and status expectations.

The implementation targets the full v1 definition from `goload-spec.md`: CLI, runner, scenario engine, metrics, live progress, JSON and HTML reports, tests, README, license, and CI.

## Architecture

The project uses a small set of focused internal packages:

- `cmd/goload`: process entrypoint and ldflags version wiring.
- `internal/cli`: Cobra commands, flag validation, body/header parsing, signal context, progress output, report orchestration.
- `internal/runner`: producer, worker pool, result collector, cancellation, request/session scheduling, RPS throttling.
- `internal/httpclient`: HTTP request execution, latency measurement, status/bytes/error capture, TLS and timeout configuration.
- `internal/scenario`: YAML parsing with known-field validation, scenario validation, template rendering, environment expansion, extraction helpers.
- `internal/metrics`: single-threaded aggregation, exact percentile summaries, status-code distribution, per-step breakdown.
- `internal/report`: stable JSON output and standalone HTML report generation.

## Data Flow

Simple mode:

1. CLI validates flags and builds a single request definition.
2. Runner producer emits request jobs until `requests`, `duration`, or context cancellation ends the run.
3. Workers execute HTTP requests through `internal/httpclient`.
4. Results flow into one collector goroutine that owns metrics mutation.
5. CLI renders final terminal output and optional JSON/HTML reports.

Scenario mode:

1. CLI loads and validates YAML before starting load.
2. Runner treats each job as one virtual session.
3. A worker executes scenario steps sequentially; a `parallel` block executes child requests concurrently inside that session.
4. Each request step emits a `runner.Result` with `StepName`.
5. Extraction writes values into the session variable map for later templates.
6. Metrics aggregate both global and per-step summaries.

## Concurrency Model

The runner owns the top-level concurrency:

- One producer goroutine writes jobs.
- `concurrency` worker goroutines consume jobs.
- One collector goroutine consumes results and mutates metrics.
- `context.Context` controls duration, Ctrl+C, and caller cancellation.
- `sync.WaitGroup` drains workers before closing results.

RPS throttling uses `golang.org/x/time/rate`. Without RPS, the jobs channel provides backpressure.

Scenario `parallel` steps use `errgroup` only inside a virtual session. Shared session variables are updated after child requests complete, avoiding concurrent writes to the session map.

## Scenario Semantics

YAML supports:

- `name`, `variables`, and `steps`.
- A step with `request`, `extract`, and `expect`.
- A step with `parallel` child steps.
- `${ENV_VAR}` expansion in variables.
- `{{var}}` template interpolation in URL, headers, and body.
- `extract` expressions: `json:$.path` through `gjson`, and `header:Name`.
- `expect.status`; mismatch records an error result and continues by default.
- `--stop-on-error` stops the current virtual session after a failed expectation or request error.

Validation runs before load starts. It rejects unknown YAML fields, empty names where needed, empty request URLs, invalid methods, steps that define both `request` and `parallel`, empty parallel groups, unsupported extract expressions, and obvious unresolved template references against declared variables.

## Metrics

Metrics store all latencies for exact percentile calculation at summary time. This is acceptable for v1 and documented as a deliberate trade-off; very large runs can later switch to t-digest or HDR-style sketches.

The summary includes:

- Total requests.
- Success and error counts.
- Error rate.
- Actual RPS.
- Bytes per second.
- Min, max, mean, p50, p90, p95, p99.
- Status-code distribution.
- Per-step summaries plus an overall summary.
- Time-series samples for report charts.

## Reports

JSON output uses a stable documented schema containing config, timings, overall summary, per-step summaries, and status-code distributions.

HTML output is a single standalone file generated through `html/template`. It inlines CSS, a small chart renderer, and JSON report data. It does not require a server.

## CLI

Commands:

- `goload run`
- `goload version`

`run` validates exactly one of `--url` or `--scenario`, requires at least one of `--requests` or `--duration`, supports `--requests` and `--duration` together, and exposes all flags listed in `goload-spec.md`, including `--stop-on-error`.

## Error Handling

All worker-path errors are converted into `Result.Err` where possible so the run can complete and report failures. Setup and validation failures return wrapped errors. There are no panics in normal execution paths.

## Testing

Test coverage focuses on high-risk behavior:

- `metrics`: exact percentiles, error rate, status codes, per-step aggregation.
- `scenario`: valid YAML, known-field rejection, invalid structures, env/template substitution, JSON/header extraction.
- `runner`: request counts against `httptest.Server`, RPS throttling, context cancellation, scenario sessions, race safety.
- `report`: stable JSON encoding and HTML template generation.
- `cli`: flag validation and header/body parsing.

Final verification targets:

- `go test -race ./...`
- `go vet ./...`
- `golangci-lint run`
- `go build ./...`

## Delivery

The repository includes:

- `go.mod` with module path `github.com/egordushenko/goload`.
- MIT `LICENSE`.
- README with install instructions, quick start, scenario documentation, comparison table, architecture diagram, JSON schema notes, and reproducible demo commands plus generated report assets.
- `.github/workflows/ci.yml` for vet, lint, race tests, coverage, and matrix builds.
