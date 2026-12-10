# base-go-project

Training scaffold for a Back Market-style Go backend service: hexagonal
architecture (ports & adapters), Gin, Cobra, Viper, and slog JSON logging.
No persistence yet; two health endpoints are the entire HTTP surface.

**Stack:** Go (toolchain pinned in `go.mod`), Gin, Cobra, Viper, testify;
golangci-lint v2; air for live reload; GitHub Actions for CI.
**Owner:** Personal/training repository (Luis Alvarez). No team, Slack
channel, or CODEOWNERS.
**What agents can do here:** Run, test, lint, format, and build fully locally.
No external services, credentials, or environment files are required.

## Environment setup

- **Required tools:** Go toolchain matching `go.mod`; `golangci-lint` v2.x
  (CI pins v2.15.0); `air` for `make watch`, installed via
  `go install github.com/air-verse/air@latest`.
- **Bootstrap:** none — `go build ./...` resolves everything.
- **Local dependencies:** none. Configuration is env-only
  (`BASE_GO_PROJECT_HTTP_HOST`, `BASE_GO_PROJECT_HTTP_PORT`,
  `BASE_GO_PROJECT_LOG_LEVEL`) and every key has a default.
- **Environment files:** none. `.env` is gitignored and unused.

### Human-required actions

None. The normal loop is fully agent-runnable; nothing here talks to cloud
services, registries, or production.

## Commands

```bash
make run       # run the service (go run ./cmd/base-go-project serve)
make test       # full suite: -race, atomic coverage, TOTAL >= 90% gate
make lint       # golangci-lint run
make fmt        # gofmt -l -w . + golangci-lint fmt
make build      # version-stamped binary at bin/base-go-project
make coverage   # HTML per-line coverage of the last make test run
make watch      # air live reload (requires air installed)
make clean      # remove bin/ tmp/ coverage artifacts
```

Run one package or one test while iterating:

```bash
go test ./internal/infrastructure/config/
go test ./internal/application/readiness/ -run TestService -v
```

## Definition of done

1. `make lint` reports no issues.
2. `make test` passes, including the total-coverage gate.
3. `go build ./...` compiles (CI's third job).
4. `golangci-lint fmt --diff` is empty.
5. Every substantive response names the agent that produced it.

## Do not break

- The coverage floor (`COVERAGE_THRESHOLD ?= 90` in `Makefile`) is policy.
  Never lower it to make a red suite green; add tests instead. The gate is on
  TOTAL coverage across all packages, not per-package.
- `main.version` (`cmd/base-go-project/main.go`) is stamped by `make build`
  via `-ldflags "-X main.version=$(VERSION)"` and surfaces in the readiness
  payload. Renaming it breaks the stamp; update the `Makefile` in the same
  change.
- Port interfaces are declared at their consumer, not their provider
  (`httpapi.HealthService`), with the compile-time assertion
  `var _ HealthService = (*readiness.Service)(nil)`. Keep that pattern for new
  ports.
- Config is env-only with no CLI flags on `serve` (deliberate: avoids
  viper `BindPFlag` precedence pitfalls). Every new config key needs a
  `SetDefault` call in `internal/infrastructure/config/config.go`, or
  `AutomaticEnv` cannot resolve it.
- `.opencode/` is local-only (gitignored), except `.opencode/agents/`,
  which is tracked (Go agents synced from spec-core). Never commit the rest
  of `.opencode/` (node_modules, package files, scratch docs).

## Gotchas and tribal knowledge

- `golangci-lint run` fails to parse `.golangci.yml` → you are running
  golangci-lint v1. The config is `version: "2"` format; install a v2.x
  binary (CI pins v2.15.0).
- `make test` exits 1 with "total coverage ... below ... threshold" → the
  90% floor is on the TOTAL, not per-package (e.g. `cmd/base-go-project` sits
  around 33% by design). Add tests; do not touch the threshold.
- `air: command not found` → the module moved from `cosmtrek/air` to
  `air-verse/air`; install with
  `go install github.com/air-verse/air@latest`.
- `sloglint` requires camelCase log keys (`slog.String("serviceId", ...)`).
- gosec findings in `_test.go` are excluded by `.golangci.yml` rules; do not
  add `#nosec` comments in tests (`nolintlint` flags stale directives).
- Setting a `BASE_GO_PROJECT_*` variable to an empty string means "unset" to
  viper: the default applies. This is viper semantics, not this repo's code.

## Conventions

- PR titles use Conventional Commits. No Jira ticket references — this is a
  training repo, confirmed by the owner as an exception to the Back Market
  default.
- CI is GitHub Actions (`.github/workflows/ci.yml`): lint, coverage-gated
  test, `go build ./...`. There is no CircleCI config here. Nothing deploys
  or releases on merge to `main`.
- No pre-commit hooks are configured; the gates are `make lint` / `make test`
  run manually and in CI.
- Logging is stdlib `log/slog` JSON to stdout. `internal/infrastructure/logger`
  is the single swap point for `bm-logging-go` (zap) in production services:
  replace its handler internals, never the call sites.
- Layout and future adoption steps (sqlc, golang-migrate, OpenAPI + ogen,
  OTEL) are decided in `README.md` — follow it before adding infrastructure.

## Deeper context

- Before changing layout, ports, or planned infrastructure adoption, read
  `README.md` (sections: Layout, Decisions) — it is authoritative for this
  scaffold.

## Subagent delegation

Delegation is not optional. Any request that reads, analyzes, reviews,
evaluates, explains, debugs, plans, or modifies this repository is a task,
and every task starts with a delegation. Working directly is allowed only
to (a) gather exactly what is needed to write the delegation prompt, and
(b) verify the delegate's result.

Route by this table, first match wins:

| Task shape | Delegate to |
| --- | --- |
| Any Go code: writing, refactoring, reviewing, architecture assessment, debugging | backend-go-developer |
| Build/tooling, module layout, Makefile, CI, non-service Go | go-generalist-developer |
| Multi-file discovery ("where does X live") feeding another task | explore, then route the real task per this table |
| Anything else touching the repo | general |

If no row matches, ask the user which agent to use — never silently
self-assign. "Read-only", "small", "I want first-hand context", or
"faster myself" are not exemptions; if the thought appears, delegate.

Agent definitions live in `.opencode/agents/` (tracked);
`explore` and `general` are opencode built-ins.

## Keeping this file accurate

- If an instruction proves false because a command fails, a path moves, or
  repository behavior changes, correct it in the same change and cite the
  evidence in the PR description. This applies to every section, including
  Do not break and Gotchas and tribal knowledge.