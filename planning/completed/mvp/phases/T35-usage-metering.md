# T35 — Usage metering

**Status**: Done
**Feature**: F05
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T34
**Next**: T36
**Layer**: L4
**Behavior change**: yes
**Irreversible**: no — the `usage_events` / reservation migration is additive (new tables and indexes only). If planning finds any change to existing tables with live data, that step pauses (database.mdc inv. 7).

## Description

Path: metered, limited answer. Record every model call in a `usage_events` ledger and enforce limits before the call: per-user daily counts (default 20 quick, 1 research) and an instance monthly spending cap (default US$20) via atomic reservations, so concurrent requests cannot overshoot by more than one in-flight estimate. A breach returns HTTP 429 `limit_reached` or an SSE `error` event; retrieval-only endpoints keep working. Follows T34 because limits need the authenticated subject; precedes sign-in so the browser path in T36 is already metered.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |
| 2026-12-03 | planned | Pending | Planned | /task-1-plan (autonomous): eight slices; reservations in their own table with advisory locks; overrides behind `usage.Overrides` (Management API is T37); UTC resets | |
| 2026-12-03 | started | Planned | InProgress | /task-2-execute (autonomous) | |
| 2026-12-03 | completed | InProgress | Done | /task-3-complete: six commits, verify green, dialectic encoded in `accounts.mdc` and `database.mdc` | |

## Requirements

- [ ] Goose migration (additive): `usage_events` — user subject, kind (`quick` | `research` | `utility` | `eval`), conversation/job id, provider, model, input/output/reasoning/cached tokens, estimated cost, status; indexes for daily per-user counts and month-to-date totals (F05 D6). Reservation storage (table or `status` on the ledger row) chosen during /task-1-plan.
- [ ] Cost from a configurable per-model price table in config; every model call (chat + utility steps, all providers in the chain) writes a row from the usage F03 D4 captures (F05 D6).
- [ ] Before each quick answer: check user's today count vs. limit and month-to-date spend + outstanding reservations + estimate vs. cap; reserve atomically; settle with actual cost after; release on failure (F05 D7, accounts.mdc inv. 5). Ledger write transactional with the request outcome (Quality bar).
- [ ] Breach → HTTP 429 `{code: "limit_reached", message, resets_at}` before streaming starts; SSE `error` `{code: "limit_reached", message}` (plus `resets_at`) if detected after the stream opened; never 500 (F05 D7, accounts.mdc inv. 6). `resets_at`: next UTC/configured-timezone midnight for daily, first of next month for cap (timezone chosen during /task-1-plan).
- [ ] Cap reached → model calls pause for everyone; retrieval-only endpoints (search, fetch, facets, MCP) unaffected (F05 Success).
- [ ] Defaults from config: `daily_quick: 20`, `daily_research: 1`, monthly cap US$20. Per-user overrides read through `identity.Provider` from `app_metadata.tributary` with a 5-minute cache (implementation of the read path; writes are T37) (F05 D5).
- [ ] `research` kind and daily research limit exposed as a check F07's job engine calls; enforcement on a research path lands with F07 (T46).
- [ ] Global cap value readable at runtime so T37 can change it without restart (storage chosen during /task-1-plan).
- [ ] Log/metric: limit decisions (`allowed` / `limit_reached` with which limit), settled cost per call; no message text.

## Implementation Plan

### High-level notes (bootstrap)

- Files: `internal/usage` (ledger, price table, limiter/reservations), `migrations/` + `queries/` (sqlc), `internal/store`, `internal/chat` (hook before generation, settle after), `internal/model` (usage per call), `internal/identity` (override read + cache), `internal/config`.
- Spokes: `accounts.mdc`, `database.mdc`, `harness.mdc` (SSE `error` event), `security.mdc`, `go.mdc` logging, `zeroauthy.mdc` (Management API read of `app_metadata`).
- Pitfall: `Concurrent requests overshoot the cap` — reserve atomically (single SQL statement or serialized transaction / advisory lock), not check-then-insert.
- Pitfall: provider fallback (F03 D3) makes several model calls per answer; each is metered; the daily count increments once per answer.
- Pitfall: Management API outage must not 500 a chat — fall back to cached or config defaults and log.
- Reference: `planning/intents/F05.md` (D5, D6, D7, Quality bar, Success), `planning/intents/F03.md` D4, D7.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-03
**Codebase snapshot:** `fe11b91` on branch `T35-usage-metering`, opened from `T34-token-validation` (T34 is `✅`).
**Feature:** F05
**Execute model:** medium (default)
**Behavior change:** yes
**Irreversible:** no — the migration adds two tables and their indexes. It touches no existing table.

