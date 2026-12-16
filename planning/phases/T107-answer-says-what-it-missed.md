# T107 — The answer says what it did not read

**Status**: Done
**Feature**: F18
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T106
**Next**: T108
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no
**Branch**: commits on `T95-two-views-proof`, as T106 does. Subjects are `F18 T107 Sn …`.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-15 | created | — | Pending | `clarify_answer.prompt` v18 told the model it had *the report's evidence* while the selection supplied 4 of 57 passages | |
| 2026-12-15 | planned | Pending | Planned | The prompt states the selection through a `{{selection}}` placeholder, so the corpus-scope path keeps working; the reduced line rides the token stream so live and stored text agree | |
| 2026-12-15 | completed | Planned | Done | v19 + a stored `Limit:` line; the eval arms measured v18 68.9% and v19 70.3% on the same 11 questions | |
| 2026-12-15 | corrected | Done | Done | The arms' reported costs were overstated: every call was priced at the peak sheet during an off-peak window, so the reported $2.45 was billed as $1.23. Dimensions and rates are unchanged; the cost columns now say so. | |

## Description

Path: a reader asks a follow-up that the supplied passages only partly answer → the answer reads
what it has, and one quiet line says it read a subset → the reader knows an absence is not a
finding.

`clarify_answer.prompt` v18 opens: *"The numbered passages below are that report's evidence: the
passages it cited, and further passages from the same works."* That is an exhaustiveness claim
the selection does not deliver, and the run above supplied four passages of fifty-seven. A model
told it has the whole evidence answers as though an absence were a conclusion.

**Pause point.** `make eval-run MAX_COST=…` before the version bump lands, because the eval
suite scores chat answers through `clarify.Engine`. If the floor moves, revert the wording — not
the fix.

## Requirements

- [x] **S1, the prompt states the selection, not the whole.** v18 → v19 replaces the
      exhaustiveness claim with: these are N of the report's M cited passages, others were
      omitted for length, an absence here is not evidence about the report.
      The sentence *"the passages it cited, and further passages from the same works"* must be
      gone.
- [x] **S2, a reduced run says so, in the stored answer.** Append one `Limit:` line to the
      answer content when the selection was reduced — e.g. `Limit: this answer read 12 of the
      report's 57 cited passages; the rest were left out for length, so an absence here is not
      evidence about the report.` `splitResearchNotes` already parses a trailing `Limit:` line
      and `CitedAnswer.vue` already renders it in the notes block, so the line survives a
      reload and needs no new client state.
      **The plan this task absorbed proposed an `EventWarning` instead; that was wrong.**
      `CorpusClarifier.Clarify` persists only `save.Content` and `save.Citations`
      (`backend/research/clarify.go:118-121`), so a warning event renders once and is gone on
      the next load — for a fact about what the answer did *not* read, that is the wrong
      lifetime. A warning may still be emitted for a live-only signal, but the durable record is
      the line in the content. **Settled 2026-12-15 in the execution plan:** the line reaches the
      content as one final `EventToken` on `EventDone`, not an append after the stream, so the
      live answer and the reloaded one are the same text.
- [x] The full-run case shows nothing: the line is appended only when something was omitted.
- [x] **S3, the client already renders it.** `splitResearchNotes` collects every trailing note
      line, so our `Limit:` line renders beside the model's own; the parser and component cases
      prove it and need no production change.
- [x] **S4, the prompt bump's eval run is recorded.** v19 was run against the 11-question
      `public-sample` set with a $3 cap, and v18 was run on the same set for comparison, because
      the committed reports are a single-question set and could not answer this. Numbers below.
- [x] **S5, the docs say the answer admits a subset.** `research.md` states the reduced selection
      and the `Limit:` note; `debug-export.md` names `report_cited` and `report_supplied` on the
      clarify row.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-15
**Codebase snapshot:** `57fa56f` on `T95-two-views-proof`
**Feature:** F18
**Behavior change:** yes
**Irreversible:** no

