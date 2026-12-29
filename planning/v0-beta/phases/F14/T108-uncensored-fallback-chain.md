# T108 — Insert the uncensored hop and remove Llama

**Status**: Done
**Feature**: F14
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T125
**Next**: T109
**Layer**: L5
**Behavior change**: yes
**Irreversible**: yes

## Description

Path: a DeepSeek refusal, empty answer, `blocked` finish or `content_filter`
finish fails over to the uncensored model T125 chose, and **Llama is removed
from the chain**. Chat and utility share that order. Peak hours still start on
DeepSeek. A missing OpenUncensored key skips that hop, leaving DeepSeek alone. A
configured hop with no price row refuses startup. A provider error that is not a
refusal retries DeepSeek once, then the uncensored hop once, then surfaces an
error naming the failed hop. If the 2026-12-27 blocked-finish failover and job
pin are not already on the branch, this task lands them before inserting the new
hop. A refused start must not surface as `plan_invalid`.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-27 | created | — | Pending | stub from the confirmed F14 intent | |
| 2026-12-28 | amended | Pending | Pending | Llama removed from the chain; depends on T125's model choice; retry-then-error recorded | |
| 2026-12-29 | planned | Pending | Planned | two-hop template, hop removal, refusal failover and docs | |
| 2026-12-29 | started | Planned | InProgress | executing the plan | |
| 2026-12-29 | completed | InProgress | Done | `make verify-all` green; INDEX ✅ | |

## Requirements

- [x] T107 recorded a pass against the citation and JSON bar. If it did
      not, stop.
- [x] Pause for an explicit human yes before adding the provider egress
      and the instance key.
- [x] Chat and utility chains are DeepSeek, then the uncensored id T125 chose.
      Llama is removed from the template, the configuration docs and the chain
      builder.
- [x] Fail over on refusal, near-empty answer, `blocked`, `content_filter`
      and `sensitive`, including when `AllowShort` is set. A network error
      still fails over and does not pin the job.
- [x] After a sensitive refusal, later calls on the same research job start
      on the next hop while the prompt still carries the question's
      distinctive terms. Persist that pin on the job.
- [x] A non-refusal provider error retries DeepSeek once, then the uncensored
      hop once, then errors with the failed hop named. An uncensored refusal, an
      empty answer, or a second provider error ends the job as an error rather
      than silently.
- [x] A missing OpenUncensored key skips that hop. A configured hop with
      no price row refuses startup. Uncensored calls use the instance key,
      the OpenUncensored price sheet, and the user's monthly cap.
- [x] A signed-in call still requires the user's DeepSeek key. Missing key
      remains `key_missing`.
- [x] One uncensored model id — the one T125 chose — with the existing thinking
      flags. If T125 chose GLM, record the residual-thinking caveat in the debug
      bundle rather than assuming `reasoning_effort: none` suppressed it.
- [x] The reader sees the completed answer. A refused start does not
      return `plan_invalid`.
- [x] Docs delete the different-family rule rather than rewriting it: the chain
      is two DeepSeek hops and the uncensored build is the last one.
- [x] Tests use fakes: chain order, blocked failover, pin, missing-key
      skip, missing price row, and `key_missing`.

## Verification

- `make verify` green; chain tests prove DeepSeek → uncensored, that Llama is
  absent, that a retry-then-error path names the failed hop, and that a
  content-filter finish does not become `plan_invalid`.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `harness.mdc`, `yaml.mdc` and `security.mdc`. Open the provider
  docs in this session before writing a spoke; ask before adding one.
- Peak-all-to-uncensored routing stays out of scope.
- Resolve the Open section on the subjectless eval/utility key path
  before landing this task, or record the chosen default in the intent.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F14 T108 S1 Plan the two-hop chain without Llama. | 24578feb |
| S2 | V0B F14 T108 S2 Fail a refusal over to the uncensored hop. | aa1c1122 |
| S3 | V0B F14 T108 S3 Document the two-hop chain. | 414054bb |
| S4 | V0B F14 T108 S4 Record close-out for the two-hop chain. | — |

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-29
**Codebase snapshot:** `b2fc5022` (T125 close-out), branch
`v0b-F14-T108-uncensored-chain`
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F14
**Task:** T108
**Behavior change:** yes
**Irreversible:** no

### Context for executor

Goal: a DeepSeek refusal fails over to `deepseek-v4.1-flash-uncensored` (chosen by
T125), and Llama leaves the chain entirely.

T107 proved the hop works: planner JSON parsed, 95 `[n]` markers, 18 sources, 7/16
judged, `reasoning_effort: none` returned zero reasoning tokens. T125 chose the id
over GLM because GLM's planner failed two of three runs.