### Size note

The title is one capability: meter every model call and enforce limits before the call. Five
behavior bullets, all on one path (metered, limited answer). Autonomous mode: no split; the
work is cut into eight slices.

### Binding choices (later tasks copy only the lines they must obey)

1. **Reservation storage is its own table, not a `status` on the ledger.** `usage_reservations`
   holds in-flight estimates; `usage_events` holds settled facts. A settled event is immutable,
   and a reservation that never settles is deleted rather than left as a fake event. Rejected:
   a nullable `status` on `usage_events`, because the daily count and the monthly spend would
   both have to filter it, and a crashed process would leak rows into the ledger.
2. **Atomicity is one `INSERT ... SELECT` with a `WHERE` guard, plus an advisory lock.** The
   reservation insert selects the counts and the cap check in the same statement, so a
   concurrent pair cannot both pass. `pg_advisory_xact_lock(hashtext('tributary:usage_cap'))`
   serializes cap admission for the whole instance, and `pg_advisory_xact_lock(hashtext('tributary:usage_day:' || $subject))`
   serializes one user's daily count. Both are released at commit. No check-then-insert.
3. **Estimate before the call.** The estimate is `input_tokens_estimate * input_price +
   max_output_tokens * output_price` from the price table for the head model of the chat chain.
   Input tokens are estimated from the assembled prompt byte length divided by 4 (a documented
   rough ratio), and `max_output_tokens` comes from a new `usage.estimate_output_tokens`
   setting (default 800). A missing price row makes the estimate zero, which still counts
   against the cap by zero but still counts against the daily limit.
4. **Settle, then release.** After the answer, the actual `model.Usage` rows are written to
   `usage_events` in one transaction together with the reservation delete. On failure, panic,
   or client disconnect, the reservation is deleted and no event is written. A provider
   fallback that makes several model calls writes one event per call, all sharing the same
   `request_id`.
5. **Daily count is one per answered question, not per model call.** The daily limit counts
   `usage_events` rows of kind `quick` grouped by `request_id`, so the utility call inside an
   answer does not consume a second unit.
6. **`resets_at` is UTC.** Daily → the next UTC midnight. Monthly cap → the first of the next
   month, 00:00 UTC. Chosen over a configurable timezone because v1 is local and UTC needs no
   extra setting; recorded here so T37's admin screen renders the same value.
7. **The cap value is read from the database so T37 can change it without a restart.** A
   single-row `usage_settings` table (`id bool PRIMARY KEY DEFAULT true CHECK (id)`,
   `monthly_cap_usd numeric NOT NULL`, `daily_quick integer NOT NULL`, `daily_research integer NOT NULL`),
   seeded by the migration from defaults, cached in-process for 10 seconds. Config supplies the
   seed defaults only (`usage.daily_quick` 20, `usage.daily_research` 1, `usage.monthly_cap_usd`
   20) and the migration writes them on first run.
8. **Quota overrides: `identity.Provider` is not introduced yet.** D5 wants overrides read from
   `app_metadata.tributary` through the Management API, but the Management API client (and its
   M2M credentials) is T37's work. T35 ships a small `usage.Overrides` interface with a
   `ConfigOverrides` implementation that returns the config defaults, and the limiter takes it
   as a dependency. T37 adds the Management API implementation without touching the limiter.
   This obeys go.mdc ("consumers declare small role-named interfaces", "no speculation").
9. **The limiter is a middleware on `POST /v1/chat`, not inside the engine.** It runs after
   auth (so it has the subject) and before the store turn and the SSE headers, so a breach is a
   plain 429 with the exact body the rule names. A breach detected after the stream has opened
   is emitted as an SSE `error` event carrying `resets_at`.
10. **Retrieval-only routes are untouched.** `usage` is not wired into `internal/api/register.go`,
    `internal/mcp`, or `internal/ingest`, so search, facets, fetch, expand and MCP keep working
    when the cap is reached. A test proves it.

### Stub fixes (intent and decisions win)

- Requirement 2 ("every model call ... writes a row") is satisfied through `model.UsageRecorder`:
  the chain already calls `Recorder.Record` per model call (`internal/model/chain.go:159-176`),
  and T35 provides the real implementation. No change to the chain is needed.
