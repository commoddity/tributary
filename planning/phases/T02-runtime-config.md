# T02 — Runtime configuration

**Status**: Done
**Feature**: F01
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T01
**Next**: T03
**Layer**: L1
**Behavior change**: yes
**Irreversible**: no

## Description

Delivers the runtime every later endpoint stands on: YAML + environment configuration, structured JSON logging, the `net/http` server shell with graceful shutdown, `/healthz` and `/readyz`, the JSON error shape, the `tributary serve` subcommand, and the request-authentication middleware interface with the development-token implementation. Auth lives here rather than in T09 because every non-health endpoint from T09 onward must be wrapped by it (F01 D9). It sits right after the skeleton so CI (T03) and all later layers build on real config and logging.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-01 | planned | Pending | Planned | execution plan filled; config, readiness, dev token, and HTTP errors recorded in decisions.mdc | task-1-plan |
| 2026-12-01 | started | Planned | InProgress | execution began on T02-runtime-config | task-2-execute |
| 2026-12-01 | completed | InProgress | Done | verify green, definition of done applied, branch pushed | task-3-complete |

## Requirements

- [x] `internal/config`: one YAML file `tributary.yaml`, path from `--config` or `TRIBUTARY_CONFIG`; env overrides with prefix `TRIBUTARY_` and `__` nesting (e.g. `TRIBUTARY_DB__URL`); unknown keys fail startup (F01 D3). Only `internal/config` reads the environment (go.mdc).
- [x] Secrets (DB URL, API keys, tokens) come from the environment only and are never logged (F01 D3). Whether a secret set in YAML fails startup or is ignored is chosen during /task-1-plan.
- [x] `tributary.example.yaml` committed at the repo root, documenting every key and its default (F01 D3).
- [x] `internal/logx`: `log/slog` JSON handler; every line has `component`; request logs carry a request id; level from config; no document text, tokens or keys (F01 D4).
- [x] `internal/server`: `net/http` with Go 1.22+ routing patterns; graceful shutdown on SIGINT/SIGTERM with a configured timeout; request-id and access-log middleware (F01 D5).
- [x] `GET /healthz` = process up. `GET /readyz` = DB reachable and migrations applied (F01 D5). Until T07 no DB check exists: readiness is a list of named checks, and with no DB configured `/readyz` reports `db: "not_configured"`. Status code for that case chosen during /task-1-plan (503 fits D5's definition of ready). T07 registers the real check.
- [x] JSON errors `{"error": "<code>", "message": "<human text>"}` for 401, 404, 405 and 500 (F01 D5).
- [x] `tributary serve` starts the server; listen-address key chosen during /task-1-plan (F01 D2).
- [x] `internal/auth`: a middleware interface that protects every non-health endpoint, plus the dev-token implementation: token from `TRIBUTARY_AUTH__DEV_TOKEN`, compared in constant time (`crypto/subtle`), fixed development identity put in the request context (F01 D9). Header format and behavior when the token is unset chosen during /task-1-plan.

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Packages: `internal/config`, `internal/logx`, `internal/server`, `internal/auth`; `cmd/tributary` wires `serve` (F01 D2).
- Consider splitting: this task carries five behavior areas (config, logging, server shell, error shape, auth). Keep it to ≤5 behavior ACs. If the plan grows, give auth its own commit slices at minimum, or ask the human to split it into a separate INDEX row. Do not widen the ACs.
- Auth note: the hub lists "authentication or authorization changes" as irreversible. The INDEX and F01 intent mark only F04 auth tasks irreversible, and the dev token is local-only. /task-1-plan should confirm with the human whether adding the dev-token middleware needs a pause point.
- YAML needs a dependency (stdlib has none). Strict decoding (known fields only) gives "unknown keys fail". Unknown `TRIBUTARY_*` env vars must also fail. Library chosen during /task-1-plan; a new dependency needs a reason and a docs spoke or README row (go.mdc 9, security.mdc 5).
- Spokes: `go.mdc`, `security.mdc` (internal/server, internal/auth) logging (cmd, internal/server), `accounts.mdc` (the middleware hook F04 replaces; interface stays).
- Reference: F01 D2–D5, D9; `planning/checklists/security.md`, `planning/checklists/observability.md`.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-01
**Codebase snapshot:** branch `T02-runtime-config` opened from `T01-skeleton` at `d06ae5bb69ecbddc748a9738ff11eed6800a518b`. `main` and `origin/main` are `71de5eb24e90c6faee749ddb7cd32da426495262`. `go.mod` is `module github.com/commoddity/tributary` / `go 1.27` with no `require` and no `go.sum`. The only product package is `internal/buildinfo`. `cmd/tributary` still answers `serve`, `migrate`, and `push` with `tributary: <command> is not implemented` and exit 1. `make verify` is lint + `go test ./...` + build (`web-build` skips). golangci-lint enables errcheck; discard `fmt` print errors with `_, _ =`.
**Feature:** F01
**Execute model:** medium/small
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Build the runtime `tributary serve` stands on: one YAML file plus `TRIBUTARY_` environment overrides, JSON logs, an HTTP server with `/healthz`, `/readyz`, and `GET /v1/whoami`, the JSON error body, and the development-token middleware. Replace only the `serve` branch. `migrate` and `push` stay unimplemented. No-arg, `help`, `-h`, `--help`, and `version` stay exit 0. An unknown command stays exit 2.

The open choices in the requirements are closed. Follow `.cursor/rules/decisions.mdc` entries dated 2026-12-01 (process configuration, readiness body, development-token authentication, HTTP error body) and the shapes below. Do not redesign them.

Key files:

- `internal/config/config.go`, `internal/config/config_test.go` — new
- `tributary.example.yaml` — new, repo root
- `.cursor/rules/yaml.mdc` — new dependency spoke
- `.cursor/rules/general.mdc` — one new spoke-routing row
- `internal/logx/logx.go`, `internal/logx/logx_test.go` — new
- `internal/auth/auth.go`, `internal/auth/auth_test.go` — new
- `internal/server/server.go`, `internal/server/server_test.go` — new
- `cmd/tributary/main.go`, `cmd/tributary/main_test.go` — replace the `serve` branch and extend usage
- `README.md` — dependencies row, then getting-started and the product-code status cell
- `planning/phases/T02-runtime-config.md` — include in every slice commit
- `planning/phases/INDEX.md`, `.cursor/rules/decisions.mdc` — S1 only; do not edit the decision file again

Invariants:

- Only `internal/config` reads the environment. `cmd/tributary` calls `config.PathFromFlag` and `config.Load`. It does not call `os.Getenv` or `os.Environ`.
- Tests are table-driven where the cases share a shape. `t.Setenv`, `t.TempDir`, and `t.Context` are available. No test uses the network except `127.0.0.1`. No database, no paid API, no `//go:build integration`.
- `CGO_ENABLED` stays unset in the Makefile. The YAML module is pure Go. Do not add a `toolchain` line. Keep `go 1.27`.
- Do not log tokens, URLs from `TRIBUTARY_DB__URL`, document text, or panic values. Config errors name the key and omit the value.
- Neutral names only. Do not read `.private/`.
- Stage named paths. Never `git add -A`, never `--no-verify`, never a commit on `main`.
- Two dirty files are not this task: `.cursor/skills/audit-rules/SKILL.md` and `.cursor/skills/build-entire-feature/SKILL.md`. Do not stage, revert, edit, or fold them into a commit.
- Do not pause and do not return `NEEDS_HUMAN` for the dev-token middleware. The 2026-12-01 development-token decision is the resolution (intent beats `accounts.mdc` / `zeroauthy.mdc` on this point). T26 is the auth pause.
- Size check passed. The title is one capability. The five behavior areas are slices of one `serve` path, not an INDEX split. Do not start T03.

Docs opened 2026-12-01: https://pkg.go.dev/go.yaml.in/yaml/v4 — default module version `v4.0.0`, Apache-2.0 (libyaml-derived files MIT). The documented strict call is `yaml.Load(data, &dst, yaml.WithKnownFields(), yaml.WithUniqueKeys())`. Open that URL again in the execute session before writing `yaml.mdc`. Durations are not taken from the library: store them as strings and parse with `time.ParseDuration`.

### API the tests bind

`internal/config` (tests in package `config`, so they can call unexported `load`):

```go
type Config struct {
    HTTPListen      string
    ShutdownTimeout time.Duration
    LogLevel        slog.Level
    DatabaseURL     string
    DevToken        string
}

func Load(path string) (Config, error)          // passes os.Environ() to load
func PathFromFlag(flag string) string           // passes os.Environ() to pathFromFlag
func load(path string, environ []string) (Config, error)
func pathFromFlag(flag string, environ []string) string
```

`pathFromFlag`: non-empty flag wins, else a non-empty `TRIBUTARY_CONFIG`, else `tributary.yaml`.

`load` reads the file, then applies `environ`.

YAML algorithm:

1. Trim the bytes. If nothing remains, use an empty mapping. Comments-only input must also become the defaults (if `yaml.Load` rejects it, decode a node and treat a document with no mapping as empty).
2. `yaml.Load` into a `yaml.Node` with `WithKnownFields` and `WithUniqueKeys`.
3. Walk the mapping. Allowed top-level keys: `http`, `log`. Top-level `db` or `auth` returns `config: secret key %q is not allowed in YAML`. Any other top-level key returns `config: unknown key %q`. Nested allow-list: `http.listen`, `http.shutdown_timeout`, `log.level`. A nested stranger returns `config: unknown key "http.nope"` (dotted). Duplicate keys fail and the error contains the key name. None of these errors may contain the YAML value. Use a canary value in tests.
4. Decode the allowed fields into strings. Absent key means the default. Present empty string is invalid, not the default.
5. Apply the environment allow-list. Names:

| Variable | Effect |
| --- | --- |
| `TRIBUTARY_CONFIG` | ignored here (path only) |
| `TRIBUTARY_HTTP__LISTEN` | `http.listen` |
| `TRIBUTARY_HTTP__SHUTDOWN_TIMEOUT` | `http.shutdown_timeout` |
| `TRIBUTARY_LOG__LEVEL` | `log.level` |
| `TRIBUTARY_DB__URL` | `DatabaseURL`; empty means unset |
| `TRIBUTARY_AUTH__DEV_TOKEN` | `DevToken`; empty means unset |

Any other `TRIBUTARY_*` name returns `config: unknown environment variable %q` with the variable name, and the error must not contain the value. A set-but-empty listen, timeout, or level is `config: invalid <dotted key>`.

Defaults when the key is absent from both file and environment: `127.0.0.1:8080`, `10s`, `info`.

Validation: `net.SplitHostPort` must succeed and the port must be non-empty (`config: invalid http.listen`). `time.ParseDuration` must succeed and the result must be `> 0` (`config: invalid http.shutdown_timeout`). Level must be exactly `debug`, `info`, `warn`, or `error`, mapped to `slog.LevelDebug`, `LevelInfo`, `LevelWarn`, `LevelError` (`config: invalid log.level`). A missing file is `config: open <path>: <os error>` with `%w`.

`internal/logx`:

```go
func NewHandler(w io.Writer, level slog.Level) slog.Handler
func WithComponent(h slog.Handler, component string) *slog.Logger
```

`NewHandler` is `slog.NewJSONHandler` with that level. `WithComponent` returns `slog.New(h).With(slog.String("component", component))`. One handler, two loggers (`server` and `http`), so each line has a single `component`.

`internal/auth`:

```go
type Identity struct {
    Subject string
    Name    string
}

type Middleware interface {
    Wrap(next http.Handler) http.Handler
}

func NewDevToken(token string) Middleware
func IdentityFromContext(ctx context.Context) (Identity, bool)
```

Matching token stores `Identity{Subject: "dev", Name: "Development"}`. Header algorithm: the value must start with `bearer` plus one space, compared case-insensitively; the remainder is the token and must be non-empty and contain no spaces. Compare with `sha256.Sum256` of each side and `subtle.ConstantTimeCompare` on the digests. If the configured token is empty or the presented token is empty, reject before the compare can succeed. Failure writes status 401, `Content-Type: application/json`, `WWW-Authenticate: Bearer`, and body `{"error":"unauthorized","message":"missing or invalid token"}`. Do not call `next`. Do not log. Do not import `internal/server`.

`internal/server`:

```go
type ReadyCheck interface {
    Name() string
    Status(ctx context.Context) string
}

func NotConfigured(name string) ReadyCheck

type Options struct {
    Listen          string
    ShutdownTimeout time.Duration
    Handler         slog.Handler
    Auth            auth.Middleware
    Ready           []ReadyCheck
}

func New(opts Options) *Server
func (s *Server) Handler() http.Handler
func (s *Server) Handle(pattern string, h http.Handler)
func (s *Server) Run(ctx context.Context) error
func (s *Server) ServeListener(ctx context.Context, ln net.Listener) error
```

`New` registers `GET /healthz`, `GET /readyz`, and `GET /v1/whoami`. `Handle` wraps `h` with `opts.Auth` and panics if `Auth` is nil. `whoami` reads `IdentityFromContext` and writes 200 `{"subject":"dev","name":"Development"}`. A comment on that registration says T26 attaches a permission through the route helper. Do not add permission constants.

`GET /healthz` writes 200 `{"status":"ok"}` with no auth. `GET /readyz` writes `{"checks":[{"name":"...","status":"..."}]}` in slice order. Status 200 only when every status is `ok`. An empty slice is 200 and `{"checks":[]}`. Any other status, including `not_configured`, is 503. `NotConfigured(name).Status` returns `not_configured` and ignores the context.

`Run` listens on `opts.Listen`, then `ServeListener`. `http.Server` uses `Handler: s`, `ReadHeaderTimeout: 5 * time.Second`, and no `WriteTimeout`, no `ReadTimeout`, no `BaseContext` tied to the signal context (`BaseContext` stays unset or returns `context.Background()`). On `ctx.Done()`, call `Shutdown` with `context.WithTimeout(context.Background(), opts.ShutdownTimeout)`. `ListenAndServe` / `Serve` returning `http.ErrServerClosed` is success. Log `listen` and `shutdown` on the `server` component with `outcome` `success` or `error`. A listen failure is `server: listen: ...`. A shutdown failure is `server: shutdown: ...`.

`ServeHTTP` generates a request id (16 `crypto/rand` bytes, hex). On rand failure, write the 500 JSON body and return. Set response header `X-Request-Id`. Ignore an inbound request id. Recover panics: 500 JSON, log `error_class` `panic` and `operation` `serve`, and do not format the panic value.

Routing: `mux.Handler`. A non-empty pattern calls that handler. An empty pattern means the mux's own 404 or 405. Invoke that handler on a private recorder (do not import `httptest` from non-test code). Status 405: copy `Allow`, write JSON 405. Anything else: JSON 404. Do not rewrite the body of a matched pattern.

Access log, component `http`, message `request`, attributes `request_id`, `method`, `route` (matched pattern, or empty), `status`, `duration_ms` (`time.Duration.Milliseconds`), `outcome` (`error` when status >= 500, otherwise `success`). Level Error for `error`, Info otherwise. Never log the `Authorization` header or the body.

JSON errors, no HTML, `Content-Type: application/json`:

| Status | `error` | `message` |
| --- | --- | --- |
| 401 | `unauthorized` | `missing or invalid token` |
| 404 | `not_found` | `not found` |
| 405 | `method_not_allowed` | `method not allowed` |
| 500 | `internal` | `internal error` |

`cmd/tributary` usage constant, including the trailing newline and the column spaces:

```go
const usage = `Usage: tributary <command>

Commands:
  serve    start the HTTP service
  migrate  apply database migrations
  push     push documents
  version  print the version

Serve flags:
  --config PATH   config file (env TRIBUTARY_CONFIG, default tributary.yaml)
`
```

`serve` uses `flag.NewFlagSet("serve", flag.ContinueOnError)`, `SetOutput(io.Discard)`, and a `String` flag `config`. `ErrHelp` (`serve --help` or `serve -h`) prints the two usage lines below to stdout and returns 0:

```text
Usage: tributary serve [--config PATH]

  --config PATH   config file (env TRIBUTARY_CONFIG, default tributary.yaml)
```

Any other parse error: stderr `tributary: serve flags: <err>\n`, exit 2. A positional argument: stderr `tributary: serve does not take arguments\n`, exit 2. Then `path := config.PathFromFlag(*configFlag)`, `cfg, err := config.Load(path)`. On error: stderr `tributary: <err>\n`, exit 1. Build the handler on stderr, the two component loggers, and:

```go
server.New(server.Options{
    Listen: cfg.HTTPListen,
    ShutdownTimeout: cfg.ShutdownTimeout,
    Handler: handler,
    Auth: auth.NewDevToken(cfg.DevToken),
    Ready: []server.ReadyCheck{server.NotConfigured("db")},
})
```

`signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)`, `defer stop()`, `Run`. Clean shutdown returns 0. A listen or shutdown error returns 1. Do not print the token or the database URL.

`tributary.example.yaml` at the repo root, and it must load with the defaults and empty secrets:

```yaml
# Tributary process configuration.
# Copy to tributary.yaml. Secrets are environment variables, never keys in this file.
#
#   TRIBUTARY_DB__URL          database URL (no default; empty means the DB is not configured)
#   TRIBUTARY_AUTH__DEV_TOKEN  development token (no default; empty rejects protected routes)
#
# Override a key below with TRIBUTARY_<SECTION>__<KEY>, for example TRIBUTARY_HTTP__LISTEN.
# Unknown keys and unknown TRIBUTARY_* variables fail startup.

http:
  listen: 127.0.0.1:8080
  shutdown_timeout: 10s
log:
  level: info
```

`yaml.mdc` (open the Docs URL first, then write this file):

```markdown
---
description: YAML process configuration
globs:
  - "internal/config/**"
  - "tributary.example.yaml"
---

# YAML config

Docs: https://pkg.go.dev/go.yaml.in/yaml/v4

- Module `go.yaml.in/yaml/v4` v4.0.0. Pure Go. `CGO_ENABLED=0` stays valid.
- Decode with `yaml.Load(data, &dst, yaml.WithKnownFields(), yaml.WithUniqueKeys())`. Unknown fields and duplicate keys fail startup.
- Durations are strings in YAML (`10s`) parsed with `time.ParseDuration`. Do not rely on the library to decode `time.Duration`.
- Secret namespaces (`db`, `auth`) are rejected before the values are kept. Do not add a secret as a struct field with a yaml tag.

<!-- last-verified: 2026-12 -->
```

In `.cursor/rules/general.mdc`, add one row under Spoke routing, directly after the `**/*.go` row:

```markdown
| `internal/config/**`, `tributary.example.yaml` | `yaml.mdc`, `go.mdc` |
```

In the README dependencies table, add a row immediately after the Go row:

```markdown
| go.yaml.in/yaml/v4 | YAML process configuration | https://pkg.go.dev/go.yaml.in/yaml/v4 | [yaml.mdc](.cursor/rules/yaml.mdc) |
```

### Steps

1. Confirm the branch. Do not create it and do not check out `main`. → verify: `git branch --show-current` prints `T02-runtime-config`, and `git merge-base HEAD main` prints `71de5eb24e90c6faee749ddb7cd32da426495262`.

2. Set this task and the T02 INDEX row to `InProgress` per `/task-2-execute`. Do not commit yet. → verify: the task **Status** line and the T02 INDEX cell both say `InProgress`.

3. Commit S1. The plan and the decision file are already written. Stage by name:

```bash
git add -- planning/phases/T02-runtime-config.md planning/phases/INDEX.md .cursor/rules/decisions.mdc
git diff --cached --name-only
git commit -m "$(cat <<'EOF'
F01 T02 S1 Record the runtime configuration plan.

EOF
)"
```

→ verify: `git diff --cached --name-only` before the commit is exactly those three paths. After the commit, `git status --short` still shows only `.cursor/skills/audit-rules/SKILL.md` and `.cursor/skills/build-entire-feature/SKILL.md`. `git rev-parse main` is still `71de5eb24e90c6faee749ddb7cd32da426495262`. Do not use `--no-verify`. A red post-commit graphify hook does not undo the commit.

4. S2 red test. Add `internal/config/config_test.go` only, with `TestLoad` calling `load` and the cases in **Tests to add**. → verify: `go test ./internal/config` fails to build because `load` is undefined. That is the intended failure. Do not commit.

5. S2 implementation. `go get go.yaml.in/yaml/v4@v4.0.0`. If `go.mod` gains a `toolchain` line or the `go` line changes, put `go 1.27` back and delete the `toolchain` line. Write `config.go`, `tributary.example.yaml`, `yaml.mdc`, the general.mdc row, and the README dependency row. → verify: `gofmt -l internal/config` prints nothing; `go test ./internal/config` exits 0; `TestLoad` cases pass, including the canary checks; `test -f go.sum`.

6. Commit S2. Append the Commits row (SHA `—`) in the task file first. Stage by name:

```bash
git add -- go.mod go.sum internal/config/config.go internal/config/config_test.go tributary.example.yaml .cursor/rules/yaml.mdc .cursor/rules/general.mdc README.md planning/phases/T02-runtime-config.md
git diff --cached --name-only
git commit -m "$(cat <<'EOF'
F01 T02 S2 Add YAML and environment configuration.

EOF
)"
```

→ verify: the cached list is exactly those paths, then `make verify` exits 0. The skill dirt stays unstaged.

7. S3 red test. Add `internal/logx/logx_test.go` only. → verify: `go test ./internal/logx` fails to build because `NewHandler` is undefined. Do not commit.

8. S3 implementation. Write `logx.go` as the two functions above. → verify: `go test ./internal/logx` exits 0 and `gofmt -l internal/logx` prints nothing.

9. Commit S3 with the task file and the two logx files. Subject `F01 T02 S3 Add structured JSON logging.` → verify: `make verify` exits 0 and the cached path list is only those files.

10. S4 red test. Add `internal/auth/auth_test.go` only. → verify: `go test ./internal/auth` fails to build because `NewDevToken` is undefined. Do not commit.

11. S4 implementation. Write `auth.go`. → verify: `go test ./internal/auth` exits 0. A test token `canary-token` never appears in the response body.

12. Commit S4 with the task file and the two auth files. Subject `F01 T02 S4 Add development-token authentication.` → verify: `make verify` exits 0.

13. S5 red test. Add `internal/server/server_test.go` only. → verify: `go test ./internal/server` fails to build because `New` is undefined. Do not commit.

14. S5 implementation. Write `server.go` with the routes, the recorder, shutdown, and logs. → verify: `go test ./internal/server ./internal/auth ./internal/logx` exits 0. The shutdown test finishes inside `go test -timeout 30s ./internal/server` (the in-flight handler returns 200 after cancel, and `ServeListener` returns nil).

15. Commit S5 with the task file and the server files. Subject `F01 T02 S5 Add the HTTP server shell.` → verify: `make verify` exits 0.

16. S6 red test. Update `cmd/tributary/main_test.go` so the help golden string includes the new usage, and `serve` / `serve --config missing.yaml` expect exit 1 with `tributary: config: open ...` rather than `is not implemented`. → verify: `go test ./cmd/tributary` fails because usage and the serve stderr still describe the stub. Do not commit.

17. S6 implementation. Change `usage`, replace the `serve` arm with a call to `serve(args[1:], stdout, stderr)`, and leave `migrate` and `push` on the unimplemented arm. Update the README getting-started section and the product-code status cell as written under **README** below. → verify: `gofmt -l cmd/tributary` prints nothing; `go test ./cmd/tributary ./internal/...` exits 0.

18. Commit S6 with `cmd/tributary/main.go`, `cmd/tributary/main_test.go`, `README.md`, and the task file. Subject `F01 T02 S6 Start the server from the serve command.` → verify: `make verify` exits 0. `git rev-parse main` is still `71de5eb24e90c6faee749ddb7cd32da426495262`.

19. Runtime check from the repo root. Build a temporary binary so the recorded pid is the server, not the `go run` parent. If bind fails because 18080 is in use, stop and retry once with 18081. → verify: the curls and the exit code match.

```bash
go build -o /tmp/tributary ./cmd/tributary
TRIBUTARY_AUTH__DEV_TOKEN=canary-token TRIBUTARY_HTTP__LISTEN=127.0.0.1:18080 \
  /tmp/tributary serve --config tributary.example.yaml > /tmp/tributary-serve.out 2> /tmp/tributary-serve.err &
echo $! > /tmp/tributary-serve.pid
```

Wait until `curl -sf -o /dev/null http://127.0.0.1:18080/healthz` succeeds (retry for a few seconds, then fail). Then:

- `curl -sS -D - http://127.0.0.1:18080/healthz` → 200, body has `"status":"ok"`.
- `curl -sS -D - http://127.0.0.1:18080/readyz` → 503, body has `"name":"db"` and `"status":"not_configured"`.
- `curl -sS -D - http://127.0.0.1:18080/v1/whoami` → 401, body has `"error":"unauthorized"`.
- `curl -sS -D - -H 'Authorization: Bearer canary-token' http://127.0.0.1:18080/v1/whoami` → 200, body has `"subject":"dev"`.
- `curl -sS -D - http://127.0.0.1:18080/missing` → 404, body has `"error":"not_found"`.
- `curl -sS -D - -X POST http://127.0.0.1:18080/healthz` → 405, `Allow` contains `GET`, body has `"error":"method_not_allowed"`.

`/tmp/tributary-serve.err` is JSON lines with `component` and does not contain `canary-token`. `kill -TERM "$(cat /tmp/tributary-serve.pid)"`, then `wait` that pid; the exit code is 0. Delete `/tmp/tributary` and the three `/tmp/tributary-serve.*` files. Do not commit them.

20. Refresh the graph once after the source files exist. → verify: `GRAPHIFY_BACKEND=none graphify update .` runs. On success the task can say graph built. On a non-zero exit, say graph stale. Do not run any other graphify subcommand. Do not stage `graphify-out/`.

21. Fill **Verification** with the commands that passed. Fill **Files Modified**. Leave **Commits** SHAs as `—` except the subjects already recorded. Do not push. Do not start T03. → verify: `git log --oneline` shows S1 through S6 on top of `d06ae5b`, and `git status --short` lists no path outside `.cursor/skills/`.

### README

In S6, replace only the product-code status cell:

```markdown
| 🛠️ Product code | Skeleton builds — `make verify` is green |
```

with:

```markdown
| 🛠️ Product code | HTTP shell — `tributary serve` loads config and listens |
```

After the `make verify` code block in Getting started, before the paragraph that starts "The commands below work once", add the following paragraphs. The indented block is a bash fence in the README.

Run the HTTP service (no database until `T07`):

    ```bash
    cp tributary.example.yaml tributary.yaml
    TRIBUTARY_AUTH__DEV_TOKEN=dev go run ./cmd/tributary serve --config tributary.yaml
    ```

`--config` sets the YAML path. `TRIBUTARY_CONFIG` is the same path when `--config` is absent. The default path is `tributary.yaml` in the working directory. Override a non-secret key with `TRIBUTARY_<SECTION>__<KEY>` (`TRIBUTARY_HTTP__LISTEN`). `TRIBUTARY_DB__URL` and `TRIBUTARY_AUTH__DEV_TOKEN` are environment only; putting `db` or `auth` in YAML fails startup. `tributary.example.yaml` lists every key and its default.

`GET /healthz` is 200 when the process is up. `GET /readyz` is 503 with check `db` set to `not_configured` until the database task. `GET /v1/whoami` with header `Authorization: Bearer` and the dev token returns the development identity; a missing or wrong token is 401.

Do not edit other README sections in S6. The dependencies row is the S2 edit.

### Tests to add

`internal/config` `TestLoad`, calling `load(path, environ)` with `t.TempDir` files. One extra test calls `Load` after `os.Unsetenv` of every `TRIBUTARY_*` name and then `os.Setenv("TRIBUTARY_LOG__LEVEL", "warn")`, with cleanup that restores the previous environment. Do not use `t.Parallel` in this package.

- YAML with only comments, or an empty file: listen `127.0.0.1:8080`, timeout `10s`, level info, empty `DatabaseURL`, empty `DevToken`.
- `tributary.example.yaml` via a path relative to the module (`../../tributary.example.yaml` from this package): the same defaults.
- File sets `log.level` to `debug`; result is `slog.LevelDebug`; listen stays the default.
- Environ `TRIBUTARY_HTTP__LISTEN=127.0.0.1:9090` overrides a file listen of `127.0.0.1:8080`.
- Environ `TRIBUTARY_HTTP__SHUTDOWN_TIMEOUT=3s` yields `3 * time.Second`.
- YAML `nope: canary-yaml` fails, error contains `nope` and `unknown key`, and does not contain `canary-yaml`.
- YAML `http:\n  nope: canary-yaml` fails, error contains `http.nope`, and does not contain `canary-yaml`.
- Duplicate `listen` under `http` fails, error contains `listen`, and does not contain the second value `canary-dup`.
- Environ `TRIBUTARY_NOPE=canary-env` fails, error contains `TRIBUTARY_NOPE`, and does not contain `canary-env`.
- Environ `TRIBUTARY_CONFIG=/tmp/unused` together with a valid file is not an unknown-variable error.
- Environ `TRIBUTARY_DB__URL=postgres://db.example/app` and `TRIBUTARY_AUTH__DEV_TOKEN=dev-token-value` populate those fields. The file has no `db` or `auth`.
- YAML `db:\n  url: canary-yaml-secret` fails, error contains `secret key` and `db`, and does not contain `canary-yaml-secret`. Same for top-level `auth`.
- Missing path fails and the error contains `config: open`.
- `shutdown_timeout: no` fails and the error contains `http.shutdown_timeout`.
- `log.level: loud` fails and the error contains `log.level`.
- `listen: not-a-port` fails and the error contains `http.listen`.
- Environ `TRIBUTARY_HTTP__LISTEN=` (empty) fails and does not fall back to the default.

`internal/logx`: one test writes through `WithComponent(NewHandler(buf, slog.LevelInfo), "test")`. An Info line is JSON and has `"component":"test"`. A Debug line produces no output.

`internal/auth`, `httptest`, table of `Authorization` values against configured token `dev-token-value`:

- no header, empty header, `Bearer`, `Bearer `, `Basic dev-token-value`, `Bearer dev-token-value extra`, wrong token, configured token empty with `Bearer dev-token-value`, configured token empty with `Bearer `: all 401, same `error` and `message`, `WWW-Authenticate` is `Bearer`, body does not contain `dev-token-value`.
- `Bearer dev-token-value` and `bearer dev-token-value`: next handler sees `Identity{Subject: "dev", Name: "Development"}`.

`internal/server`, token `canary-token`, ready check `NotConfigured("db")`, log buffer on the shared handler:

- `GET /healthz` and `HEAD /healthz` are 200 with `status` `ok` and no token.
- `GET /readyz` is 503; one check, name `db`, status `not_configured`.
- `GET /v1/whoami` with no token and with `Bearer wrong` are 401, `error` `unauthorized`.
- `GET /v1/whoami` with `Bearer canary-token` is 200, `subject` `dev`, `name` `Development`.
- `GET /missing` is 404, `error` `not_found`.
- `POST /healthz` and `POST /v1/whoami` are 405, `error` `method_not_allowed`, `Allow` contains `GET`.
- Every response has `Content-Type: application/json` and `X-Request-Id` of 32 hex characters. The access log is one JSON line with `component` `http`, the same `request_id`, `method`, `route`, `status`, `duration_ms`, and `outcome`. The log does not contain `canary-token`.
- A route that panics with `panic("canary-panic")` returns 500 `internal` / `internal error`. The log has `error_class` `panic` and does not contain `canary-panic`.
- Shutdown: `Handle` `GET /hold`. The handler closes a started channel, waits on release, writes 200. `ServeListener` on `127.0.0.1:0` with `ShutdownTimeout` `2s`. After started, cancel the run context, then release the handler. The client reads 200 and `ServeListener` returns nil.

`cmd/tributary` `TestRun`: keep the no-arg, help, `-h`, `--help`, version, version-extra, migrate, push, and unknown-command cases. Extend the help golden string with the Serve flags block. Replace the two serve cases:

- `serve` → exit 1, stderr `tributary: config: open tributary.yaml: no such file or directory\n` (test cwd is the package directory, which has no file).
- `serve --config missing.yaml` → exit 1, stderr `tributary: config: open missing.yaml: no such file or directory\n`.
- `serve --bogus` → exit 2, stderr contains `tributary: serve flags:`.
- `serve --help` → exit 0, stdout contains `--config`.
- `serve --config tributary.yaml extra` → exit 2, stderr `tributary: serve does not take arguments\n`.

Do not call `run` with a config file that exists. That path blocks in `Run`.

### Commit subjects

1. `F01 T02 S1 Record the runtime configuration plan.`
2. `F01 T02 S2 Add YAML and environment configuration.`
3. `F01 T02 S3 Add structured JSON logging.`
4. `F01 T02 S4 Add development-token authentication.`
5. `F01 T02 S5 Add the HTTP server shell.`
6. `F01 T02 S6 Start the server from the serve command.`

### Verify commands

- `make verify`
- `go test ./internal/config ./internal/logx ./internal/auth ./internal/server ./cmd/tributary`
- `gofmt -l internal cmd`
- the runtime curls and `SIGTERM` in step 19
- `git log --oneline`
- `git rev-parse main`
- `GRAPHIFY_BACKEND=none graphify update .`

### Risks / pitfalls

- errcheck fails the build on an unchecked `fmt`, `Write`, `Encode`, `Listen`, or `Shutdown` error. Discard a deliberate print with `_, _ =`. Wrap the rest.
- `WithKnownFields` is the documented strict option. If a test shows an unknown key is accepted, stop and send the task back. Do not switch to `gopkg.in/yaml.v3`.
- `go get` may rewrite `go 1.27` or insert `toolchain`. Restore `go 1.27` and drop `toolchain` before committing.
- Ambient `TRIBUTARY_*` variables in the developer shell will fail `Load` if a test calls it without clearing them. Table tests call `load` with an explicit slice.
- `http.Server.WriteTimeout` kills the long responses T21 will add. Do not set it.
- Cancelling the signal context must not be the request `BaseContext`, or the in-flight handler is cancelled instead of being allowed to finish.
- `ServeMux.Handler` uses an empty pattern for both 404 and 405. Tell them apart with the recorder. Do not treat every empty pattern as 404.
- `GET` patterns also match `HEAD`. `POST /healthz` is the 405 case, not `HEAD /healthz`.
- The pre-commit hook runs `make verify`. Do not commit a red test. Each slice commit contains the test and the implementation together.
- `.cursor/skills/` dirt is not this task. `git add --` named paths only.
- T01's `_, _ =` discard pattern is required. A bare `fmt.Fprintf` fails lint.

### Pause points

- none. The dev-token middleware is F01 decision 9, recorded as not irreversible on 2026-12-01. Do not pause before S4 or S6.

### Out of scope

- `migrate`, `push`, goose, sqlc, ParadeDB, and a real database ping (T07 replaces the `db` check)
- Embeddings, ingest routes, OpenAPI, the docs site (T04), and CI (T03)
- Permission names, JWT, JWKS, and the auth server
- Loading a `.env` file
- `WriteTimeout`, request-body logs, and inbound `X-Request-Id` trust
- Editing `.cursor/skills/audit-rules/SKILL.md` or `.cursor/skills/build-entire-feature/SKILL.md`
- Pushing the branch or opening a pull request

### Execute model recommendation

- medium/small — the types, error strings, status codes, commit paths, and tests are fixed above.

## Test Plan

- Proven without T03+: table-driven unit tests for config loading (YAML only, env override, `__` nesting, unknown YAML key, unknown env key, secret only from env) using `t.Setenv` and `t.TempDir`; log-capture tests asserting JSON, `component`, request id and absence of secret values; `httptest` tests for `/healthz`, `/readyz` (`not_configured`), JSON 404/405, auth 401 vs pass-through with the dev identity; a shutdown test that an in-flight request completes after cancel.
- Runtime: `TRIBUTARY_AUTH__DEV_TOKEN=x go run ./cmd/tributary serve --config tributary.example.yaml`, then `curl` health, readyz and a protected route; send SIGTERM and see a clean exit.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [x] An unknown key in YAML or in `TRIBUTARY_*` env fails startup and names the key; env overrides YAML; secret values never appear in log output
- [x] `tributary serve`: `/healthz` 200; `/readyz` reports `db: "not_configured"`; SIGTERM drains in-flight requests and exits 0 within the timeout
- [x] Every log line is JSON with `component`; request log lines carry the request id, method, route, status and duration
- [x] A protected route without a token or with a wrong token returns 401 in the JSON error shape; the correct dev token reaches the handler with the development identity
- [x] Unknown routes and methods return the JSON error shape
- [x] README documents `serve`, the config file, the env override convention and `tributary.example.yaml` (T04 turns this into the configuration reference page)
- [x] Tests added or updated for new behavior
- [x] `make verify` green
- [x] Verification commands recorded and passing
- [x] No secrets committed
- [x] Each commit subject is `Fnn Tnn Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

*(Filled by `/task-2-execute`; re-confirmed by `/task-3-complete`)*

Run 2026-12-01 on `T02-runtime-config`:

- Red runs seen before each implementation: `go test ./internal/config` (undefined `Config`, `load`), `./internal/logx` (undefined `NewHandler`), `./internal/auth` (undefined `NewDevToken`), `./internal/server` (undefined `New`), `./cmd/tributary` (usage and stub `serve` output).
- `make verify` green on every slice commit (pre-commit hook); `go test -race -count=1 -timeout 30s ./internal/server ./internal/auth ./internal/logx` passes, including the shutdown drain test.
- `go test ./internal/config ./internal/logx ./internal/auth ./internal/server ./cmd/tributary` passes; `gofmt -l internal cmd` prints nothing; `go.mod` keeps `go 1.27` with no `toolchain` line.
- Runtime check (step 19) on `127.0.0.1:18080` with `tributary.example.yaml`: `/healthz` 200 `{"status":"ok"}`; `/readyz` 503 `db` `not_configured`; `/v1/whoami` 401 `unauthorized` without a token and 200 `subject` `dev` with `Bearer canary-token`; `/missing` 404 `not_found`; `POST /healthz` 405 with `Allow: GET, HEAD`. Stderr is JSON lines with `component`, contains no `canary-token`; `SIGTERM` exit 0 after a `shutdown` `success` line.
- Library check: decoding into `yaml.Node` does not reject duplicate keys even with `WithUniqueKeys`, and `yaml.Load` rejects zero documents; `config.go` loads with `WithAllDocuments` and checks duplicates itself (recorded in `yaml.mdc`).
- Reviewer pass (review.mdc, security.mdc, security checklist): no blocking findings. Optional nits left for close-out: re-panic `http.ErrAbortHandler`, `srv.Close()` after a shutdown timeout, an access-log line when request-id generation fails, the route logged on mux redirects, rejecting tabs in the token.
- Graph: the post-commit `graphify update .` hook succeeded on every commit (graph built).

Close-out re-check 2026-12-01 (`/task-3-complete`):

- Toolchain present: `Makefile` `verify`, `lefthook.yml`, `.golangci.yml`. `make verify`: golangci-lint `0 issues.`, `go test ./...` ok for all six packages, `web-build` skipped (no `web/package.json`), `go build ./...` ok.
- Runtime re-run on `127.0.0.1:18080` with `tributary.example.yaml`: same results as step 19 (`/healthz` 200, `/readyz` 503 `not_configured`, `/v1/whoami` 401 then 200 with the token, `/missing` 404, `POST /healthz` 405 `Allow: GET, HEAD`). Stderr has no `canary-token`; SIGTERM logged `shutdown` `success`.
- Definition of done: all items checked. The five reviewer nits are optional hardening, not DoD failures, and stay unapplied.
- Security checklist (untrusted HTTP input, auth middleware, env secrets): `.env` and variants are gitignored; secrets come only from the environment and never reach logs or errors (canary tests); config, header, and route input are validated before use; `/healthz` and `/readyz` are public by decision, every other route goes through `Handle` and the middleware; no shell, eval, or query; new dependency `go.yaml.in/yaml/v4` has `yaml.mdc` with its Docs URL; nothing destructive; `git revert` undoes every slice.
- Observability checklist (long-running server): `listen`, `serve`, and `shutdown` log `outcome` `success` or `error`; failures carry `operation` and `error_class`; the access log carries `request_id`, `method`, `route`, `status`, `duration_ms`, and `outcome`; no token, URL, body, or panic value is logged.

## Files Modified

*(Filled by `/task-2-execute`)*

- `internal/config/config.go`, `internal/config/config_test.go` — new
- `internal/logx/logx.go`, `internal/logx/logx_test.go` — new
- `internal/auth/auth.go`, `internal/auth/auth_test.go` — new
- `internal/server/server.go`, `internal/server/server_test.go` — new
- `cmd/tributary/main.go`, `cmd/tributary/main_test.go` — `serve` wired, usage extended
- `tributary.example.yaml`, `go.mod`, `go.sum` — new example config; `go.yaml.in/yaml/v4` v4.0.0
- `.cursor/rules/yaml.mdc` — new dependency spoke; `.cursor/rules/general.mdc` — routing row
- `README.md` — dependency row, getting-started `serve` section, product-code status
- `planning/phases/T02-runtime-config.md`, `planning/phases/INDEX.md`, `.cursor/rules/decisions.mdc` — plan, status, decisions

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F01 T02 S1 Record the runtime configuration plan. | `6d5b893` |
| S2 | F01 T02 S2 Add YAML and environment configuration. | `ad7940f` |
| S3 | F01 T02 S3 Add structured JSON logging. | `a6f8983` |
| S4 | F01 T02 S4 Add development-token authentication. | `7e489d6` |
| S5 | F01 T02 S5 Add the HTTP server shell. | `eb3c3a6` |
| S6 | F01 T02 S6 Start the server from the serve command. | `3227c9c` |
| S7 | F01 T02 S7 Record close-out for the runtime configuration. | — |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

*(Filled by `/task-3-complete` — runnable commands and what to look for, or
`Nothing to test — <why>`)*

From the repo root on branch `T02-runtime-config`, terminal 1:

```bash
cp tributary.example.yaml tributary.yaml
TRIBUTARY_AUTH__DEV_TOKEN=dev go run ./cmd/tributary serve --config tributary.yaml
# stderr: JSON lines with "component":"server", "msg":"listen", "outcome":"success"
```

Terminal 2:

```bash
curl -i http://127.0.0.1:8080/healthz                                  # 200 {"status":"ok"}
curl -i http://127.0.0.1:8080/readyz                                   # 503 {"checks":[{"name":"db","status":"not_configured"}]}
curl -i http://127.0.0.1:8080/v1/whoami                                # 401 {"error":"unauthorized",...}, WWW-Authenticate: Bearer
curl -i -H 'Authorization: Bearer dev' http://127.0.0.1:8080/v1/whoami # 200 {"name":"Development","subject":"dev"}
curl -i http://127.0.0.1:8080/missing                                  # 404 {"error":"not_found",...}
curl -i -X POST http://127.0.0.1:8080/healthz                          # 405, Allow: GET, HEAD
TRIBUTARY_NOPE=x go run ./cmd/tributary serve --config tributary.yaml  # exit 1: config: unknown environment variable "TRIBUTARY_NOPE"
```

Back in terminal 1, press Ctrl-C: a `shutdown` `success` line, exit 0. Each request logged one `component` `http` line with a `request_id` and no token. Delete `tributary.yaml` afterwards.

## Learnings

*(Filled by `/task-3-complete` / dialectic — link rule entries)*

- Execute consulted the yaml/v4 docs and found that decoding into `yaml.Node` ignores `WithUniqueKeys` and that `yaml.Load` rejects comments-only input. Both are already in [`yaml.mdc`](../../.cursor/rules/yaml.mdc), and the duplicate-key and comments-only cases in `TestLoad` refuse a regression, so the destination is the verify gate and no new rule was added.
- Dialectic: Nothing to capture — session was routine (graph fresh; `yaml.Node` has only `EXTRACTED` edges inside `config.go`; no new problem class beyond the existing spoke bullet).
- Downstream: no stale stubs. T07, T09, T16, T17, T21, and T26 already match the bindings in `decisions.mdc`. Feature sweep: not last task.

## Reality notes

Recorded by `/task-1-plan` on 2026-12-01. T01 is done on `T01-skeleton` at `d06ae5b` (`S1` `534ceda`, `S2` `3e77559`, `S3` `d06ae5b`). `main` is still `71de5eb`. This branch is `T02-runtime-config`, opened from that commit.

T01 left `serve`, `migrate`, and `push` as exit 1 `tributary: <command> is not implemented`. `fmt` print errors are discarded with `_, _ =` because errcheck is on. `internal/config`, `internal/logx`, `internal/server`, and `internal/auth` do not exist. There is no `go.sum` and no `tributary.example.yaml`. The README does not yet mention `serve` or the config file.

T01's close-out said downstream stubs were not stale. The open items in this stub (secret-in-YAML, listen key, `/readyz` status, auth header, unset token, YAML library, and whether the dev token pauses) are settled in the execution plan and in `.cursor/rules/decisions.mdc`. `accounts.mdc` still says every non-health route declares a permission and that any auth change pauses. F01 decision 9 is token-only until F04, and the pause stays on T26. Do not add a permission map in this task.

`go.yaml.in/yaml/v4` v4.0.0 was checked at https://pkg.go.dev/go.yaml.in/yaml/v4 on 2026-12-01. `WithKnownFields` and `WithUniqueKeys` are the documented strict options. Duration decoding by the library was not on that page; the plan parses duration strings itself.