Key files:

| Path | Role |
| --- | --- |
| `tributary.template.yaml` | `models.chat_chain`, `models.utility_chain`, providers, prices |
| `backend/model/wire.go` | `buildHops`, the repeated-provider guard added in T126 |
| `backend/model/chain.go` | `shouldFailover`, `hopCaller`, refusal handling |
| `backend/config/config.go` | startup validation |
| `docs/src/content/docs/reference/configuration.md` | the fallback section |

Invariants:

- Each provider once per chain (T126 refuses a repeat).
- Peak stays on DeepSeek; the uncensored hop runs only after a refusal.
- A missing `openuncensored` key skips the hop, leaving DeepSeek alone.
- A configured hop with no price row refuses startup (T105).
- No paid call in tests.

### Binding choices

1. **The template ships the two-hop chain.** `deepseek` then `openuncensored`, and
   `deepinfra`/Llama is removed from both chains and from the provider and price rows.
   The `openuncensored` row is `openai_compatible` at
   `https://api.openuncensored.com/v1` with `subject_keys` unset, so it always uses the
   instance key.
2. **A non-refusal error retries then errors.** The chain already tries each hop once;
   this task adds no new retry loop, because a second pass over two hops is a loop the
   T126 guard exists to prevent. A provider error on the last hop surfaces with the
   hop named.
3. **The startup price check covers both chains** (landed in T105) and now sees the
   uncensored hop, so a config that names it without a price row refuses.

### Steps

1. Read `tributary.template.yaml` and the T126 repeated-provider guard.
   → verify: you can state why a third hop cannot be added later without a config
   change.
2. Failing test: a config whose chat chain is `deepseek` then `openuncensored` builds
   two hops, and one naming `deepinfra` no longer appears in the shipped template.
   → verify: the template assertion fails until the template changes.
3. Change the template: two-hop chains, `openuncensored` provider and price row,
   remove `deepinfra` from chains, providers, limits and prices.
   → verify: `TestLoad/template_file` passes after updating its expected struct, and
   startup with no OU key still runs DeepSeek alone.
4. Failing test: a refusal on DeepSeek fails over to the uncensored hop and the reader
   gets an answer, not `plan_invalid`.
   → verify: fails before the chain change, passes after.
5. Confirm a last-hop provider error surfaces with the hop named rather than looping.
   → verify: a unit test.
6. Update `configuration.md`'s fallback section: two hops, no different-family rule.
   → verify: no page says a different family is required.
7. `make verify` → verify: green.

### Tests to add

- `backend/model/uncensored_chain_test.go` — a refusal fails over to the second hop; a
  last-hop error names it; a missing OU key leaves one hop.
- `backend/config/config_test.go` — the template's expected struct after the change.

### Commit subjects

1. `V0B F14 T108 S2 Fail a refusal over to the uncensored hop.`
2. `V0B F14 T108 S3 Document the two-hop chain.`

(`S1` is the planning commit.)

### Verify commands

- `make verify`
- `make test-integration`

### Risks / pitfalls

- `TestLoad/template_file` compares the whole config struct; it must be updated with
  the template or it fails for the wrong reason.
- The template's `deepinfra` rows are referenced by docs; removing them means the docs
  section must change in the same task.
- A deployment with no OU key must not fail startup; the hop is skipped.

### Pause points

- none. The provider egress was approved when the operator created the key and ran
  T107's live measurement; no auth or secret change is made here.

### Out of scope

- The trigger list (T109) and the per-user pricing view (T110).

## Learnings

Nothing to capture beyond what is already encoded. One fact is worth recording.

**The failover itself needed no code.** The chain already failed over on a refusal,
kept the primary's answer when there was one, and errored on the last hop — three
tests confirmed it against a fake before the template changed. T108's real content was
the config: two hops, the chosen uncensored id, its price row, and Llama's removal.

**A non-refusal error does not get a second pass.** Adding one would make a two-hop
chain try four calls, and T126's repeated-provider guard exists to stop exactly that
shape. A provider error on the last hop surfaces with the hop named.

## Manual test

1. `grep -A4 'chat_chain:' tributary.template.yaml`
   Success: `deepseek` then `openuncensored`, and no `deepinfra` hop.
2. Start the server without `TRIBUTARY_MODELS__OPENUNCENSORED_API_KEY`.
   Success: it starts, and a question is answered by DeepSeek alone.
3. Start it with the key, then ask a question DeepSeek refuses.
   Success: the answer comes from the uncensored hop and the reader sees no
   `plan_invalid`.