- Requirement 5 ("per-user overrides read through `identity.Provider`") is scoped by binding
  choice 8: the read path lands here behind `usage.Overrides`; the Management API client is T37.
- Requirement 9 ("global cap readable at runtime") is binding choice 7.

### Context for executor

**Goal.** Every answered question reserves an estimate against the user's daily limit and the
instance's monthly cap before any model call, writes one ledger row per model call, and settles
the reservation. A breach is 429 `{"code":"limit_reached","message":...,"resets_at":...}` before
the stream opens, or an SSE `error` event after. Search and MCP are unaffected.

**Key files today**
- `internal/model/usage.go`: `Usage{InputTokens, OutputTokens, ReasoningTokens, CachedInputTokens}`,
  `UsageRecord{Usage, Provider, Model, Role, PromptVersion}`.
- `internal/model/recorder.go`: `UsageRecorder{Record(ctx, UsageRecord) error}`, `NopRecorder`, `MemRecorder`.
- `internal/model/chain.go:159`: `record` calls `Recorder.Record` per model call. `chain.go:25` holds
  `Recorder UsageRecorder`.
- `internal/model/price.go`: `PriceTable`, `NewPriceTable([]config.PriceRow)`, `Usage.WithCost`.
- `internal/config/models.go:42`: `PriceRow`. `internal/config/config.go`: section-per-loader pattern
  (`loadMCP`, `loadIdentity`), `allowed`, `envKeys`, `defaults`.
- `internal/api/chat.go:40`: `ChatDeps`, `chatHandler`, `postChat` (auth identity at line 77,
  store turn at 85, `startSSE` at 99). `RegisterChat` at line 56.
- `internal/store/store.go:36`: `Store{pool *pgxpool.Pool, url string}`; `db *db.Queries` is built per
  call from the pool (see `internal/store/conversations.go`).
- `internal/store/conversations.go`: `BeginChatTurn` shows the transaction style to follow.
- `migrations/00004_conversations.sql`: migration style, `-- +goose Up`/`Down`, plain `CREATE TABLE`.
- `queries/conversations.sql`: sqlc query style. `sqlc.yaml` generates `internal/store/db` with
  `emit_interface: true`.
- `cmd/tributary/serve.go:123`: `model.NewChainFromConfig(..., model.NopRecorder{})` — the wiring point.

**Invariants**
- accounts.mdc: reserve atomically before the call, settle after; overshoot at most one in-flight
  estimate; 429 `{code, message, resets_at}` (SSE `error`), never 500.
- database.mdc: goose SQL embedded, sqlc output committed in the same commit as the query, one
  transaction per write, integration tests carry `//go:build integration` and clean up.
- go.mdc: table-driven tests, `t.Context()`, `ctx` first, only `internal/config` reads env, slog
  JSON with `component`, never log message text or tokens, no map iteration for ordered output.
- security.mdc: validate at the boundary; one error shape per surface; no secrets in logs.

### Steps

**S1: usage settings and the additive migration.**

1. Write `migrations/00006_usage.sql` and `queries/usage.sql`. Migration:

   ```sql
   -- +goose Up
   CREATE TABLE usage_events (
     id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
     subject text NOT NULL,
     kind text NOT NULL CHECK (kind IN ('quick','research','utility','eval')),
     request_id uuid NOT NULL,
     conversation_id uuid,
     job_id text,
     provider text NOT NULL DEFAULT '',
     model text NOT NULL DEFAULT '',
     input_tokens integer NOT NULL DEFAULT 0 CHECK (input_tokens >= 0),
     output_tokens integer NOT NULL DEFAULT 0 CHECK (output_tokens >= 0),
     reasoning_tokens integer NOT NULL DEFAULT 0 CHECK (reasoning_tokens >= 0),
     cached_input_tokens integer NOT NULL DEFAULT 0 CHECK (cached_input_tokens >= 0),
     cost_usd numeric(12,6) NOT NULL DEFAULT 0 CHECK (cost_usd >= 0),
     created_at timestamptz NOT NULL DEFAULT now()
   );
   CREATE INDEX usage_events_subject_created_idx ON usage_events (subject, created_at DESC);
   CREATE INDEX usage_events_created_idx ON usage_events (created_at DESC);
   CREATE TABLE usage_reservations (
     id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
     subject text NOT NULL,
     kind text NOT NULL CHECK (kind IN ('quick','research')),
     request_id uuid NOT NULL,
     estimate_usd numeric(12,6) NOT NULL CHECK (estimate_usd >= 0),
     created_at timestamptz NOT NULL DEFAULT now()
   );
   CREATE INDEX usage_reservations_created_idx ON usage_reservations (created_at);
   CREATE TABLE usage_settings (
     id boolean PRIMARY KEY DEFAULT true CHECK (id),
     daily_quick integer NOT NULL CHECK (daily_quick >= 0),
     daily_research integer NOT NULL CHECK (daily_research >= 0),
     monthly_cap_usd numeric(12,2) NOT NULL CHECK (monthly_cap_usd >= 0),
     updated_at timestamptz NOT NULL DEFAULT now()
   );
   INSERT INTO usage_settings (daily_quick, daily_research, monthly_cap_usd)
   VALUES (20, 1, 20.00);
   ```
   `Down` drops the three tables in reverse order. → verify: `make test-integration` still passes
   (the migration runner test in `migrations/migrations_test.go` counts migrations; update its
   expected count if it pins one).