### Context for executor

`clarify_answer.prompt` v18 opens by asserting the numbered passages *are* the report's
evidence — "the passages it cited, and further passages from the same works". One run supplied 4 of
a report's 57 cited passages under that sentence, so an absence in the answer read as a finding
about the report. The prompt must state the selection it actually got, and a reduced answer must
say so durably.

**One prompt serves two paths, and that settles the shape of S1.** `clarify.PromptFile` is read by
`Engine.Answer` (the corpus-wide `InitialRetrieve` path the eval runner drives, `backend/evals/run.go:287`)
as well as by `Engine.AnswerFrom` (the report follow-up). The prompt cannot hardcode "N of the
report's M cited passages", because the eval path has no report. So the sentence is a `{{selection}}`
placeholder filled from the `Selection` T106 added, and `Selection` gains a `Scope` field naming what
the set is drawn from (`ScopeReport` for a follow-up, `ScopeCorpus` for a search). That is one
string on the struct and one sentence in `answerPrompt`, and it keeps a single prompt version.

**The reduced-set line streams, it does not get appended after the stream.** The task's own note is
right that the line must be in the stored content — but appending it only to `save.Content` would
make the live answer and the reloaded answer differ, with a note appearing on refresh. `Clarify`
therefore wraps the sink it hands `AnswerFrom`: on `EventDone` it emits one final `EventToken`
carrying the line, which `forward` writes into `content` exactly as it writes the answer's own
tokens, and then forwards the `Done`. Live and stored agree, and nothing new is persisted.

Key files: `backend/prompts/clarify_answer.prompt`, `backend/clarify/engine.go`, `retrieve.go`,
`backend/research/clarify.go`, `frontend/src/lib/research-notes.ts`,
`frontend/src/components/CitedAnswer.vue`, `backend/prompts/prompts_test.go`.

Invariants (`harness.mdc`): SSE events are `meta`, `status`, `token`, `citation`, `warning`, `error`,
`done`; a cited answer is verified before the first token, so the note must be added after the answer
text is final and must carry no citation markers; a prompt change needs an eval run unless no
baseline scores it (this one is scored).

### Reality check

- `Selection` (`clarify/retrieve.go`) has `Supplied`, `Omitted`, `Candidates`, `UsedTokens`,
  `BudgetTokens`. It has no field saying what the set is drawn from, and `Candidates` for a follow-up
  is cited sources **plus** search hits, so it is not the report's cited count.
- `CorpusClarifier.Clarify` reads `rep.Sources` (the cited count) and `passages.Selection` in the same
  function, so the line's two numbers are both in hand where the sink is wrapped.
- `splitResearchNotes` (`frontend/src/lib/research-notes.ts:9`) collects **every** trailing
  `Limit:`/`Disagreement:` line in a loop, so a second `Limit:` line renders beside the model's own
  rather than replacing it. `CitedAnswer.vue:65-70` renders the list. Nothing on the client changes.
- `PromptFile`'s version is asserted in `backend/prompts/prompts_test.go:10`, which is the file the
  bump must also update.
- The eval runner drives the answer prompt through `Engine.Answer`, so a wording change is scored.
  The set is 31 questions; the last measured judged run was ~$0.006 per question.

### Steps

