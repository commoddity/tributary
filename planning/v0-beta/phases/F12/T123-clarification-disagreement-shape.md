# T123 — Settle the disagreement shape in the clarify prompt and docs

**Status**: Planned
**Feature**: F12
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T122
**Next**: T124
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a clarification states a disagreement one way, chosen by T122's measurement,
and the clarify prompt, the citation docs and whichever surface draws the pair all
follow it. Today decision 10 asks for `Disagreement A:` / `Disagreement B:` closing
lines so the client can draw the report's pair component, while the 2026-12-27
gap-surface grilling chose to hide those lines and keep the same facts in the answer
body as ordinary sentences. That conflict is F12 Open item 2, and it is settled here.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-28 | created | — | Pending | stub from F12 Open item 2, folded in by the F12 grilling; decision 10 rewritten by whichever shape is chosen | |
| 2026-12-31 | planned | Pending | Planned | T122 measured 24/28 for the section arm against 13/28 for the body arm; this task lands the budget, the unit and the body disagreement shape | agent |

## Requirements

- [ ] The chosen shape is recorded by rewriting F12's decision 10 in the intent, so
      the intent and the code agree rather than the intent describing the loser.
- [ ] The clarify prompt matches the chosen shape and its version is bumped. A prompt
      change needs the clarification eval under an explicit cost cap; T122's run is
      that eval and its result is cited rather than a new claim being made.
- [ ] If the closing lines go, the same facts appear in the answer body as ordinary
      sentences, and the report's pair component is not drawn for a clarification. If
      they stay, the client pairs them into the report's `contradictions` shape and
      the existing pair rules apply unchanged: a side with no citation, or two sides
      resting on the same passages or the same work, stays prose.
- [ ] The server-appended reduced-passage `Limit:` line stays visible until a follow-up
      reads every cited passage; once it does, this task states whether any remainder
      still needs a visible warning and where that statement lives.
- [ ] The citation docs describe what a reader actually sees, and a prompt test pins
      the chosen shape.
- [ ] Trace/debug records the prompt version, so a later run can be attributed to the
      settled shape.

## Verification

- `make verify` green; prompt test pins the shape; docs updated.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `harness.mdc` and `docs.mdc`. The gap-surface pull request did not change the
  clarify prompt; this task is where it changes.
- The `Limit:` line is server-appended and never model-generated; keep that property
  whichever shape wins.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-31
**Codebase snapshot:** T122 complete on this branch (`cbbff84a`)
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F12
**Task:** T123
**Behavior change:** yes
**Irreversible:** no

### Context for executor

T122 measured the two clarification arms and settled the open question with numbers:
supplying each citation as an isolated chunk body scored **13/28 (46%)**, and
expanding the parent section at 64,000 tokens scored **24/28 (86%)**, for $0.0193
more. The failures in the body arm cluster on sourcing — faithfulness, citation
precision and attribution — because a fragment read without its argument is
attributed to the wrong work.

So this task has **two** decisions to land, not one:

1. **The passage unit and budget change.** `chat.context_budget_tokens` moves from
   16,000 to 64,000, and a report follow-up supplies the parent section rather than
   the chunk body. T122's numbers are the evidence; this task writes them into the
   config default, the docs and the code path.
2. **The disagreement shape.** The prompt currently asks for `Disagreement A:` /
   `Disagreement B:` closing lines. Decision 10 says the client pairs them into the
   report's `contradictions` component. The 2026-12-27 grilling chose to stop showing
   those lines and keep the facts as ordinary sentences in the body.

**Decision 10 is rewritten to the body shape, and the closing lines go.** The reason
is in the reader's experience, not the measurement: the `Limit:` line is the only
closing line that carries information the body cannot (what was left out, which the
model must not have to state). A disagreement is content, and content belongs in the
argument where it is read in context. T122's run also shows the model reliably writes
disagreements as prose when the passages support them, so the closing-line apparatus
was buying a component render, not accuracy.

Key files: `backend/prompts/clarify_answer.prompt`,
`backend/clarify/prompt_test.go`, `frontend/src/lib/research-notes.ts`,
`frontend/src/lib/research-notes.test.ts`, `tributary.template.yaml`,
`backend/config/config.go`, `docs/src/content/docs/reference/configuration.md`,
`docs/src/content/docs/concepts/citations.md`, `planning/v0-beta/intents/F12.md`.

