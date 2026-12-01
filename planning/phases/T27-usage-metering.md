# T27 — Usage metering

**Status**: Pending
**Feature**: F04
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T26
**Next**: T28
**Layer**: L4
**Behavior change**: yes
**Irreversible**: no — the `usage_events` / reservation migration is additive (new tables and indexes only). If planning finds any change to existing tables with live data, that step pauses (database.mdc inv. 7).

## Description

Path: metered, limited answer. Record every model call in a `usage_events` ledger and enforce limits before the call: per-user daily counts (default 20 quick, 1 research) and an instance monthly spending cap (default US$20) via atomic reservations, so concurrent requests cannot overshoot by more than one in-flight estimate. A breach returns HTTP 429 `limit_reached` or an SSE `error` event; retrieval-only endpoints keep working. Follows T26 because limits need the authenticated subject; precedes sign-in so the browser path in T28 is already metered.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |

## Requirements

- [ ] Goose migration (additive): `usage_events` — user subject, kind (`quick` | `research` | `utility` | `eval`), conversation/job id, provider, model, input/output/reasoning/cached tokens, estimated cost, status; indexes for daily per-user counts and month-to-date totals (F04 D6). Reservation storage (table or `status` on the ledger row) chosen during /task-1-plan.
- [ ] Cost from a configurable per-model price table in config; every model call (chat + utility steps, all providers in the chain) writes a row from the usage F03 D4 captures (F04 D6).
- [ ] Before each quick answer: check user's today count vs. limit and month-to-date spend + outstanding reservations + estimate vs. cap; reserve atomically; settle with actual cost after; release on failure (F04 D7, accounts.mdc inv. 5). Ledger write transactional with the request outcome (Quality bar).
- [ ] Breach → HTTP 429 `{code: "limit_reached", message, resets_at}` before streaming starts; SSE `error` `{code: "limit_reached", message}` (plus `resets_at`) if detected after the stream opened; never 500 (F04 D7, accounts.mdc inv. 6). `resets_at`: next UTC/configured-timezone midnight for daily, first of next month for cap (timezone chosen during /task-1-plan).
- [ ] Cap reached → model calls pause for everyone; retrieval-only endpoints (search, fetch, facets, MCP) unaffected (F04 Success).
- [ ] Defaults from config: `daily_quick: 20`, `daily_research: 1`, monthly cap US$20. Per-user overrides read through `identity.Provider` from `app_metadata.tributary` with a 5-minute cache (implementation of the read path; writes are T29) (F04 D5).
- [ ] `research` kind and daily research limit exposed as a check F05's job engine calls; enforcement on a research path lands with F05 (T32).
- [ ] Global cap value readable at runtime so T29 can change it without restart (storage chosen during /task-1-plan).
- [ ] Log/metric: limit decisions (`allowed` / `limit_reached` with which limit), settled cost per call; no message text.

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `internal/usage` (ledger, price table, limiter/reservations), `migrations/` + `queries/` (sqlc), `internal/store`, `internal/chat` (hook before generation, settle after), `internal/model` (usage per call), `internal/identity` (override read + cache), `internal/config`.
- Spokes: `accounts.mdc`, `database.mdc`, `harness.mdc` (SSE `error` event), `security.mdc`, `go.mdc` logging, `zeroauthy.mdc` (Management API read of `app_metadata`).
- Pitfall: `Concurrent requests overshoot the cap` — reserve atomically (single SQL statement or serialized transaction / advisory lock), not check-then-insert.
- Pitfall: provider fallback (F03 D3) makes several model calls per answer; each is metered; the daily count increments once per answer.
- Pitfall: Management API outage must not 500 a chat — fall back to cached or config defaults and log.
- Reference: `planning/intents/F04.md` (D5, D6, D7, Quality bar, Success), `planning/intents/F03.md` D4, D7.

## Execution plan (filled by /task-1-plan)

**Date:**
**Codebase snapshot:**
**Feature:** F04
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
- none (additive migration). Pause if any step alters or drops existing tables with live data.

### Out of scope
- …

### Execute model recommendation
- medium/small (default) | large — rationale: …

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
- [ ] Each commit subject is `F04 T27 Sn One sentence.`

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