2. Queries in `queries/usage.sql`, all named so sqlc emits typed rows:
   - `GetUsageSettings :one` — the single settings row.
   - `UpdateUsageSettings :exec` — for T37; harmless here.
   - `InsertUsageEvent :exec`
   - `DeleteUsageReservation :exec`
   - `CountDailyQuickRequests :one` — `SELECT count(DISTINCT request_id) FROM usage_events WHERE subject = sqlc.arg(subject) AND kind = 'quick' AND created_at >= sqlc.arg(since)`.
   - `SumMonthlySpend :one` — `SELECT COALESCE(sum(cost_usd), 0)::numeric FROM usage_events WHERE created_at >= sqlc.arg(since)`.
   - `SumOutstandingReservations :one` — same shape over `usage_reservations`.
   - `ReserveUsage :one` — a single `INSERT ... SELECT` that returns the new id, or zero rows when
     the guard fails. The guard takes `daily_limit`, `daily_count`, `estimated_usd` and `cap_remaining`
     as parameters and is evaluated in SQL so one statement decides. The Go side holds
     `pg_advisory_xact_lock` before it.
   Run `make sqlc`. → verify: `go build ./internal/store/...` and `make sqlc` leaves a clean diff
   apart from generated files.

3. `internal/store/usage.go`: a `UsageStore` type over the pool with
   `Settings(ctx)`, `Reserve(ctx, ReserveRequest) (Reservation, error)`,
   `Settle(ctx, SettleRequest) error`, `Release(ctx, requestID) error`,
   `DailyQuickRequests(ctx, subject, since)` and `MonthlySpend(ctx, since)`.
   `Reserve` opens a transaction, takes the two advisory locks in a fixed order (instance cap
   first, then subject day) to avoid deadlock, reads the counts, calls `ReserveUsage`, and
   returns `ErrLimitReached{ResetAt}` when the guard rejects.
   → verify: new `internal/store/usage_integration_test.go` (`//go:build integration`) with
   `make test-integration` covering: reserve then settle writes one event and deletes the
   reservation; release writes nothing; the daily guard rejects at the limit; the cap guard
   rejects when `spend + outstanding + estimate` exceeds the cap; and a concurrency case with
   20 goroutines against a cap that admits 5 asserting at most 6 reservations succeed.

**S2: price table and the estimate.**

4. Failing tests first in `internal/usage/estimate_test.go`: cost for a known row; zero for a
   missing row; input estimate from bytes (`len/4`, minimum 1 for non-empty); the estimate
   formula `input*in + maxOutput*out`. → verify: the package does not compile (no `internal/usage`).
5. `internal/usage/estimate.go`: `type Estimator struct{ Prices model.PriceTable; MaxOutput int }`
   with `Estimate(promptBytes int, provider, modelID string) float64` and `PromptTokens(bytes int) int`.
   Reuse `model.Usage.WithCost` rather than recomputing prices. → verify: the S2 tests pass.

**S3: overrides and the limit decision (pure).**

6. Failing tests in `internal/usage/limit_test.go` for a pure `Decide(in DecisionInput) Decision`:
   under both limits → allowed; daily at the limit → refused with the daily reset; cap reached →
   refused with the month reset; `spend + outstanding + estimate` over the cap → refused; exactly
   at the cap → refused; overrides raise the daily limit; a zero limit refuses everything.
   Also `ResetsAt`/`NextUTCMidnight`/`FirstOfNextMonth` table tests across a month and a year
   boundary. → verify: tests fail to compile.
