# T64 — Apply a per-call reasoning-effort and temperature policy

**Status**: ✅
**Feature**: F05
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T30
**Next**: T68
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the research flow spends reasoning tokens on mechanical extraction calls that
do not benefit from deep thinking, and its writer can exhaust its output budget on
reasoning before emitting the report JSON. The assistant applies a per-call
reasoning-effort and temperature policy — one call site at a time, measured against a
baseline on the same eval questions — and fixes the writer's budget starvation
independently of any quality change, recording each call's policy where the debug
bundle exposes it.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-20 | created | — | Pending | stub from F05 intent decision 16 (Phase 3 eval audit) | |
| 2026-12-20 | started | Pending | InProgress | execution starting on current branch after T63 | |
| 2026-12-20 | completed | InProgress | ✅ | 2 slices committed; `make verify` green | |
| 2026-12-21 | updated | ✅ | ✅ | planner NoThinking shipped (S4), confirmation results recorded (S5), thinking-toggle intent recorded (S6) | |

## Requirements

- [ ] Baseline first: per-operation reasoning/output/input token usage and wall time
      from `research_trace`/`usage_events` on the four-method eval set (no paid call
      beyond the existing confirmed cap and human yes).
- [ ] Fix the research writer's budget starvation without changing its reasoning
      policy: when `writeTokens` is already at the 32k `max_tokens` ceiling and the
      answer stops at `length`, retry with `ReasoningEffortLow` (or raise the
      effective output budget only if the provider allows), and never skip the retry
      because the doubled value is still at the cap.
- [ ] Apply `NoThinking: true` to the mechanical/extractive calls: sub-question query
      rewrite, harvest shortlist, and simple-retrieval judge. Verify parse-error
      rates, empty/truncated shortlists and all 16 rubric dimensions do not regress.
- [ ] Apply `ReasoningEffortLow` (and later test `NoThinking`) to the reviewer and the
      simple-retrieval writer after the extractive calls are proven neutral-positive.
- [ ] When a call is switched to `NoThinking`, test temperature `0–0.2` as a separate
      round; do not change temperature on thinking-enabled calls (it is ignored by the
      provider and cannot be measured).
- [ ] Keep thinking enabled on the research writer, draft repair, planner, and eval
      judges/reading calls; a judge change must never share a round with a writer
      change (judge-agreement tooling validates it first).
- [ ] Record each call's reasoning/token policy in the debug bundle so an eval round
      is attributable to a specific policy rather than guessed from prompts.
- [ ] Default policy keeps thinking on everywhere; each policy change is one variable
      per eval round on the same four questions, with a test pinning the request fields
      (`NoThinking`, `ReasoningEffort`, `Temperature`) at each changed call site.
- [ ] `make verify` green; no test/lint/CI calls a paid API.

## Verification

- `go -C backend test ./model/ ./research/` and `make verify` green.
- Eval rounds recorded with before/after per-kind token usage and rubric scores on
  the same four questions under the confirmed cost cap.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- DeepSeek facts (fetched 2026-12-20, `https://api-docs.deepseek.com/guides/thinking_mode/`):
  thinking is on by default at effort `high`; `reasoning_effort` maps `minimal`/`low`
  to `low` and `medium`/`high`/`xhigh` to `high`; `temperature`, `presence_penalty`
  and `frequency_penalty` are ignored while thinking is on; `NoThinking: true`
  (`thinking: {"type": "disabled"}`) is the only lever and the only state where
  temperature acts.
- Existing levers already exist on `model.GenerateRequest` (`ReasoningEffort`,
  `NoThinking`, `Temperature`); `deepseekConfig` in `backend/model/genkit.go` already
  forwards all three. The change is per-call policy at the call sites named in the
  requirements, not new model-layer work.
- Call-site inventory (file:line captured 2026-12-20 before the policy changes):
  plan draft `planner.go`, plan revise `planner.go`, plan relations `relations.go`,
  sub-question rewrite `subquestion_edit.go`, harvest shortlist/read `harvest.go`,
  research writer/draft repair/reviewer `write.go`, simple-retrieval judge/writer
  `simple.go`, clarify `clarify/engine.go`, suggestions `suggestions.go` (already
  `NoThinking: true` + `0.9`).
- The writer failure mode: reasoning tokens count against `MaxTokens`; a large
  build-a-timeline prompt pegged `writeTokens` at 32k, reasoning consumed 28,969–31,900
  tokens, and the JSON report truncated (`report json: unexpected end of JSON input`),
  with the retry skipped because `writeTokens(...) * 2` also clamped to 32k.
- Do not touch eval judges/reading/claims/controls without judge-agreement checks;
  they move the measuring instrument.
  Exact questions and run details for paid re-runs stay under the gitignored eval output.

## Commits

| S | Subject | SHA |
| --- | --- | --- |
| 1 | `V0B F05 T64 S1 Apply the extractive call policy to rewrite, shortlist and judge.` | `5c387750` |
| 2 | `V0B F05 T64 S2 Record the per-call reasoning policy in the debug bundle.` | `99f6f655` |
| 3 | `V0B F05 T64 S3 Record the reasoning policy close-out.` | `892f4431` |
| 4 | `V0B F05 T64 S4 Turn thinking off for the planner calls.` | `455a9c53` |
| 5 | `V0B F05 T64 S5 Record the planner thinking-off confirmation results.` | `a56e7dd0` |
| 6 | `V0B F05 T64 S6 Record the thinking toggles and A/B testing intent.` | `dc3c20c0` |

## Completion notes

- Applied `NoThinking: true` + `Temperature: 0` to the three extractive call sites: query rewrite (`subquestion_edit.go`), harvest shortlist (`harvest.go`, including its retry), and simple-retrieval judge (`simple.go`).
- Simple-retrieval writer now uses `ReasoningEffortLow` + `Temperature: 0`; the reviewer already used `ReasoningEffortLow`.
- The research writer budget fix (P3-2) landed in T63 S6: a `length` stop at the 32k ceiling retries with `ReasoningEffortLow`.
- `DefaultPolicies()` in `debug.go` records each call's `ReasoningEffort`/`NoThinking`/`Temperature` under `knobs.policies` in both the conversation and job debug bundles.
- Tests pin the request fields: `backend/research/llm_policy_test.go` and `backend/research/harvest_salvage_test.go`.
- Paid eval rounds ran under the confirmed caps (results recorded in `planning/v0-beta/learnings/F05.md` §5, §5a, §5b and the run artifacts index): planner `NoThinking` scored 16/16 on the single-question trial and was neutral-to-better on the 3-question confirmation (0 planner reasoning tokens vs 34,812), so planner thinking stays off. The reviewer-only no-thinking trial was exploratory and reverted; the writer + reviewer thinking-off A/B run (T68, off-peak) scored 38/48 (79%) vs 46/48 (96%) with thinking on, so thinking stays on for both.
- Writer/reviewer thinking toggles (`research.writer_thinking`, `research.reviewer_thinking`) are implemented and tested in T68 (commits `cbb52fe2`, `0306214d`, `28ebaf92`, `e6738d40`), with config docs and debug-bundle policy attribution updated.
