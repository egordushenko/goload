# goload

[![CI](https://github.com/egordushenko/goload/actions/workflows/ci.yml/badge.svg)](https://github.com/egordushenko/goload/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/go-1.23%2B-00ADD8)
![License](https://img.shields.io/badge/license-MIT-green)

`goload` is an HTTP load-testing CLI with YAML scenarios for multi-step user flows.

## Install

```bash
go install github.com/egordushenko/goload/cmd/goload@latest
```

## Quick Start

```bash
goload run --url https://example.com/api --requests 5000 --concurrency 50
goload run --url https://example.com/api --duration 30s --concurrency 100 --rps 200
goload run --url https://example.com/api --requests 1000 --json results.json --report report.html
```

Live output updates in-place while the run is active:

```text
reqs: 8431 | rps: 702.00 | p95: 180ms | errors: 0.14%
```

## Scenarios

Scenario mode runs one virtual user session per worker job. Steps are sequential by default, and a `parallel` block runs child requests concurrently inside the same session.

```yaml
name: "User checkout flow"
variables:
  base_url: "https://api.example.com"
  api_key: "${API_KEY}"

steps:
  - name: "login"
    request:
      method: POST
      url: "{{base_url}}/auth/login"
      headers:
        Content-Type: application/json
      body: |
        {"user": "test", "pass": "test"}
    extract:
      token: "json:$.access_token"
    expect:
      status: 200

  - name: "get_profile"
    request:
      method: GET
      url: "{{base_url}}/profile"
      headers:
        Authorization: "Bearer {{token}}"
    expect:
      status: 200

  - name: "parallel_widgets"
    parallel:
      - name: "widget_a"
        request: { method: GET, url: "{{base_url}}/widgets/a" }
      - name: "widget_b"
        request: { method: GET, url: "{{base_url}}/widgets/b" }
```

Run it:

```bash
goload run --scenario examples/checkout.yaml --duration 60s --concurrency 20 --report report.html
```

Supported extraction expressions:

- `json:$.path` reads a value from the response body.
- `header:Name` reads a response header.

By default a failed `expect.status` records an error and the virtual session continues. Use `--stop-on-error` to stop the current session after the first failed step.

## Reports

JSON reports include config, overall summary, status-code distribution, time-series samples, and per-step summaries.

```bash
goload run --url https://example.com --requests 100 --json results.json
```

HTML reports are standalone files with inline styles, embedded JSON data, status-code tables, and step breakdown.

```bash
goload run --url https://example.com --requests 100 --report report.html
```

## Comparison

| Feature | goload | hey | vegeta |
|---|---:|---:|---:|
| Single endpoint load test | yes | yes | yes |
| Duration and request-count limits | yes | yes | yes |
| RPS throttling | yes | limited | yes |
| JSON output | yes | no | yes |
| HTML report | yes | no | plot support |
| Multi-step YAML scenarios | yes | no | no |
| Extract response data into later steps | yes | no | no |
| Parallel requests inside a user flow | yes | no | no |

## Flags

| Flag | Default | Description |
|---|---:|---|
| `--url` |  | Target URL for simple mode |
| `--scenario` |  | YAML scenario path |
| `--method` | `GET` | HTTP method for simple mode |
| `--header`, `-H` |  | Repeatable request header, `Name: value` |
| `--body` |  | Request body or `@file.json` |
| `--requests`, `-n` | `0` | Total jobs; `0` means unlimited until duration/cancel |
| `--duration`, `-d` | `0` | Run duration |
| `--concurrency`, `-c` | `10` | Worker count |
| `--rps` | `0` | Request/session jobs per second; `0` disables throttling |
| `--timeout` | `30s` | Per-request timeout |
| `--report` |  | HTML report path |
| `--json` |  | JSON report path |
| `--insecure` | `false` | Skip TLS certificate verification |
| `--stop-on-error` | `false` | Stop current scenario session after a failed step |

Exactly one of `--url` or `--scenario` is required. At least one of `--requests` or `--duration` is required.

## Architecture

```mermaid
flowchart LR
  producer["producer"] --> jobs["job channel"]
  jobs --> workers["worker pool"]
  workers --> results["result channel"]
  results --> collector["collector"]
  collector --> metrics["metrics summary"]
  metrics --> reports["terminal / JSON / HTML"]
```

The collector is the only path that mutates metrics. Scenario workers execute one virtual session at a time; each request step emits a result with its `StepName`, so summaries include both overall and per-step metrics.

## JSON Schema Notes

Top-level fields:

- `config`: target, mode, concurrency, requests, duration, RPS, start time.
- `summary`: overall totals, rates, latency percentiles, status codes, samples, and `steps`.

Durations are encoded as Go duration nanoseconds in JSON.

## License

MIT