7. `internal/usage/limit.go`: `Decision{Allowed bool, Limit string, ResetAt time.Time}` where
   `Limit` is `"" | "daily" | "cap"`; `DecisionInput{DailyLimit, DailyCount int; MonthlyCapUSD,
   SpendUSD, OutstandingUSD, EstimateUSD float64; Now time.Time}`; `Decide`;
   `NextUTCMidnight`, `FirstOfNextMonth`. `internal/usage/overrides.go`:
   `type Overrides interface{ For(ctx, subject string) (Limits, error) }`,
   `Limits{DailyQuick, DailyResearch int}`, `ConfigOverrides{Limits}` returning the configured
   values and ignoring the subject. → verify: the S3 tests pass.

**S4: the limiter that ties store, overrides and estimator together.**

8. Failing tests in `internal/usage/limiter_test.go` against a fake store: allowed path reserves
   then returns a reservation handle; refusal returns `Decision.Limit == "daily"` with the reset;
   a nil price table still reserves; a store error is `ErrUnavailable`, never a panic; `Settle`
   writes the model records and releases; `Release` is called when the caller reports failure.
   → verify: tests fail to compile.
9. `internal/usage/limiter.go`: `type Limiter struct{ Store Store; Overrides Overrides;
   Estimator Estimator; Settings Settings; Log *slog.Logger; Now func() time.Time }` with
   `Reserve(ctx, ReserveInput) (*Handle, error)` and `(*Handle).Settle(ctx, []model.UsageRecord) error`
   / `(*Handle).Release(ctx) error`. `Handle` carries the request id, subject, kind and estimate.
   A refusal returns `*LimitReachedError{ResetAt}` with `Error()` `"limit reached"` and never
   includes message text. → verify: the S4 tests pass. `make verify` green.

**S5: the real recorder.**

10. Failing test in `internal/usage/recorder_test.go`: `Recorder.Settle` maps a
    `[]model.UsageRecord` into ledger rows with cost from the price table, keeps the subject,
    request id and kind from a context value, and returns the store error. → verify: fails to compile.
11. `internal/usage/recorder.go`: `type Recorder struct{ Store Store; Prices model.PriceTable }`
    implementing `model.UsageRecorder` by accumulating into a request-scoped buffer the limiter
    settles. Document that `model.Chain` calls `Record` per model call. → verify: tests pass.

**S6: settings loader and wiring.**

12. Failing config test: `usage.daily_quick` 20, `usage.daily_research` 1, `usage.monthly_cap_usd`
    20, `usage.estimate_output_tokens` 800 by default; negative values rejected with
    `config: invalid usage.<key>`; the example file still loads. → verify: `go test ./internal/config/` fails.
13. `internal/config`: add the `usage` section (`allowed`, `envKeys`, `defaults`, `loadUsage`), and
    fields `UsageDailyQuick`, `UsageDailyResearch`, `UsageMonthlyCapUSD`, `UsageEstimateOutputTokens`.
    Add the block to `tributary.example.yaml`. → verify: config tests pass and `make verify` is green.

**S7: the chat route returns 429 and meters.**

14. Failing handler tests in `internal/api/chat_test.go` (fake model, fake store, fake limiter):
    a refusal before the stream returns 429 with `content-type: application/json` and exactly
    `{"code":"limit_reached","message":"daily limit reached","resets_at":"<RFC3339>"}`; the SSE
    headers are **not** written; the body is not parsed from the stream. A limiter `ErrUnavailable`
    returns 503 `{"error":"usage_unavailable",...}` not 500. A breach reported after the stream
    opened writes an SSE `error` event with `code` and `resets_at`. → verify: tests fail.
15. `internal/api/chat.go`: add `Limiter` to `ChatDeps` (a small interface so tests need no Postgres);
    in `postChat`, after the identity check and before `BeginChatTurn`, call `Reserve`; on
    `*usage.LimitReachedError` write the 429 JSON and return; on other errors write 503.
    Settle in the same goroutine that runs `Answer`, and `Release` when `Answer` returns an error
    or the client disconnects. Extend the SSE `error` map with `resets_at` when the limiter
    reports a breach mid-stream. → verify: the S7 tests pass.
16. `cmd/tributary/serve.go`: build the `UsageStore`, `Limiter`, and `Recorder` from the pool and
    pass the real `Recorder` into `model.NewChainFromConfig` instead of `NopRecorder`, but only
    when `st != nil`. → verify: `go build ./cmd/... ./internal/...`, `make verify` green.

