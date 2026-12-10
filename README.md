# base-go-project

Base Go backend service following the Back Market Go Policy: Hexagonal
Architecture (Ports & Adapters), Gin as the web framework, Cobra for the CLI,
Viper for configuration, and a 90% coverage floor.

## Layout

```
cmd/base-go-project/       Entry point only: maps the CLI error to the exit code
internal/
  cli/                     Cobra command tree (root, serve) and DI wiring
  domain/system/           System domain entity, pure stdlib
  application/readiness/  Readiness use case backed by the system aggregate
  infrastructure/
    config/                Viper env-only configuration
    httpapi/               HTTP driving adapters (Gin engine, health handlers)
    logger/                slog JSON logger (bm-logging-go swap point)
```

`internal/repository/` is intentionally absent: the project has no
persistence yet. When a database lands:

1. Declare the port interface at the consumer level in `internal/application/`.
2. Put data models and sqlc-generated implementations in `internal/repository/`.
3. Put golang-migrate up/down pairs in `migrations/`.

## Endpoints

| Route | Purpose |
| --- | --- |
| `GET /health/liveness` | Liveness probe |
| `GET /health/readiness` | Readiness probe |

Domain routes mount under `/api/<system-name>/...`. Exposing the first
consumer-facing route triggers the OpenAPI v3 + ogen adoption.

## Configuration

Environment variables only (12-factor), all with defaults:

| Variable | Default | Description |
| --- | --- | --- |
| `BASE_GO_PROJECT_HTTP_HOST` | `0.0.0.0` | Listen host |
| `BASE_GO_PROJECT_HTTP_PORT` | `8080` | Listen port |
| `BASE_GO_PROJECT_LOG_LEVEL` | `info` | Log level: debug, info, warn, error |

Known viper semantics: an empty environment variable is treated as unset and
falls back to the default.

## Development

```sh
make run       # run the service
make test      # unit tests with the >= 90% coverage gate
make coverage  # browse per-line coverage
make lint      # golangci-lint
make fmt       # gofmt + goimports
make watch     # live reload (air)
make build     # build bin/base-go-project with the version stamp
```

Air (live reload): `go install github.com/air-verse/air@latest` (the module
moved from `cosmtrek/air` to `air-verse/air`).

## Decisions

- **Logging**: stdlib `log/slog` JSON to stdout. `internal/infrastructure/logger`
  is the single swap point for `bm-logging-go` (zap) in production services;
  replace the handler internals of that package and every call site keeps
  working unchanged.
- **Observability**: no OTEL SDK wiring in this scaffold (COFO packages are
  internal). When tracing lands, create `internal/infrastructure/observability/`
  and use Jaeger for local development.
- **HTTP server**: `http.Server` with `ReadHeaderTimeout` (gosec G112) and
  graceful shutdown on SIGINT/SIGTERM with a 10s drain timeout.
- **Config**: env-only, no flags on `serve`, avoids `BindPFlag` precedence
  pitfalls; defaults are registered so viper `AutomaticEnv` resolves every key.
- **Ports at the consumer level**: `httpapi.HealthService` is declared where it
  is consumed and asserted at compile time against the application service.
- **CI**: `.github/workflows/ci.yml` runs lint, the coverage-gated test suite,
  and `go build ./...`.