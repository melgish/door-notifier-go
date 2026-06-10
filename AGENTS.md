# AGENTS.md

## Quick commands

- Run tests: `go test ./...`
- Build: `go build -o door-notifier`
- Docker build: `docker build -t door-notifier .`

## Architecture

- Single-package app: all code in `main.go`, tests in `main_test.go`.
- No external dependencies — only stdlib.
- Runs as an infinite loop: polls a sensor URI on a ticker, POSTs status changes to an NTFY server.
- All settings come from environment variables; invalid config causes fatal exit at startup.

## Environment variables (all required at runtime)

| Variable | Default | Notes |
|---|---|---|
| `NOTIFY_URI` | — | NTFY server URL (required) |
| `NOTIFY_TOKEN` | — | Bearer token for NTFY (required) |
| `SENSOR_URI` | — | Door sensor URL (required) |
| `SENSOR_INTERVAL` | `5m` | Polling interval (`time.Duration` format) |
| `NOTIFY_AFTER` | `1h` | Repeat notification interval when door stays open |
| `NOTIFY_ON_START` | `false` | Send initial status on startup |

## Testing

- Uses `net/http/httptest` for sensor and NTFY mocks.
- `Test_loadSettings` calls `os.Clearenv()` — safe to run in isolation.
- `Test_getDuration` sets/unsets individual env vars with `defer` cleanup.
- No fixtures, no integration tests, no external services needed.

## Docker

- Multi-stage: `golang:1.26.4-trixie` → `scratch`.
- Static binary: `CGO_ENABLED=0 GOOS=linux go build -a -ldflags="-s -w"`.
- Runs as non-root user `65534:65534`.