**S8: retrieval keeps working, and docs.**

17. Failing test: with the cap reached (a limiter that always refuses), `GET /v1/search` and
    `POST /mcp` still return their normal responses. → verify: it fails only if `usage` was wired
    into those routes; assert it passes and keep it as the guard.
18. Docs: `reference/configuration.md` gains a `## Usage and limits` table (four keys, defaults,
    env names) and a sentence that a breach is 429 `limit_reached` while retrieval keeps working;
    `reference/sse.md` documents the `error` event's `code` and `resets_at`;
    `reference/configuration.md`'s route table notes `POST /v1/chat` is metered;
    `docs/src/content/docs/concepts/` gets the limits paragraph on the accounts page if one exists,
    else a short section on the getting-started page's chat paragraph. `README.md`: one sentence
    where it describes chat, no feature ids. → verify: `make docs` builds.

### Tests to add
- `internal/store/usage_integration_test.go` (`//go:build integration`): reserve→settle, release,
  daily guard, cap guard, and the 20-goroutine concurrency case.
- `internal/usage/estimate_test.go`, `limit_test.go`, `limiter_test.go`, `recorder_test.go`.
- `internal/config/config_test.go`: the four usage keys, their defaults, and each rejection.
- `internal/api/chat_test.go`: 429 before the stream, 503 on limiter failure, mid-stream SSE `error`,
  and search unaffected.

### Commit subjects
1. `F05 T35 S1 Add the usage ledger, reservations and settings tables.`
2. `F05 T35 S2 Estimate the cost of one answer before it runs.`
3. `F05 T35 S3 Decide daily and monthly limit breaches.`
4. `F05 T35 S4 Reserve, settle and release usage around an answer.`
5. `F05 T35 S5 Record settled model usage into the ledger.`
6. `F05 T35 S6 Add the usage limit settings.`
7. `F05 T35 S7 Meter and limit the chat route.`
8. `F05 T35 S8 Document usage limits and keep retrieval unmetered.`

### Verify commands
- `make verify`
- `make test-integration` (local Compose DB, which is up)
- `go vet -tags integration ./cmd/... ./internal/...`
- `make docs`

### Risks / pitfalls
- **Deadlock between the two advisory locks.** Always take the instance-cap lock before the
  subject-day lock, in `Reserve` only.
- **A leaked reservation eats the cap forever.** `Release` is deferred on every early return; the
  integration test asserts a failed answer leaves zero reservations.
- **`numeric` scans as `pgtype.Numeric`.** Convert with `.Float64Value()` in the store, never
  compare a `float64` to the raw column in SQL.
- **The daily count must dedupe by `request_id`**, or provider fallback burns several units.
- **A cap of zero means every model call is refused**, which the fake-model tests rely on.
- **`startSSE` must not run before the limiter answers.** If it does, a 429 becomes a broken
  stream.
- **Integration tests need the DB.** They carry `//go:build integration` and are not part of
  `make verify`.

### Pause points
- none. The migration only creates tables and indexes and touches no existing table. If implementation
  finds it must alter `messages` or another live table, stop and ask.

### Out of scope
- The Management API client and `identity.Provider` quota-override reads, plus the admin writes (T37).
- Browser sign-in and the 429 UI copy (T36).
- Research-plan enforcement, which F07 calls through the kind and limit this task already exposes (T46).
- A metrics endpoint; structured logs only.

### Execute model recommendation
- medium. The design decisions are made here; the work is a migration, four small packages' worth
  of pure logic, and one wired handler.

## Test Plan

- Unit (table-driven): price table cost computation; limit decision (under, at, over daily limit; under/over cap with reservations); `resets_at` computation; override cache hit/expiry with a fake `identity.Provider`; Provider error → defaults.
- Handler tests: 21st quick answer → 429 with `{code, message, resets_at}`; breach after stream start → SSE `error` event; search endpoint still 200 when cap reached. Fake model, no paid calls.
- Integration (`//go:build integration`, local Compose DB): ledger insert/settle/release transactional with outcome; daily count and month-to-date queries use the indexes; concurrency test — N parallel requests against a tiny cap overshoot by at most one in-flight estimate.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it); `make test-integration`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] Every model call writes a `usage_events` row with tokens, provider, model and estimated cost.
- [ ] The 21st quick answer of the day (default limit) returns 429 `limit_reached` with `resets_at`; SSE path emits an `error` event.
- [ ] At the monthly cap, model calls pause for all users while retrieval-only endpoints keep working.
- [ ] Parallel requests against a tiny cap overshoot by at most one in-flight estimate (integration test).
- [ ] Per-user overrides from `app_metadata.tributary` apply within the cache window; defaults from config otherwise.
- [ ] Docs updated: configuration reference (price table, default limits, cap, override cache TTL), SSE events reference (`limit_reached`), API reference (429 body).
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F05 T35 Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

