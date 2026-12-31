# T123 — Settle the disagreement shape in the clarify prompt and docs

**Status**: Done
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
| 2026-12-31 | completed | InProgress | Done | body disagreement shape; prompt v21; frontend stops splitting the line; docs state the measured defaults | agent |
| 2026-12-31 | started | Planned | InProgress | T122 measured 24/28 for the section arm against 13/28 for the body arm; this task lands the budget, the unit and the body disagreement shape | agent |

## Requirements

- [x] The chosen shape is recorded by rewriting F12's decision 10 in the intent, so
      the intent and the code agree rather than the intent describing the loser.
- [x] The clarify prompt matches the chosen shape and its version is bumped. A prompt
      change needs the clarification eval under an explicit cost cap; T122's run is
      that eval and its result is cited rather than a new claim being made.
- [x] If the closing lines go, the same facts appear in the answer body as ordinary
      sentences, and the report's pair component is not drawn for a clarification. If
      they stay, the client pairs them into the report's `contradictions` shape and
      the existing pair rules apply unchanged: a side with no citation, or two sides
      resting on the same passages or the same work, stays prose.
- [x] The server-appended reduced-passage `Limit:` line stays visible until a follow-up
      reads every cited passage; once it does, this task states whether any remainder
      still needs a visible warning and where that statement lives.
- [x] The citation docs describe what a reader actually sees, and a prompt test pins
      the chosen shape.
- [x] Trace/debug records the prompt version, so a later run can be attributed to the
      settled shape.

## Verification

- `make verify` green; prompt test pins the shape; docs updated.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `harness.mdc` and `docs.mdc`. The gap-surface pull request did not change the
  clarify prompt; this task is where it changes.
- The `Limit:` line is server-appended and never model-generated; keep that property
  whichever shape wins.

## Commits

| S | Subject | SHA |
| --- | --- | --- |
| 1 | Record the disagreement-shape plan. | f0b6fb2b |
| 2 | State the measured clarification defaults in the docs. | 99693b3f |
| 3 | State a disagreement in the answer body and drop the closing lines. | 86bd3efd |
| 4 | Stop splitting disagreement lines from a clarification answer. | 4de73a45 |
| 5 | Record close-out for the disagreement shape. | — |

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

1. **The passage unit and budget change.** `chat.context_budget_tokens` is 200,000 and
   a report follow-up supplies the parent section rather than the chunk body — both
   already landed on this branch with the measurement. This task writes them into the
   docs, which still state 16,000 and describe the chunk-body default.
2. **The disagreement shape.** The prompt currently asks for `Disagreement A:` /
   `Disagreement B:` closing lines. Decision 10 says the client pairs them into the
   report's `contradictions` component. The 2026-12-27 grilling chose to stop showing
   those lines and keep the facts as ordinary sentences in the body.

**Revised 2026-12-31 after the second measurement.** The numbers below come from the
second run (independent DeepSeek judge, four questions whose gold works all resolve,
`200000`/`20`/`8`): chapter alone scored **20/21 (95%)** and chapter±1 **14/21 (67%)**.
The first run's 46%-vs-86% figure is superseded: it mixed two scorers and its default
was a chunk body. The measured unit is the **parent section**, and the budget is
**200,000**, because at 64,000 nothing was omitted and the candidate pool was the real
cap. Two citation defects (orphaned punctuation after a dropped marker, vague-subject
false positives) are already fixed on this branch and are recorded rather than redone.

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

1. **Config and unit are already landed.** `backend/config/config.go` defaults
   `chat.context_budget_tokens` to 16,000 and the template sets 200,000;
   `backend/clarify/retrieve.go` now supplies the parent section unless
   `ForceUnit: SelectionUnitChunk` is set. Confirm both and change nothing.
   → verify: `TestARecordFollowUpReadsTheParentSectionByDefault` passes and the
   template states 200,000.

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

4. **Docs.** `docs/src/content/docs/concepts/citations.md` and
   `docs/src/content/docs/reference/configuration.md` state the shipped defaults and
   what a reader sees: a follow-up supplies each cited work's surrounding section, and
   a disagreement appears as prose in the answer, not as a closing component. The
   configuration page still says 16,000 and describes the chunk-body default, and its
   range sentence must say the default is 200,000.
   → verify: no page states 16,000 as the default, describes the chunk-body default, or
   describes the closing lines.

5. **Rewrite decision 10** in `planning/v0-beta/intents/F12.md` to the body shape,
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

## Learnings

- **The measurement changed what this task was.** The plan was written for "section at
  64k, disagreement lines maybe stay." The second run said section at 200k, and it also
  showed the closing-line apparatus bought a component render rather than accuracy. The
  plan was revised before implementation, which is cheaper than revising after.
- **Removing a closing line means removing its consumer.** Dropping the prompt
  instruction left `readDisagreementPairs`, `ContradictionPairs` in `CitedAnswer`, and
  six tests asserting a pair that could no longer be produced. A prompt change is not
  done until the surface that read its output is gone too.
- **`Limit:` is the exception, and the reason is structural.** It states what the answer
  did not read. That is the one thing the body cannot say without making a claim about
  the source, which is exactly the error the line prevents.
- **A docs page can state the opposite of the shipped default.** `configuration.md`
  said 16,000 and described chunk bodies after the code had moved to 200,000 and parent
  sections. The page that states a default is part of the change that moves it.

## Verification

- `make verify` green (golangci-lint, `go test ./...`, web lint, typecheck, tests and
  build, boundary, comment, subject and e2e static checks, private-term and
  fixture-term scans).
- New tests: `TestTheShippedClarifyPromptStatesADisagreementInTheBody` (the shipped
  prompt has no `Disagreement A:` label, says the disagreement goes in the body, and
  keeps `Limit:`); `TestAnswerPrompt_statesADisagreementInTheBody` (same, from the
  prompt-package side); the frontend `leaves a disagreement in the body rather than
  lifting it into a note`.
- Definition of done applied: acceptance criteria checked, behaviour covered by tests,
  no debug output or secrets, no route change so `backend/openapi.yaml` is unchanged,
  and three docs pages updated to the shipped defaults.
- Security: reviewed — no untrusted input, auth or secret handling touched.
- Observability: nothing to observe — this task changes a prompt, a docs page and a
  presentation helper; the prompt version travels in the trace already.
- Dialectic: Mode A had a trigger (a docs page and a component both contradicted the
  shipped behaviour, and neither error was visible from a failing test). Mode B
  recorded no new map entry beyond what `harness.mdc` already carries.

## Manual test

1. Confirm the prompt states the body shape:

   ```bash
   rg -n "in the body|Disagreement A|Limit:" backend/prompts/clarify_answer.prompt
   ```

   Success: the prompt says a disagreement goes in the body, mentions no `Disagreement
   A:` label, and keeps the `Limit:` instruction. `version: v21`.

2. Run a literature-review question, then ask a follow-up whose answer disagrees with
   itself across two sources.

   Success: the answer states both sides in prose with a citation on each, and appends
   no `Disagreement A:` / `Disagreement B:` lines.

3. Read the same answer in the web app.

   Success: the disagreement reads as part of the argument. No green-and-red pair
   component appears beneath it, and no `Disagreement.` note line is rendered.

4. Ask a follow-up on a report that cites more passages than the budget holds.

   Success: the stored answer still ends with the server-appended `Limit:` line, shown
   as an italic note under the answer.