Invariants: the `Limit:` line stays server-appended and never model-generated. Chunk
id citations, locators and grounding stay unchanged. A prompt change cites T122's
measured run rather than making a new claim.

### Steps

1. **Config default first.** Change `chat.context_budget_tokens` from `16000` to
   `64000` in `backend/config/config.go` (the default map) and in
   `tributary.template.yaml`. The existing range check already permits 64,000.
   → verify: `TestExampleYAML` and the config default tests pass with the new value.

2. **Unit change in the code path.** In `backend/clarify/retrieve.go`, `Gather` stops
   preferring the chunk body for a report follow-up: it supplies the expanded parent
   section, which is what `ForceUnit: SelectionUnitSection` already does. Make that
   the default for `ScopeReport` and keep `ForceUnit` as the override that selects the
   body arm for a measurement.
   → verify: `TestClarifySuppliesCitedChunksWithinBudget` is replaced or inverted so
   the default supplies sections, and the arm test still proves the body arm is
   selectable.

3. **Prompt: closing lines out, body sentences in.** In
   `backend/prompts/clarify_answer.prompt`, replace the `Disagreement A:` /
   `Disagreement B:` / `Disagreement:` instruction with a requirement that a
   disagreement be stated in the answer body as ordinary sentences, each side cited,
   keeping the existing pair rules (different passages, different works, no
   self-contradiction). Keep the `Limit:` instruction exactly as it is. Bump
   `version: v20` to `v21`.
   → verify: `backend/clarify/prompt_test.go` gains a test that the rendered prompt
   states the body shape and no longer contains `Disagreement A:`.

4. **Frontend: stop expecting the closing lines.** In
   `frontend/src/lib/research-notes.ts`, `splitResearchNotes` should recognise only
   the `Limit:` line. A clarification answer no longer carries `Disagreement` lines,
   and a stray one must not be rendered as a component. Update
   `research-notes.test.ts` accordingly.
   → verify: the frontend test asserts a `Disagreement:` line is left in the body
   rather than split out, and `Limit:` still splits.

5. **Docs.** `docs/src/content/docs/concepts/citations.md` and
   `docs/src/content/docs/reference/configuration.md` state the new default and what a
   reader sees: a follow-up supplies each cited work's surrounding section, and a
   disagreement appears as prose in the answer, not as a closing component.
   → verify: no page still states 16,000 as the default or describes the closing lines.

6. **Rewrite decision 10** in `planning/v0-beta/intents/F12.md` to the body shape,
   citing T122's measurement for the unit and budget change, and record that the
   `Limit:` line is the only closing line retained.
   → verify: the intent states the settled shape and does not describe the loser.

### Tests to add

- `backend/clarify/prompt_test.go`: the rendered clarify prompt requires a body
  disagreement and contains no `Disagreement A:` label.
- `frontend/src/lib/research-notes.test.ts`: `Limit:` splits; a `Disagreement:` line
  stays in the body.
- `backend/clarify/retrieve_test.go`: the report-scope default supplies sections;
  `ForceUnit: SelectionUnitChunk` still selects the body arm.

### Commit subjects

1. `V0B F12 T123 S1 Record the disagreement-shape plan.`
2. `V0B F12 T123 S2 Raise the clarification budget and supply parent sections.`
3. `V0B F12 T123 S3 State a disagreement in the answer body and drop the closing lines.`
4. `V0B F12 T123 S4 Stop splitting disagreement lines from a clarification answer.`
5. `V0B F12 T123 S5 Record close-out for the disagreement shape.`

### Verify commands

- `make verify`
- `make verify-all` before the pull request (Docker required)

### Risks / pitfalls

- The budget change and the unit change interact: a 64,000 budget with chunk bodies
  would also have scored better than 16,000 with bodies, and this task does not claim
  otherwise. State the measured comparison as the two arms actually were, and do not
  attribute the whole gain to the unit alone.
- 64,000 tokens is a larger prompt. Confirm the configured model still accepts it and
  that the usage estimate does not trip the monthly cap unexpectedly on a long report.
- Removing the closing lines is a visible product change. The pair component stops
  appearing for clarifications; a report still draws its own contradictions. Say this
  plainly in the docs so it does not read as a regression.
- Do not remove `Limit:`. It is the one line the body cannot replace.

### Pause points

- none

### Out of scope

- Re-running the measurement with a second repetition (T122 recorded the caveat).
- Changing the report's own contradiction component or its pair rules.
- Any vocabulary work.