*(Filled by `/task-2-execute`; re-confirmed by `/task-3-complete`)*

All five slices are landed on `T35-usage-metering`; the plan's eight steps were folded into
five commits because the estimate, decision and limiter are one unit of work.

- `make verify` green at `6652870`: golangci-lint 0 issues, every package passes,
  web 165 tests, web build ok, `go build ./cmd/... ./internal/...` ok.
- `go vet -tags integration ./cmd/... ./internal/...` clean.
- `go test -tags integration ./internal/store/` green against the local Compose DB, including
  `TestUsageConcurrentReservations`: 20 goroutines against a cap that admits 5 reserved exactly 5.
- `make docs` builds 53 pages.
- Regression proofs, each reverted after it failed: skipping `Decide` makes both limiter refusal
  tests fail; skipping the chat limiter makes `TestPostChat_limitedBeforeStream` return 200 with a
  stream instead of 429.
- Bugs found and fixed while implementing: `pgtype.Numeric.Scan(float64)` fails, so cost columns
  were NULL and every reservation was refused (now scaled to micro-units); a zero cap allowed
  free calls (`0 > 0` false); `StartOfUTCDay` was missing from the reservation call so the daily
  window read NULL. Integration tests now reset the instance-wide ledger rows they measure.
- `go test ./...` cannot run in this environment (the operator's Postgres bind mount is
  unreadable to `go`); the explicit `./cmd/... ./internal/...` list is used instead, and the
  Makefile target already uses that list.

## Files Modified

- `migrations/00006_usage.sql`, `queries/usage.sql`, `internal/store/db/` (generated)
- `internal/store/usage.go`, `internal/store/usage_integration_test.go`
- `internal/usage/estimate.go`, `limit.go`, `limiter.go`, `recorder.go` and their tests
- `internal/config/config.go`, `config_test.go`, `tributary.example.yaml`
- `internal/api/chat.go`, `chat_test.go`, `limits_test.go`, `usage_adapter.go`
- `cmd/tributary/serve.go`
- `docs/src/content/docs/reference/configuration.md`, `reference/sse.md`, `concepts/web-app.md`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | F05 T35 S1 Record the usage metering plan. | 61fabbc |
| S2 | F05 T35 S2 Add the usage ledger, reservations and settings tables. | 8efc65d |
| S3 | F05 T35 S3 Estimate, decide and reserve usage before an answer. | 07da455 |
| S4 | F05 T35 S4 Meter and limit the chat route with a usage ledger. | 833f781 |
| S5 | F05 T35 S5 Document usage limits and keep retrieval unmetered. | 6652870 |
| S6 | F05 T35 S6 Record the usage metering verification. | e627051 |
| S7 | F05 T35 S7 Record close-out for usage metering. | — |

The plan's eight steps became six commits: the estimate, the decision function and the limiter
are one unit, and the config, recorder, chat route and wiring are one unit. Subjects were
rewritten to name what each commit actually contains.


Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

Needs the local stack with the identity settings and a `chat:use` token (see the
[local auth setup](docs/src/content/docs/self-hosting/auth.md)).

1. Start the stack and check the seeded settings:

   ```bash
   docker compose -f deploy/compose/compose.yaml -f deploy/compose/compose.dev.yaml up -d tributary
   psql "postgres://tributary:tributary@127.0.0.1:5432/tributary?sslmode=disable" \
     -c "select daily_quick, daily_research, monthly_cap_usd from usage_settings;"
   ```
   Success: one row with `20 | 1 | 20.00`.

2. Ask one question and confirm a ledger row appears:

   ```bash
   curl -sN -H "Authorization: Bearer $CHAT_TOKEN" -H 'content-type: application/json' \
     -d '{"message":"What subjects are in the corpus?"}' http://127.0.0.1:8080/v1/chat | tail -3
   psql "postgres://tributary:tributary@127.0.0.1:5432/tributary?sslmode=disable" \
     -c "select kind, request_id, provider, model, input_tokens, output_tokens, cost_usd from usage_events order by id desc limit 3;"
   ```
   Success: a `done` SSE frame, then ledger rows whose `request_id` is shared by the utility and
   chat calls of the same answer, with a non-zero `cost_usd` when a price row exists.