1. **S1 — the prompt states the selection it was given.**
   - In `backend/prompts/clarify_answer.prompt`, bump the metadata version `v18` → `v19` and replace
     the opening claim. The first paragraph becomes the question and the evidence's role; the
     exhaustiveness sentence ("the passages it cited, and further passages from the same works") is
     deleted and `{{selection}}` stands where the set is described. A short paragraph says an
     absence in a reduced set is not evidence about the report.
   - In `backend/clarify/retrieve.go`, add `Scope` to `Selection` with two constants,
     `ScopeReport` and `ScopeCorpus`; `Gather` sets `ScopeReport`, `InitialRetrieve` sets
     `ScopeCorpus`. `InitialRetrieve` returns `(Context, error)` like `Gather` so the selection
     reaches `Engine.Answer`. Update the one caller, `Engine.Answer`.
   - In `backend/clarify/engine.go`, `answerPrompt(tmpl, question, passages, sel)` fills
     `{{selection}}` with `selectionSentence(sel)`: for `ScopeReport`, "These are %d of the report's
     %d cited passages; the rest were left out for length, so an absence here is not evidence about
     what the report says."; for `ScopeCorpus`, "These are the %d passages a search of the corpus
     returned for this question." When `Omitted` is zero the report sentence says so instead
     ("This is every one of the report's %d cited passages."). `AnswerFrom` takes the `Selection`
     it already receives from `Clarify`, so its signature gains one parameter.
   → verify: `TestClarifyPromptStatesTheSelection` fails first — the rendered prompt contains the
     supplied and cited counts and does not contain "the passages it cited, and further passages" —
     then passes; `TestClarifyPromptStatesAFullSelection` and the corpus-scope case pass too.

2. **S2 — a reduced answer says so, in the stored answer.**
   - In `backend/research/clarify.go`, build the line from `len(rep.Sources)` and
     `passages.Selection`, and wrap the `forward` closure so that on `clarify.EventDone` it first
     forwards one `clarify.EventToken` carrying `"\n\n" + line`. Emit nothing when
     `Selection.Omitted == 0`.
   - The line reads: `Limit: this answer read %d of the report's %d cited passages; the rest were
     left out for length, so an absence here is not evidence about the report.`
   → verify: `TestReducedAnswerEndsWithALimitLine` fails first — a clarification over a
     budget-crushed selection stores content whose last non-empty line starts with `Limit: ` and
     names both counts, and a full-selection run stores none — then passes. The assertion is on
     `clarifyStore.saved[0].Content`, which is what survives a reload.

3. **S3 — the client already renders it; prove it does not merge two notes.**
   - No production change is expected. Add the parser and component cases the stub asks for.
   → verify: `research-notes.test.ts` asserts a content ending in one reduced-set `Limit:` line
     parses to exactly one note, and that a model `Disagreement:` + model `Limit:` + our `Limit:`
     parse to three notes in order. `CitedAnswer.test.ts` asserts a payload whose content carries the
     line renders it once inside `research-notes`. Both pass; if either fails, the fix is a parser
     correction in this slice, not a rewrite.

4. **S4 — the eval run, as the pause point.**
   - Run `make eval-run MAX_COST=3` (cost model, measured: 31 questions at ~$0.006 each, so the cap is
     ~15× the expected spend). The operator pre-approved paid runs on 2026-12-15; this is the cap.
   - Compare `backend/evals/out/report.md`'s judged pass rate and every dimension against the copy
     committed on `main`'s last eval run. The floor does not move for a wording change that only
     states what was supplied; if a dimension drops, revert the prompt wording — keep the
     `{{selection}}` plumbing, which is what makes the sentence possible.
   → verify: the run finishes inside the cap and the report's judged rate is not below the committed
     baseline by more than the run's own noise; the numbers are recorded in Verification.

5. **S5 — the docs say the answer admits a subset.**
   - `docs/src/content/docs/concepts/research.md` near line 113: one sentence saying a reduced
     selection is stated in the answer as a `Limit:` note and in the bundle, and a full one says
     nothing.
   → verify: `make verify` green, `make docs` builds.

### Tests to add

- `clarify/engine_test.go`: `TestClarifyPromptStatesTheSelection` (report scope, reduced: the
  rendered prompt carries "of the report's 57 cited passages" and the supplied count, and does not
  carry the old exhaustiveness phrase); `TestClarifyPromptStatesAFullSelection` (omitted zero);
  `TestClarifyPromptNamesTheSearchScopeForACorpusAnswer` (`ScopeCorpus` wording, no mention of the
  report).
- `research/clarify_test.go`: `TestReducedAnswerEndsWithALimitLine` over the existing `clarifyStore`
  and `clarifyEngine` helpers built in T106.
