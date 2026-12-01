# T02 — Runtime configuration

**Status**: Pending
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

## Requirements

- [ ] `internal/config`: one YAML file `tributary.yaml`, path from `--config` or `TRIBUTARY_CONFIG`; env overrides with prefix `TRIBUTARY_` and `__` nesting (e.g. `TRIBUTARY_DB__URL`); unknown keys fail startup (F01 D3). Only `internal/config` reads the environment (go.mdc).
- [ ] Secrets (DB URL, API keys, tokens) come from the environment only and are never logged (F01 D3). Whether a secret set in YAML fails startup or is ignored is chosen during /task-1-plan.
- [ ] `tributary.example.yaml` committed at the repo root, documenting every key and its default (F01 D3).
- [ ] `internal/logx`: `log/slog` JSON handler; every line has `component`; request logs carry a request id; level from config; no document text, tokens or keys (F01 D4).
- [ ] `internal/server`: `net/http` with Go 1.22+ routing patterns; graceful shutdown on SIGINT/SIGTERM with a configured timeout; request-id and access-log middleware (F01 D5).
- [ ] `GET /healthz` = process up. `GET /readyz` = DB reachable and migrations applied (F01 D5). Until T07 no DB check exists: readiness is a list of named checks, and with no DB configured `/readyz` reports `db: "not_configured"`. Status code for that case chosen during /task-1-plan (503 fits D5's definition of ready). T07 registers the real check.
- [ ] JSON errors `{"error": "<code>", "message": "<human text>"}` for 401, 404, 405 and 500 (F01 D5).
- [ ] `tributary serve` starts the server; listen-address key chosen during /task-1-plan (F01 D2).
- [ ] `internal/auth`: a middleware interface that protects every non-health endpoint, plus the dev-token implementation: token from `TRIBUTARY_AUTH__DEV_TOKEN`, compared in constant time (`crypto/subtle`), fixed development identity put in the request context (F01 D9). Header format and behavior when the token is unset chosen during /task-1-plan.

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

**Date:**
**Codebase snapshot:**
**Feature:** F01
**Execute model:** medium/small (default) | large (only if justified)
**Behavior change:** yes
**Irreversible:** no

### Context for executor
- …

### Steps
1. … → verify: …
2. Behavior change: failing test → verify: it fails for the intended reason
3. Implementation → verify: the test passes

### Tests to add
- …

### Commit subjects
1. `Fnn Tnn S1 One imperative sentence.`

### Verify commands
- `make verify`

### Risks / pitfalls
- …

### Pause points
- none

### Out of scope
- …

### Execute model recommendation
- medium/small (default) | large — rationale: …

## Test Plan

- Proven without T03+: table-driven unit tests for config loading (YAML only, env override, `__` nesting, unknown YAML key, unknown env key, secret only from env) using `t.Setenv` and `t.TempDir`; log-capture tests asserting JSON, `component`, request id and absence of secret values; `httptest` tests for `/healthz`, `/readyz` (`not_configured`), JSON 404/405, auth 401 vs pass-through with the dev identity; a shutdown test that an in-flight request completes after cancel.
- Runtime: `TRIBUTARY_AUTH__DEV_TOKEN=x go run ./cmd/tributary serve --config tributary.example.yaml`, then `curl` health, readyz and a protected route; send SIGTERM and see a clean exit.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] An unknown key in YAML or in `TRIBUTARY_*` env fails startup and names the key; env overrides YAML; secret values never appear in log output
- [ ] `tributary serve`: `/healthz` 200; `/readyz` reports `db: "not_configured"`; SIGTERM drains in-flight requests and exits 0 within the timeout
- [ ] Every log line is JSON with `component`; request log lines carry the request id, method, route, status and duration
- [ ] A protected route without a token or with a wrong token returns 401 in the JSON error shape; the correct dev token reaches the handler with the development identity
- [ ] Unknown routes and methods return the JSON error shape
- [ ] README documents `serve`, the config file, the env override convention and `tributary.example.yaml` (T04 turns this into the configuration reference page)
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `Fnn Tnn Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

*(Filled by `/task-2-execute`; re-confirmed by `/task-3-complete`)*

## Files Modified

*(Filled by `/task-2-execute`)*

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| | | |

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

## Learnings

*(Filled by `/task-3-complete` / dialectic — link rule entries)*

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*