3. Prove the daily limit, then the reset:

   ```bash
   psql "postgres://tributary:tributary@127.0.0.1:5432/tributary?sslmode=disable" \
     -c "update usage_settings set daily_quick = 1;"
   # ask twice
   curl -sS -o /dev/null -w '%{http_code}\n' -H "Authorization: Bearer $CHAT_TOKEN" \
     -H 'content-type: application/json' -d '{"message":"first question here"}' http://127.0.0.1:8080/v1/chat
   curl -sS -H "Authorization: Bearer $CHAT_TOKEN" -H 'content-type: application/json' \
     -d '{"message":"second question here"}' http://127.0.0.1:8080/v1/chat
   ```
   Success: the first returns 200 and streams; the second returns 429 `application/json` with
   `{"code":"limit_reached","message":"the daily answer limit has been reached","resets_at":"<next UTC midnight>"}`.

4. Prove the cap pauses model calls but not retrieval:

   ```bash
   psql "postgres://tributary:tributary@127.0.0.1:5432/tributary?sslmode=disable" \
     -c "update usage_settings set monthly_cap_usd = 0;"
   curl -sS -o /dev/null -w '%{http_code}\n' -H "Authorization: Bearer $CHAT_TOKEN" \
     -H 'content-type: application/json' -d '{"message":"a third question"}' http://127.0.0.1:8080/v1/chat   # 429
   curl -sS -o /dev/null -w '%{http_code}\n' -H "Authorization: Bearer $CHAT_TOKEN" \
     "http://127.0.0.1:8080/v1/search?q=pigeons"                                                          # 200
   ```
   Success: 429 for chat (message names the monthly cap) and 200 for search.

5. Restore the defaults:

   ```bash
   psql "postgres://tributary:tributary@127.0.0.1:5432/tributary?sslmode=disable" \
     -c "update usage_settings set daily_quick = 20, monthly_cap_usd = 20;"
   ```

## Learnings

Dialectic: Mode A triggered (three corrective attempts, each with a non-obvious root cause).

- Encoded `.cursor/rules/database.mdc`: **A float must be scaled, not scanned, into `numeric`.**
  `pgtype.Numeric.Scan(float64)` returns an error and leaves `Valid:false`, so the column takes
  NULL and every guard that reads it silently fails. Scale to micro-units with `big.Int` and
  `Exp: -6`.
- Encoded `.cursor/rules/accounts.mdc`: the limiter is a route guard placed between identity and
  the stream, and `Decide` must treat a non-positive cap as "refuse everything" rather than
  relying on a `>` comparison.
- Refined `.cursor/rules/database.mdc`: integration tests that read an instance-wide aggregate
  must reset the rows they measure, because the local DB is shared between runs.

## Reality notes

Checked on 2026-12-03 while planning T35, at `fe11b91` on `T35-usage-metering` (opened from
`T34-token-validation`). T34 left no reality notes for this task.

- `internal/model` already ships the usage plumbing from F03: `Usage`, `UsageRecord`,
  `UsageRecorder` with `NopRecorder`/`MemRecorder`, `PriceTable`/`WithCost`, and
  `config.PriceRow`. `Chain.record` calls `Recorder.Record` once per model call
  (`internal/model/chain.go:159-176`), so T35 supplies an implementation and does not touch the chain.
- `cmd/tributary/serve.go:123` passes `model.NopRecorder{}`; that is the single wiring point.
- `internal/store.Store` wraps a `*pgxpool.Pool` and builds `db.New(pool)` per call; there is no
  `Queries` field to extend.
- There is no `internal/usage` and no `internal/identity.Provider` yet (T34 shipped only the
  validator). There is no Management API client, so quota overrides cannot be read from the auth
  server in this task.
- Migrations stop at `00005_conversation_archive.sql`; the next file is `00006`.
- `internal/api/chat.go` checks identity at line 77, begins the turn at 85 and calls `startSSE` at 99,
  so the limiter belongs between identity and the turn.
- The local Compose DB is up and healthy, so the integration tests in this task can run here.
- `POST /v1/chat` returns 429 nowhere today; `internal/api` has no limit error shape, so T35 adds one.
