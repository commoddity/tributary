# T109 — Pre-route likely refusals and pin the job

**Status**: Done
**Feature**: F14
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T108
**Next**: T110
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a question the operator's trigger list marks as likely to be refused
starts on uncensored DeepSeek and pins the research job while the
question's terms remain. The scan reads the current question and, on a
research job, the stored job question. A clarification scans only its own
question. Matching is whole words and phrases, case-insensitive, exact
tokens only. The list is file-only, default empty, with no env channel.
An empty list leaves DeepSeek first.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-27 | created | — | Pending | stub from the confirmed F14 intent | |
| 2026-12-29 | planned | Pending | Planned | config list, whole-word matcher, pre-pin and route reason | |
| 2026-12-29 | started | Planned | InProgress | executing the plan | |
| 2026-12-29 | completed | InProgress | Done | `make verify-all` green; INDEX ✅ | |

## Requirements

- [x] Resolve the Open trigger-list ownership question, or land the empty
      default and record that the operator fills the list later.
- [x] Config key for the trigger list is file-only, default empty, no
      environment-variable channel. `make lint-channels` stays green.
- [x] Match whole words and phrases, case-insensitive. `labour` does not
      match `labor`. A phrase matches only as that phrase.
- [x] Scan the current question and, on a research job, the stored job
      question. A clarification scans only its own question. Do not scan
      retrieved passages.
- [x] A hit skips DeepSeek, starts on uncensored DeepSeek, and pins the
      job like a real refusal while the question's terms remain.
- [x] A signed-in trigger hit still requires the user's DeepSeek key.
- [x] Record route reason `trigger`, `refusal`, `pin` or `provider_error`
      on the usage row and the debug bundle. Additive migration with a
      down file; `make sqlc` output committed.
- [x] A false-positive pin stays for that job. There is no unpin control.
- [x] Tracked fixtures use neutral questions. Corpus trigger terms stay
      in the operator file outside the tree.
- [x] Tests: empty list, whole-word hit, phrase hit, case fold, follow-up
      job-question scan, clarification scan, pin, and route reason.

## Verification

- `make verify` green; integration tests cover the new usage column.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `yaml.mdc`, `database.mdc` and `private-material.mdc`.
- Next migration number is the next free number when this task starts.
- Status, suggestion and other utility calls use the same scan of the
  question text they already carry.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F14 T109 S1 Plan the trigger list and the pre-routed pin. | 8e2d955b |
| S2 | V0B F14 T109 S2 Match a trigger term as a whole word or phrase. | 314c822d |
| S3 | V0B F14 T109 S3 Read the trigger list from the config file. | 3932de30 |
| S4 | V0B F14 T109 S4 Pin a job whose question hits the trigger list. | 47aa7479 |
| S5 | V0B F14 T109 S5 Record the route reason on the usage row. | ef856b44 |
| S6 | V0B F14 T109 S6 Record close-out for the trigger list. | — |

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-29
**Codebase snapshot:** `67ee5c01` (T108 close-out), branch
`v0b-F14-T109-trigger-preroute`
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F14
**Task:** T109
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Goal: a question the operator's list marks as likely to be refused starts on the
uncensored hop instead of spending a refused DeepSeek call first.

The pin machinery already exists: `model.FallbackHold` with `Pin()` and
`SkipPrimary(req)`, which is true while `FallbackTermsRemain(question, text)`. A real
refusal already pins a job. This task adds the **pre-route**: a config list of terms
that pins before any call is made.

Key files:

| Path | Role |
| --- | --- |
| `backend/model/fallback_hold.go` | `FallbackHold`, `Pin`, `SkipPrimary`, `FallbackTermsRemain` |
| `backend/config/config.go` | the `research` key set and its parser |
| `backend/research/service.go` | where a job's hold is built (`fallbackHoldFor`) |
| `backend/research/engine.go` | `persistFallbackHold`, the job's `FallbackPinned` |
| `backend/api/research.go`, `backend/api/clarify.go` | where a question arrives |
| `backend/database/queries/usage.sql` | the ledger row |

Invariants:

- The list is file-only, default empty, no environment channel; `lint-channels` stays
  green.
- An empty list leaves DeepSeek first.
- A signed-in trigger hit still requires the user's DeepSeek key.
- No scan of retrieved passages.
- No paid call in tests.

### Binding choices

