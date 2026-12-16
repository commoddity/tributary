# T110 — F18 closes on three live runs

**Status**: ✅ (archived 2026-12-16; the three paid live runs were never recorded — see `planning/completed/mvp/README.md`)
**Feature**: F18
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T109
**Next**: —
**Layer**: L8
**Behavior change**: no
**Irreversible**: no
**Branch**: commits on `T95-two-views-proof`, as T106 does. Subjects are `F18 T110 Sn …`.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-15 | created | — | Pending | F18's holistic proof, extended past T95 to the four follow-up tasks and the live runs that close the feature | |
| 2026-12-15 | pre-flight | Pending | Pending | `make verify-all` green on this branch before any paid run: `make_exit=0`, 16 e2e specs passed. The integration suite was cached in that run, so it was re-run with `-count=1`: `integration_exit=0`, every package `ok`, zero FAIL — including `backend/research` (9s) and `backend/search` (89s). Recorded so a red suite cannot later be mistaken for a finding from the runs. | |
| 2026-12-15 | stack ready | Pending | Pending | Stack ready for the three runs: API image rebuilt at 17:32 and confirmed to embed `clarify_answer.prompt` v19 and `research_review.prompt` v2 (extracted `/tributary` from the image and grepped the strings); the active config is `tributary.local.yaml`, whose only `debug` block is `research_export: true`, and neither overlay overrides it; corpus is 4,576 documents and 68,126 chunks (150 books, 4,426 articles); auth server healthy, OIDC discovery 200; web 200. | |
| 2026-12-16 | archived | Pending | ✅ | Archived with the MVP planning tree. The pre-flight commits are present but the three paid live runs and follow-ups were never run or recorded. Marked complete as the carried-over exception; the unrecorded live proof is an open caveat recorded in `planning/completed/mvp/README.md` and in `planning/FUTURE.md`. | |

## Description

Path: the operator runs one question under each method against the real corpus, reads each
bundle, and the feature is done when all three behave as this intent says and every defect the
bundles name is either fixed or recorded as open.

T95 proved the views against a survey that did not change, using stubs. What it could not prove
is what a real run produces — and the run that motivated T101 showed why: three consecutive
comparisons failed on the real corpus while every test was green. So F18 closes on three live
runs, one per method, each with a bundle and a follow-up question, taken **after** T106–T109
land so they confirm those fixes rather than diagnose them.

**Both eval runs and all live runs are pause points: paid API calls, explicit cap, human yes.**

**What these three runs should cost.** The day's bill leaves **at most** $0.11 a job for the 12 eval
research jobs already run (T109's Verification shows the arithmetic, and why it is a residual rather
than a measurement — the eval's research chain records nothing). So three live runs plus three
follow-up clarifications is cents, not dollars. That matters here for one reason: a re-run on finding
a new defect is not a decision about money, so the rule that a first-time defect cannot be confirmed
by the run that found it costs a few cents to honour.

## What each run must show

| Method | The bundle must show | The screen must show |
| --- | --- | --- |
| `compare-sources` | each work searched on its own (`query.document_ids` of length 1), the smaller work present in `candidates` and `shortlist.chosen`, `checkPerWork` passing or the work named in the unanswered line, sections with `kind: work`, the weight clause in the scope line where the works differ by an order of magnitude | two columns, one per work, each drawing its own section's prose |
| `build-a-timeline` | sections with `kind: period` matching the plan's declared periods and order, and each period's cited sources carrying the `published_at` it states | the axis in plan order, the out-of-order marking where a date disagrees, the "no date stated" chip |
| `literature-review` | sub-question sections, nothing regressed; the clarify record shows the supplied and omitted counts | renders as it did before F18: no columns, no axis |

A fourth check rides on any run whose follow-up path is exercised: the bundle's clarify record
shows the supplied and omitted counts, and when the set was reduced the stored answer ends with
the `Limit:` line that says so — visible on reload, not only at stream time. A survey-only walk
does not exercise it; if no run does, that check is recorded as unproven rather than assumed.

## What the four landed tasks changed, so the bundles can be read against them

T106–T109 landed on 2026-12-15, before these runs. Each leaves a mark a bundle can show; a run
that predates the image carries none of them, so rebuild with `make dev-up` first.

| Task | Look in the bundle for | A run that shows it confirms |
| --- | --- | --- |
| T106 | `meta.knobs.chat` with `context_budget_tokens`, `min_passages`, `search_keep`; a `trace` row with `stage: clarify` carrying `report_cited`, `report_supplied`, `supplied`, `omitted`, `supplied_chunk_ids`, `prompt_version` | the follow-up read the report's own cited chunks rather than a few whole sections: `report_supplied` should be far above the 4-of-57 the defect produced |
| T107 | the clarify prompt version is `v19`; a reduced answer's stored `conversation.messages[].content` ends in a `Limit:` line naming the supplied and cited counts, and a full one does not | the prompt no longer claims the whole report's evidence, and the reduced-set note survives a reload |
| T108 | each `research_progress` payload carrying `rounds`, and `unresolved` on the round that left items open; the report card's block derives from those | the report's history is one block above its prose, headed with the round count and the open count |
| T109 | a `read` trace's `chosen[]` entries carrying `chunks`; `jobs[].prompt_versions["research_review.prompt"]` = `v2`; no `review_skipped` row whose error is `finish reason "length"`; evidence rows whose chunk's own text contains the stored quote | a quote is stored against the chunk that holds it, and the reviewer read the evidence |

`review_skipped` is the one to check by count, not by eye: a skipped review is silent on screen,
and it was happening on 1 of 3 eval jobs before T109's budget fix.

## Requirements

- [ ] Three live runs, one per method, from the web app on the local corpus with the real model
      chain — `make eval-run` cannot produce two of them, because `backend/cli/eval.go` hardcodes
      `literature-review` and `evals.Question` has no method field.- [ ] **Every run carries a follow-up question on its own report.** Settled 2026-12-15: no
      baseline set is taken, so these three are the only runs, and T106–T107's clarify behaviour
      is only exercised by a clarification. A run without a follow-up leaves half of T106 and
      all of T107 unproven.
- [ ] Each bundle is read through `/debug-research` and its findings recorded: fixed, or open
      with the reason.
- [ ] Every defect T106–T109 fixes is confirmed absent in **these** runs, because they are taken
      after those tasks land.
- [ ] **A defect first noticed in these runs is not proved fixed by them.** If a bundle names
      something nobody predicted, the fix lands and that one method is re-run — a fourth run,
      paid and approved — or the defect is recorded as open with its reason. One set of runs
      cannot be both the discovery and the confirmation of the same defect.
- [ ] The published-date caveat is recorded once, not rediscovered: `published_at` is 100%
      populated and almost every value is a placeholder first-of-month or first-of-year, and
      *Capital* I and II are swapped at 1887/1867. The timeline will therefore render
      precise-looking ranges from year-granular metadata, and will order Volume II before
      Volume I. That is the source data and F18's rule is to show the disagreement rather than
      hide it (Decision 5), so it is a recorded caveat — the repair is F13's defect 7.
- [ ] `planning/learnings/F18.md` records what the runs taught, in the house shape.
- [ ] PR #45 merges, and F18's INDEX row still reads **T93–T110** (it does now; this is the
      check that the range and the merged history agree).