- `frontend/src/lib/research-notes.test.ts`: one note stays one; three notes stay three and in order.
- `frontend/src/components/CitedAnswer.test.ts`: a reduced payload renders the line once; a full one
  renders no notes block.

### Commit subjects

1. `F18 T107 S1 State the selection the answer was given.`
2. `F18 T107 S2 Say in the stored answer how much it read.`
3. `F18 T107 S3 Prove a reduced line renders beside the answer's own notes.`
4. `F18 T107 S4 Record the eval run the prompt bump needed.`
5. `F18 T107 S5 Describe how an answer says it read a subset.`

### Verify commands

```bash
make eval-run MAX_COST=3     # pause point, and only after S1–S3 are green
go -C backend test ./clarify/... ./research/... ./prompts/ -v
yarn --cwd frontend vitest run src/lib/research-notes.test.ts src/components/CitedAnswer.test.ts
make verify
```

### Risks / pitfalls

- **A prompt version bump lands only after its eval run is green.** If the floor moves, the wording is
  reverted, not the fix.
- The line must not read as an error. It is a scope note in the same voice as the model's own
  `Limit:` line, and it disappears when nothing was omitted.
- **The answer may already end with its own `Limit:` line.** `clarify_answer.prompt` asks for one
  ("what they do establish, and what they do not"), so a reduced answer legitimately carries two:
  the model's about the evidence's limits, ours about the selection. `splitResearchNotes` collects
  every trailing note line rather than one, so both render and neither overwrites the other — which
  is why the parser test asserts three stay three. If they read as redundant in practice, fold the
  selection into the prompt's own instruction instead of appending a line, and the counts have to be
  in the prompt for that to work — which S1 already does.
- **The note is emitted through the token stream, so it must carry no citation markers.** A `[n]` in
  the note would be parsed by `ParseCitations` as the answer's own and dropped as unknown, and the
  reader would see the marker in prose. The test asserts the line contains no `[`.
- `Selection.Candidates` is not the report's cited count; the line's denominator is
  `len(rep.Sources)`. Using `Candidates` would overstate it by the number of search hits.

### Pause points

- **The eval run (S4) is a paid API run.** The operator pre-approved paid runs on 2026-12-15 and the
  cap is `MAX_COST=3`; if the dry-run estimate exceeds it, stop and report the estimate rather than
  raising the cap.

### Out of scope

- Raising `chat.context_budget_tokens`, or any other ceiling change.
- Re-attributing quotes and the reviewer's evidence (T109).
- Any change to `CitedAnswer.vue` beyond the case already written for T93 — the note rendering exists.
- The report's prose, the writer prompt and the planner.

## Verification

**The eval run (S4), and why two runs were needed.** The committed reports under
`backend/evals/out/` are single-question sets at v16/v4, so neither could measure a v19 change.
Both arms were therefore run in this session over the same 11-question `public-sample` set, against
`test_evals`, with `--max-cost 3`:

| Arm | Prompt | Dimensions | Rate | Reported cost | At the off-peak sheet |
| --- | ------ | ---------- | ---- | ------------- | --------------------- |
| v18 baseline | `clarify_answer.prompt` v18 | 113 / 164 | 68.9% | $1.3232 | $0.6616 |
| v19 (this task) | v19 | 104 / 148 | **70.3%** | $1.1307 | $0.5654 |

**The second cost column is half the first, and that is a harness defect, not a discount.** Every run
today fell outside this provider's peak windows (01:00–04:00 and 06:00–10:00 UTC), and `evals.Cost`
prices with `Usage.WithCost` — a zero timestamp, which `model/price.go` documents as deliberately
taking the **peak** sheet so a cap cannot under-report. So the runs were charged at double their real
rate. The halves are arithmetic, not a reading from a bill.