1. **The list is `research.trigger_terms`, a YAML list of strings.** Default empty.
   Matching is whole-token and case-insensitive: a term matches only when it appears as
   that token sequence bounded by non-word characters, so `labour` does not match
   `labourer` and a phrase matches only as that phrase. The matcher is
   `model.TriggerHit(terms []string, question string) bool`, unit-tested.
2. **A hit pins the job at creation**, through the same `FallbackHold` a real refusal
   uses. `fallbackHoldFor` seeds `Pinned: true` when the question hits, so no new
   plumbing is needed and the pin persists exactly as a refusal's does.
3. **The scan reads the current question and the stored job question.** A follow-up
   scans both; a clarification scans only its own question. Passages are never scanned.
4. **The route reason is additive and optional.** A migration adds
   `route_reason text NOT NULL DEFAULT ''` to `usage_events`, written as `trigger`,
   `refusal`, `pin` or `provider_error`. An empty value means no reroute, so existing
   rows and readers are unaffected.
5. **The operator fills the list.** The task ships an empty default and records that
   the terms are operator data outside the tree; a tracked fixture uses a neutral
   question.

### Steps

1. Read `fallback_hold.go`, `fallbackHoldFor` and the usage query.
   → verify: you can say where a pin is seeded and where it is persisted.
2. Failing test: `TriggerHit` matches a whole token, rejects a longer word containing
   it, folds case, and matches a phrase only as that phrase.
   → verify: fails because the function does not exist.
3. Implement `TriggerHit` and its tests. → verify: green.
4. Failing test: `research.trigger_terms` parses as a list and defaults empty; an
   unknown key is still refused; an environment variable for it is refused.
   → verify: fails on the unknown key today.
5. Add the config key and parser. → verify: `lint-channels` green and the config test
   passes.
6. Failing test: a job whose question hits the list is created with `FallbackPinned`
   true, and one that does not is not.
   → verify: fails before the seed.
7. Seed the pin in `fallbackHoldFor` from `TriggerHit`. → verify: green.
8. Migration + query: `route_reason` on `usage_events`, written from the hold.
   → verify: `make sqlc` clean and an integration test round-trips it.
9. `make verify` → verify: green.

### Tests to add

- `backend/model/trigger_test.go` — whole word, longer word, case fold, phrase,
  empty list.
- `backend/config/config_test.go` — the key parses, defaults empty, refuses an env var.
- `backend/research/` — a hitting question creates a pinned job; a follow-up scans
  both questions.
- `backend/database/store/` integration — `route_reason` round-trips.

### Commit subjects

1. `V0B F14 T109 S2 Match a trigger term as a whole word or phrase.`
2. `V0B F14 T109 S3 Read the trigger list from the config file.`
3. `V0B F14 T109 S4 Pin a job whose question hits the trigger list.`
4. `V0B F14 T109 S5 Record the route reason on the usage row.`

(`S1` is the planning commit.)

### Verify commands

- `make verify`
- `make test-integration`

### Risks / pitfalls

- `FallbackTermsRemain` gates `SkipPrimary`; a trigger hit must not make the pin expire
  before the first call, so the hold's `Question` must be the hitting question.
- `lint-channels` refuses an environment variable for a non-secret; the new key must
  have none.
- The migration is additive with a default, so no backfill is needed.

### Pause points

- none. No auth, secret or destructive change; the list ships empty.

### Out of scope

- The per-user pricing view (T110) and any unpin control.
- Filling the operator's list.

## Learnings

Nothing to capture beyond what is already encoded. Two facts are worth recording.

**The pin machinery already existed.** `FallbackHold` with `Pin()` and `SkipPrimary`
was built for a real refusal; a trigger hit only needed to seed `Pinned: true` at job
creation, so no new routing code was written. That is why this task is a config list,
a matcher and one seed rather than a second routing path.

**The trigger list ships empty.** The operator fills `research.trigger_terms`; no
corpus term appears in a tracked file. An empty list leaves DeepSeek first, which is
the behaviour before this task.

## Manual test

1. Add `research.trigger_terms: harbour` to a local config, then start a research job
   whose question contains "harbour".
   Success: `research_jobs.fallback_pinned` is true before the first model call.
2. Start a job whose question does not contain it.
   Success: `fallback_pinned` stays false.
3. Ask a follow-up on the pinned job whose own question omits the term.
   Success: the follow-up is pinned too, because it scans the parent question.