## Tests to add

None. This task is the walk; its evidence is the bundles and the figures it records. A test that
asserts a live run's outcome would be a stub of the thing this task exists to check.

## Verify commands

```bash
make verify-all
bash scripts/check-private-terms.sh --all
bash scripts/check-fixture-terms.sh --all
```

Plus the three live runs and their follow-ups, which are paid and operator-triggered.

## Risks / pitfalls

- **A green suite is not evidence here.** T101 exists because three real comparisons failed
  while every test passed. The bundles are the evidence, and a run that fails is a finding
  rather than a flake.
- **The views cannot be proved from a bundle.** `ComparisonView.vue`, `TimelineView.vue` and
  `report-view.ts` are client-side and covered by their own suites; a bundle settles the data
  and prose contract, and the rendering needs the screen. Both halves are required, which is why
  the table has two columns.
- **A bundle from the wrong binary is worthless.** `report.Section.Kind` is new in T93 and
  serialises as a Go field name, so a bundle from a pre-T101 image has no kind on its sections
  and cannot prove a view's inputs. The image is rebuilt on the branch before the runs.
- The prompt versions a run records are the ones that ran; `prompts[]` is what the binary
  carries now. Where they disagree, the recorded version is the fact (this is the trap
  `/debug-research` names, and it matters here because T107 and T109 both bump a prompt).
- **`401` from the debug route says nothing about the flag.** Auth runs before the handler, so an
  unauthenticated probe answers `401` whether `debug.research_export` is on or off — the `404` that
  would prove it off is never reached. The sound checks are the config composition (the active file
  sets the flag, and neither overlay overrides it) and a bundle arriving at all. Measured here on
  2026-12-15: probing with a bogus token returned `401` and I wrongly read it as confirmation.

## Out of scope

- Raising `chat.context_budget_tokens`, rewriting the writer prompt, and any change to the F18
  views' behaviour. T106–T109 fix the evidence and the reading of it; they do not re-ask for the
  prose.
- Repairing the corpus's dates, which is F13's defect 7.
- **Fixing the eval harness's cost accounting.** This task records the defect and the shape of its
  fix in `planning/FUTURE.md` (F08). Correcting `evals.Cost` and the research arm's padding is that
  feature's work, not a proof task's.

## Commits

The walk itself adds no code; these are the pre-flight and the corrections that came out of it.

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Say what a bundle must show for the four landed fixes. | `74fc1fc` |
| S2 | Record that both suites were green before the paid runs. | `b128bfb` |
| S3 | Correct the cost figures the eval harness overstated. | `eea0893` |
| S4 | Say the residual is a bound, not a decomposition. | `6de1550` |
| S5 | Bound what the three live runs should cost. | `3f16ffa` |
| S6 | Record the stack's state and the 401 probe that proves nothing. | `9a93d25` |
| S7 | Say what a follow-up's budget buys and what a read row lists. | `2c52538` |
| S8 | Name the harvest's chunk read and the ledger gap. | `93a4486` |
| S9 | Tell an operator a research-arm cost is a bound. | `e0c832c` |
| S10 | Record the pre-flight commits and what this task leaves out. | — |