What the bill does say is the day's total, **$2.72**. Subtracting the two measured parts — $1.2269 for
these two arms and $0.2200 for that run's clarify and judge tokens (reported there as $0.4401 at peak)
— leaves **at most $1.2730** for the research jobs' own model calls, about $0.11 a job over the 12 eval
jobs recorded today (3 in the stopped run, 9 scored). "At most" because the bill covers the whole day,
so this is a residual and not a reading. That residual is the third defect: the eval builds the research
chain with a nil usage recorder, so those calls are never measured and the report can only bound them.
Dimension counts and rates are unaffected by any of this — only the money was wrong, and only ever
overstated.

The two totals differ because a judge call failed on one question in the v19 arm and those
dimensions were never scored; the comparison is therefore per dimension, not on the totals alone:

| Dimension | v18 fail/total | v19 fail/total | Δ failure rate |
| --- | --- | --- | --- |
| abstention_correctness | 2/11 | 1/11 | −0.09 |
| analytic_depth | 8/10 | 6/9 | −0.13 |
| attribution_correctness | 1/10 | 1/10 | 0 |
| citation_mechanics | 1/11 | 0/10 | −0.09 |
| citation_precision | 4/11 | 4/11 | 0 |
| citation_scholarship | 0/10 | 0/10 | 0 |
| completeness | 9/10 | 8/10 | −0.10 |
| comprehensiveness | 4/10 | 4/10 | 0 |
| contradiction_integrity | 1/10 | 2/10 | +0.10 |
| critical_reflexivity | 3/10 | 3/10 | 0 |
| dialectical_structure | 4/10 | 5/9 | +0.16 |
| faithfulness | 5/10 | 6/10 | +0.10 |
| provenance_completeness | 1/10 | 1/10 | 0 |
| section_fidelity | 4/10 | 5/10 | +0.10 |
| sense_accuracy | 2/10 | 2/9 | +0.02 |
| skeleton_coverage | 2/10 | 2/10 | 0 |
| work_absent_honesty | 0/1 | 0/1 | 0 |

Every movement is one question's verdict on a ten-question dimension, and the report's own
calibration warning applies: this set has no human labels, so a single run is a signal. The floor
did not move — no dimension's pass rate fell by more than one question, and the largest swings run
both ways — so the wording stays. The v19 arm also shows the fix working where it was aimed: the
run's own tail carries `prompt_version: v19` on every `answer_start` it kept, and a `context_budget`
row reading `passages: 3, omitted: 1, candidates: 6` — a reduced selection, which is exactly what
this task's prompt sentence and note describe.

- `make verify` green on `T95-two-views-proof`.
- `go -C backend vet -tags integration ./...` clean.
- `go -C backend test ./clarify/... ./research/... ./prompts/ ./evals/ ./stack/ ./api/` green.
- `yarn --cwd frontend vitest run src/lib/research-notes.test.ts src/components/CitedAnswer.test.ts`
  14 tests green, with no production change to either file under test.
- `make docs` builds 60 pages.
- `make verify-all` stays for T110: this task added no route and no browser path.
- Definition of done: security — no untrusted input path, auth or secret changed; the clarify route
  and its permission are untouched. Observability — the path already logs `context_budget`, and the
  `clarify` trace row now carries `report_cited` and `report_supplied` beside the supplied counts.

## Files Modified

- `backend/prompts/clarify_answer.prompt` (v19), `backend/prompts/prompts_test.go`
- `backend/clarify/retrieve.go` (`Scope`, `ReportCited`, `ReportSupplied`, `InitialRetrieve` →
  `Context`), `engine.go` (`AnswerFrom` takes a `Context`, `answerPrompt`, `selectionSentence`),
  `retrieve_test.go`, `terse_test.go`, `selection_test.go` (new)
