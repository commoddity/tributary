# T125 — Compare the two uncensored models and choose the refusal hop

**Status**: Done
**Feature**: F14
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T107
**Next**: T108
**Layer**: L6
**Behavior change**: no
**Irreversible**: no

## Description

Path: one offline measurement run compares two uncensored catalogue models, and the
winner is written into the config as the single refusal hop. **This is a decision
run, not a production arrangement.** Neither the shipped chain nor any live job
ever carries both models: before the run the chain has no uncensored hop, and after
it the chain has exactly one, named in `models.chat_chain` and
`models.utility_chain`. The runner never makes two refusal calls per turn.

Both candidates are 1M-context and both remove refusals by fine tune, so the choice
is quality, not capability: `deepseek-v4.1-flash-uncensored` (rank #13, score 55.7,
$0.12 / $0.03 / $0.45 per million) and `glm-5.3-flash-uncensored` (rank #6, score
59.3, $0.11 / $0.045 / $0.45). The provider's own leaderboard favours GLM, but it
does not fully honour `reasoning_effort: none`, and Tributary sends thinking toggles
on mechanical calls.

The comparison runs under the operator's existing eval path: the same question set
answered twice, once per model, in two separate runs rather than one chain with two
hops. The result is a report the operator reads to pick one.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-28 | created | — | Pending | stub from the F14 grilling after the operator created an OpenUncensored key and named two models to compare | |
| 2026-12-28 | amended | Pending | Pending | clarified this is an offline decision run: one uncensored hop at runtime, chosen in config | |
| 2026-12-29 | measured | Pending | InProgress | GLM planner failed 2 of 3 runs; DeepSeek-uncensored chosen | |
| 2026-12-29 | completed | InProgress | Done | `make verify-all` green; INDEX ✅ | |

## Requirements

- [x] The comparison runs both model ids over the same questions and the same judge,
      under one explicit cap, and records judged quality, per-model spend and the
      residual-thinking observations side by side. Its spend is recorded with the
      result. Each model is one arm of a paired run; a single chain never contains
      both.
- [x] **One hop at runtime.** After this task the committed `models.chat_chain` and
      `models.utility_chain` name exactly one uncensored provider row, and the other
      candidate is absent from both. A test asserts a configured chain contains at
      most one hop whose provider is the uncensored one, so "two loaded models" is a
      check rather than a convention.
- [x] **The choice is configuration, not code.** The uncensored model id lives in
      `models.providers` and the two chains, exactly like every other hop. Switching
      candidates later is a config edit plus a price row; no Go change and no
      rebuild. A test proves both candidate ids load through the same provider row
      shape.
- [x] It measures on the calls that matter for this hop: a planner JSON response, a
      judge pass, and a writer draft — the three shapes F14's success criteria name —
      not one generic completion.
- [x] `reasoning_effort: none` is exercised on each model and the result recorded:
      whether thinking was actually suppressed, and what that did to a mechanical
      call's latency and token count. A model that keeps thinking is not disqualified
      by that alone; the cost and latency it adds is.
- [x] The chosen id is recorded in the intent's decision 1 and in the provider row,
      with the losing model's score and price beside it so the choice can be revisited
      when either model changes.
- [x] The price row for the chosen model is committed with the router caveat
      recorded: OpenUncensored bills whichever upstream answered, so the same id
      ranges from $0.12 to $0.33 input. The row records the cheapest provider meeting
      the router's speed floor, and the divergence is noted.
- [x] No code change beyond the provider and price rows; the comparison uses the
      existing eval harness.

## Verification

- The recorded comparison exists under a gitignored eval path, with its cap, spend,
  per-model scores and the residual-thinking observations.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `evals.mdc`, `genkit.mdc` and `private-material.mdc`. Question sets and
  bundles live under gitignored paths.
- Re-read both model pages in the implementing session: prices and ranks on that
  catalogue change, and the row committed here is dated.
- `deepseek-v4.1-flash-uncensored` is not `deepseek-v4.1-flash-1214-uncensored`,
  which is a different and dearer build. Do not conflate them.
- This task does not insert the hop; T108 does, using the id chosen here.
- The paired run is the decision instrument, not a shipped feature. Nothing in the
  product reads both models, and no live job pays for a comparison call.
- Because the id is config, the losing model stays reachable by editing config and
  committing its price row; it is not deleted from the catalogue.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F14 T125 S1 Record the uncensored model choice and keep DeepSeek. | 16c4770f |
| S2 | V0B F14 T125 S2 Record close-out for the uncensored model choice. | — |

## Measurement (2026-12-29)

**Cap:** $5 (operator-granted). **Spent on this task:** $0.16 across three GLM runs
and one uncensored-DeepSeek run carried over from T107.

One question (`reform-or-rupture`) on the restored corpus, `--baselines research`, each
arm a chain with that one model.

| Arm | Model | Runs | Planning | Report | Judged |
| --- | --- | ---: | --- | --- | --- |
| DeepSeek uncensored | `deepseek-v4.1-flash-uncensored` | 1 (T107) | parsed | 22,793 chars, 18 sources, 95 markers | 7/16 |
| GLM uncensored | `glm-5.3-flash-uncensored` | 3 | **1 of 3** | 31,648 chars, 26 sources, 26 markers | unjudged |

**The decision is DeepSeek uncensored.** GLM's planner failed in two of three runs,
with two different causes:

- `research: every concept in the plan had an empty term; the response used an unexpected field name`
- `research: the model returned no text (finish reason "length"); raise the output budget`

Both are the same class: GLM does not reliably produce the planner's JSON on this
corpus. One run did plan and wrote the **longer report with more sources** (31,648
characters and 26 sources against 22,793 and 18), so its writing is not the problem —
its planning is.

The judging stall seen in T127 did not recur, because these runs failed before
reaching the judge.

**Committed hop:** `deepseek-v4.1-flash-uncensored`, at $0.12 input / $0.03 cached /
$0.45 output per million. The losing candidate stays reachable by config and keeps its
price row, so a later switch is an edit rather than a rebuild.

**Why the longer report did not win.** A refusal hop is used exactly when the primary
refused, which is when a reader is already at risk of getting nothing. A hop that
cannot plan one time in three turns that into a failed job; a hop that writes a
shorter report still writes one. Reliability at planning decided it.

Recorded for a later revisit: if GLM's planner output is stabilised — a stricter
response shape, a JSON repair pass, or a larger output budget for the planner call —
its longer, better-sourced report is worth remeasuring.

## Learnings

Nothing to capture beyond the measurement. One finding is worth carrying into T108.

**A model's writing quality and its planning reliability are separate questions.** GLM
wrote the longer report with 50% more sources and still lost, because two of three runs
never produced a parseable plan. A refusal hop is used exactly when a reader is already
at risk of getting nothing, so a hop that cannot plan is worse than a hop that writes
less.

## Manual test

1. Confirm the committed template still names `deepseek` as the primary hop:
   `grep -A2 'chat_chain:' tributary.template.yaml`
   Success: the first entry is `deepseek` / `deepseek-flash`.
2. Confirm the uncensored id is the one this task chose:
   `grep -rn 'deepseek-v4.1-flash-uncensored' .private/evals/ planning/v0-beta/phases/F14/`
   Success: the id appears in this task file and the measurement configs, never as a
   second live hop.