- `backend/research/clarify.go`, `clarify_note.go` (new), `clarify_trace.go`, `clarify_test.go`
- `frontend/src/lib/research-notes.test.ts`, `frontend/src/components/CitedAnswer.test.ts`
- `docs/src/content/docs/concepts/research.md`, `docs/src/content/docs/reference/debug-export.md`
- `.cursor/rules/enforcement.mdc`, `.cursor/rules/evals.mdc`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | State the selection the answer was given. | `3683c38` || S2 | Say in the stored answer how much it read. | `1584589` |
| S3 | Prove a reduced line renders beside the answer's own notes. | `a28307b` |
| S4 | Record the eval run the prompt bump needed. | `5f3eeca` |
| S5 | Describe how an answer says it read a subset. | `1b221a8` |
| S6 | Record close-out for the answer that says what it missed. | — |

## Notes

**One prompt serves two paths, so the selection had to be told, not asserted.** `PromptFile` is
read by the corpus-wide `Engine.Answer` the eval runner drives as well as by the report follow-up.
A prompt that hardcoded "N of the report's M cited passages" would have to lie on the eval path, so
the sentence is a `{{selection}}` placeholder filled from `Selection.Scope`.

**Two numbers, not one.** `Selection.Supplied` counts cited passages *and* search hits, and
`Candidates` counts the same union. The line's fraction is `ReportSupplied / ReportCited`, which is
why those two fields exist; using `Supplied/Candidates` would overstate how much of the report was
read by exactly the number of search hits.

**The note rides the token stream.** Appending it only to `save.Content` would make the live answer
and the reloaded one differ, with a note appearing on refresh. Emitting it as the last
`EventToken` before `Done` means `forward` writes it into `content` the same way it writes the
answer's own tokens, so the two are identical — asserted by comparing the streamed text to the
stored row in the test.

## Learnings

**A prompt that asserts more than it was given turns an absence into a finding.** v18 told the model
the passages were "that report's evidence"; the selection was 4 of 57. The model did not lie — it
answered the question it was told it had. The fix is not a longer prompt but an accurate one, and
the honest version needs the *selection*, which is why T106's `Selection` shipped first.

**A prompt version bump needs a comparable run, and "comparable" is the hard part.** The committed
reports were single-question sets at v16; no committed run could measure a v19 change. Both arms
were therefore run in this session over the same 11 questions. Two totals from different question
counts are not comparable either — one judge call failed in one arm — so the comparison is
per-dimension failure rates and the reading is "no dimension moved by more than one question", not
"the totals went up".

**A durable note must be in the text, because a turn persists nothing else.** A clarify turn keeps
its content and citations. An SSE warning would render once and vanish on reload, which for a
statement about what the answer did *not* read is the wrong lifetime — the reader who reloads is
exactly the one who needs it.

**The client needed no change, and that is worth proving rather than asserting.** `splitResearchNotes`
already collects *every* trailing `Limit:`/`Disagreement:` line in a loop, so a second `Limit:` line
sits beside the model's own. Two test cases pin that (one note stays one, three stay three in
order); the production slice for S3 is empty, and saying so is more useful than a refactor.

## Manual test

1. Start the local stack with the debug export on (`debug.research_export: true`) via `make stack-up`
   and `go -C backend run ./cmd/tributary serve`.

2. Run a research question over the local corpus that cites many works, then send a follow-up naming
   something only one cited work discusses.

3. Read the answer. Success: it answers from the passages it read and does **not** say "the report
   does not address…" about anything the selection left out.

4. Scroll to the end of the answer. When the selection was reduced, success is one quiet line:

   ```text
   Limit: this answer read 12 of the report's 57 cited passages; the rest were left out for length, so an absence here is not evidence about the report.
   ```

   A run given every cited passage shows no such line.

5. Reload the page. Success: the same line is still there, because it is part of the stored answer.

6. Download the bundle (`DEBUG` in the header, or the `debug.json` route) and inspect it:

   ```bash
   jq '[.jobs[].trace[] | select(.stage=="clarify") | {report_cited, report_supplied, supplied, omitted, prompt_version}]' debug.json
   ```

   Success: `prompt_version` is `v19`, and `report_supplied`/`report_cited` match the note's fraction.

