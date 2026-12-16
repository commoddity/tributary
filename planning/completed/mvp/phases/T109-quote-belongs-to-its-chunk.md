# T109 — A quote belongs to the chunk that holds it

**Status**: Done
**Feature**: F18
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T108
**Next**: T110
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no
**Branch**: commits on `T95-two-views-proof`, as T106 does. Subjects are `F18 T109 Sn …`.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-15 | created | — | Pending | 13 of 95 quotes in one run are absent from the chunk their evidence row names, and the reviewer judged 240-rune clips instead of passages | |
| 2026-12-15 | planned | Pending | Planned | The harvest takes a chunk-text resolver rather than splitting the joined passage; the reviewer reads the writer's evidence block; a fourth slice for the budget the larger prompt needs | |
| 2026-12-15 | completed | Planned | Done | Quote attribution, the reviewer's evidence, and a review budget that scales — the fixed ceiling had been skipping reviews silently on 1 of 3 jobs | |
| 2026-12-15 | corrected | Done | Done | The run's reported `$2.6901` is mostly not spend: $2.25 is `9 × research.job_budget_usd` padding, and the rest was priced at the peak sheet during an off-peak window. The dimension table is unaffected. | |

## Description

Path: the harvest reads a joined passage → the row stores the chunk the quote actually came from
→ the reviewer is given the same full evidence the writer had → its "unsupported" verdict means
what it says.

Two defects, and the one that must land first is the attribution:

- **Evidence rows name the wrong chunk.** 13 of 95 quotes in one run are absent from their own
  chunk. Citation 6's quote (Jordan/Beirut) is in chunk `2672`, not `2671`. The prompt labels a
  joined hit with **its first chunk id** — `fmt.Fprintf(&b, "\n[chunk %d] %s",
  hit.ChunkIDs[0], …)` (`backend/research/harvest.go:892`) — and `byID` keys on the same id
  (`:683`). The model therefore echoes the first id for a quote drawn from any constituent, and
  `quoteIn` then checks the quote against the **joined** `hit.Passage` (`:688`), which contains
  the quote even when the named chunk does not. So the row is validated against one text and
  attributed by another.
- **The reviewer reads clippings.** `Review` is handed `rep.Markdown()` (`write.go:496`), whose
  footnote lines carry `clip(s.Quote, 240)` (`report.go:394`) instead of the evidence. This is
  why the reviewer called the Cairo claim unsupported against a chunk that states it, and why
  unsupported claims ran 16 → 27 → 10 across three rounds.

The fix is *not* in `evidenceOf`, which stores the id it is given: the id is wrong before it
arrives. It is in what the prompt labels and what the save loop validates against.

**Pause point.** `make eval-run MAX_COST=…` before slice 2's prompt version bump lands.

## Requirements

- [x] **S1, a quote is stored with the chunk that holds it.** Label each constituent chunk in the
      read prompt rather than the hit's first, or locate the quote within the constituents at
      save time and store that chunk id and its locator. A quote found in no constituent is
      **dropped**, never attributed to the first. `backend/research/harvest.go` (`:683`, `:688`,
      `:892`), `evidenceOf`.
- [x] **S2, the reviewer gets the writer's evidence.** `Review` receives the evidence block
      `Write` builds — full chunk text per cited id, clipped at `evidenceContextChars` — instead
      of `rep.Markdown()`'s 240-rune quotes. `backend/research/write.go` (`Review`, `writeDeps`),
      `backend/prompts/research_review.prompt` v1 → v2.
- [x] The 240-rune clip stays for *rendering*: it is a footnote line, and shortening it is not
      this task's business. Only the reviewer's input changes.
- [x] **S3, the docs say which chunk a quote belongs to.** `research.md` states that a quote is
      stored against the chunk that holds it, that a quote in none is dropped, and that the
      reviewer reads the evidence rather than the rendered footnote lines.
- [x] **S4, the review budget scales with the prompt it now reads.** The first eval run after S2
      showed `research_review … outcome=skipped … finish reason "length"`, so the review was being
      silently skipped: `reviewTokens` was a fixed 16,000 that the longer prompt spent on reasoning
      before writing a verdict. It now scales like the writer's `writeTokens`, floor 16,000, ceiling
      32,000.
- [x] **S5, the eval run is recorded**, and the report says what it can and cannot show: the review
      skip count is the comparison (1 of 3 jobs → 0 of 11), the per-dimension table is a baseline
      because no committed run scores the research arm at v1 over this set.
- [x] **S6, close-out.** Verification, Files Modified, Notes, Learnings and Manual test above, and the
      INDEX row marked ✅. The three attribution cases and the reviewer case fail on the previous code
      and pass on this one, each checked by reverting the fix rather than assumed.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-15
**Codebase snapshot:** `a0a2b37` on `T95-two-views-proof`
**Feature:** F18
**Behavior change:** yes
**Irreversible:** no

### Context for executor

`search.Assemble` joins an adjacent-run hit's constituent chunk texts with `"\n\n"` into one
`Hit.Passage` (`backend/search/assemble.go:33-54`), and the read prompt labels that joined text with
**only the first** chunk id (`harvest.go:892`). The save loop then keys `byID` on the same first id
(`:683`) and validates the quote against `hit.Passage`, the *joined* text (`:688`). So a quote taken
from the second constituent is stored against the first: validated against one text, attributed by
another. Measured, 13 of 95 rows in one run were wrong.

**The constituent texts are the missing input, and the harvest must be given them.** Splitting
`hit.Passage` on `"\n\n"` looks like it would recover them, but a chunk's own body contains blank
lines, so the split count does not track `len(ChunkIDs)` and positional mapping breaks on exactly
the books this corpus is made of. `store.ListChunkTexts` already returns the bodies by id, so
`HarvestDeps` gains an optional `ChunkTexts func(ctx, []int64) (map[int64]string, error)` — the same
shape T106 added to the clarify engine — wired to `st.ChunkTextsByID` in `backend/stack/research_service.go`.
With no resolver (a unit test's fake), a joined hit is attributed only when the number of `"\n\n"`
parts equals `len(hit.ChunkIDs)`, and otherwise dropped rather than misattributed.

Key files: `backend/research/harvest.go` (`readPrompt` :880, the save loop :680, `evidenceOf` :1061,
`traceHits` :709), `backend/research/write.go` (`Write` :330, its evidence block :383-400, `Review`
:482, `WriteDeps` :139), `backend/prompts/research_review.prompt`, `backend/stack/research_service.go`.

Invariants (`harness.mdc`): a quote must be a substring of the passage it is attributed to after the
normalised comparison; evidence is keyed `(job, sub_question, chunk_id)`; a prompt change needs an
eval run unless no baseline scores it — the review prompt **is** scored by the research arm.

### Reality check

- `Hit.ChunkIDs` is ordered by ordinal within the run (`diversity.go` `mergeRun`), so the i-th
  constituent text belongs to the i-th id — the mapping is sound *given* the texts.
- The **shortlist** prompt (`:837`) also labels a hit with its first id, and that is correct there: a
  shortlist answer names a *hit* to read, so the id it returns is the handle `parseChunkIDs` looks up
  in `visible`. Only the read prompt's label and the save loop's validation change.
- `evidenceOf` stores `item.ChunkID` and `hit.Locator`; the locator is the run's span, so a
  per-constituent locator is not available without a store read and is not required by the intent: the
  row must name the right chunk, which is what makes the chunk's own text contain the quote.
- `traceHits` (`:709`) reports `ChunkIDs[0]` per chosen hit to the bundle. It is a trace of what was
  shown, and the prompt will now show the constituents, so it gains a `chunks` list beside the id.
- `Review` already receives `WriteDeps`, whose `Store` is `ReportStore` with `EvidenceRows`, so the
  evidence block is reachable without a new parameter. `Write`'s block (lines 383-400) is the text to
  reuse: extract it rather than write a second one.
- `research_review.prompt` is at v1 and `prompts_test.go` pins it.

### Steps

1. **S1 — a quote is stored with the chunk that holds it.**
   - In `harvest.go`, add `ChunkTexts func(ctx context.Context, ids []int64) (map[int64]string, error)`
     to `HarvestDeps`.
   - `readPrompt` labels **each** constituent of a hit: read the bodies through `d.ChunkTexts` for the
     chosen hits' ids once per turn, and emit one `[chunk <id>] <title> — <section>` block per
     constituent with that constituent's own text; a hit whose texts could not be read keeps one block
     labelled with its first id and its joined passage, so a missing resolver degrades to today's prompt
     rather than to an empty one.
   - The save loop maps every chosen hit's constituent ids to `{hit, text}`. For each parsed item, find
     the constituent whose own text contains the quote (`quoteIn`); store that id. A quote found in no
     constituent is **dropped** and counted. Nothing is attributed to the first chunk.
   - `traceHits` gains `Chunks []int64` so a bundle shows the ids the prompt labelled.
   → verify: `TestAJoinedHitStoresTheChunkThatHoldsTheQuote` fails first — a hit with `ChunkIDs`
     `{2671, 2672}` whose quote is in the second stores `2672`, and `TestAQuoteInNoConstituentIsDropped`
     fails first by storing `2671` — then both pass, and the stored row's own chunk text contains the
     stored quote.

2. **S2 — the reviewer gets the writer's evidence.**
   - Extract `Write`'s evidence block (the loop at `write.go:383-400`) into
     `evidenceBlock(ctx, rows []store.EvidenceRow, d WriteDeps) string`, and call it from both `Write`
     and `Review` in place of `rep.Markdown()`.
   - Bump `research_review.prompt` v1 → v2 and update its opening to say the evidence follows in full
     after the draft, so a reviewer knows the passages are there to check against.
   - Update `prompts_test.go`'s pinned version.
   → verify: `TestReviewIsGivenTheEvidenceNotTheMarkdown` fails first — the review prompt carries the
     chunk's full text and no `…`-clipped 240-rune quote — then passes;
     `TestReviewPromptName` asserts v2 reaches the job's `prompt_versions`.

3. **S3 — the docs say which chunk a quote belongs to.**
   - `docs/src/content/docs/concepts/research.md:121`: state that a quote is stored against the chunk
     that contains it, and one found in none is dropped.
   - The report/review section: the reviewer reads the evidence, not the rendered footnote lines.
   → verify: `make verify` green, `make docs` builds.

4. **S4 — the eval run the review prompt bump needed.**
   - Run `make eval-run MAX_COST=3` against the same 11-question `public-sample` set the T107 arms
     used, and compare per dimension against the v19 arm recorded in `T107`'s Verification rather than
     on totals.
   → verify: the run finishes inside the cap; the per-dimension table is recorded and no dimension
     falls by more than one question.

### Tests to add

- `backend/research/harvest_test.go`: `TestAJoinedHitStoresTheChunkThatHoldsTheQuote` (a two-chunk hit,
  quote in the second, resolved texts, asserts the stored id and that the stored chunk's own text
  contains the quote) and `TestAQuoteInNoConstituentIsDropped` (same hit, a quote in neither, asserts
  the row is not saved and `dropped` counts it). `//go:build integration` is **not** needed: the
  evidence store is the in-package fake and the texts are supplied by the resolver.
- `backend/research/write_evidence_test.go` (exists): `TestReviewIsGivenTheEvidenceNotTheMarkdown`.
- `backend/prompts/prompts_test.go`: the version pin moves to v2.

### Commit subjects

1. `F18 T109 S1 Store a quote against the chunk that holds it.`
2. `F18 T109 S2 Hand the reviewer the evidence the writer had.`
3. `F18 T109 S3 Describe which chunk a quote belongs to.`
4. `F18 T109 S4 Size the review budget from the prompt it reads.`
5. `F18 T109 S5 Record the eval run the review prompt bump needed.`

### Verify commands

```bash
go -C backend test ./research/ -run 'TestAJoinedHitStoresTheChunkThatHoldsTheQuote|TestAQuoteInNoConstituentIsDropped|TestReviewIsGivenTheEvidenceNotTheMarkdown' -v
go -C backend test ./research/ ./report/ ./prompts/ -v
make eval-run MAX_COST=3     # pause point, and only after S1–S3 are green
make verify
```

### Risks / pitfalls

- **This changes evidence rows that reports were written from.** It cannot rewrite stored rows: old
  jobs keep their misattribution and only new runs are correct. Say so wherever the finding is quoted,
  rather than presenting the 13 as current.
- **Slice order is causal.** Attribution lands before the reviewer rework: handing the reviewer full
  text from wrongly-attributed rows would give it a confident wrong passage, which is worse than a
  clipping.
- A joined hit becomes several labels in one prompt. That lengthens those hits; the read budget
  already counts `len(hit.Passage)` and is unchanged.
- **The 240-rune clip stays for rendering.** It is a footnote line; only the reviewer's input changes.
- **`store.ChunkTexts` has no span**, so a constituent's stored locator stays the run's. The row names
  the right chunk, which is the defect; a per-chunk span is a different claim and is out of scope.
- The eval run is paid and needs an explicit cap. If a floor moves, the prompt wording is reverted, not
  the evidence fix.

### Pause points

- **The eval run (S4/S5) is a paid API run.** The operator pre-approved paid runs on 2026-12-15 and the
  cap is `MAX_COST=3` per run; if the dry-run estimate exceeds it, stop and report the estimate rather
  than raising the cap.

### Out of scope

- Rewriting stored evidence rows for old jobs.
- A per-constituent locator or span.
- Changing the read budget (T101's weight note and the read window stay as they are).
- The writer prompt: it already receives the full evidence block, which is what the reviewer is now
  given too.

## Verification

- `make verify` green on `T95-two-views-proof`: golangci-lint, the comment, boundary, numeral,
  subject, guard, channel, e2e-live and sqlc checks, `go test ./...`, web lint/typecheck/test/build,
  Go build, fixture-term scan.
- `go -C backend vet -tags integration ./...` clean.
- `go -C backend test ./research/ ./report/ ./prompts/ ./stack/ ./api/` green.
- The attribution test fails on the old behaviour, checked by reverting `attributeQuote` to
  "validate against the joined passage, store the model's id": `stored chunk 2671, want 2672 — the
  constituent that contains the quote`. With the fix, all three pass. `TestAQuoteInNoConstituentIsDropped`
  passes on both, which is worth stating plainly: the old code also dropped a quote the joined passage
  did not contain. The defect it guards is the *joined* check, so it would catch a future change that
  validated against the wrong text — it is not a second proof that the attribution moved.
- The reviewer test fails on `rep.Markdown()`: the prompt ends in
  `«A Work» — "The conference fixed a deadline, … which the record states plainly in the following …"`
  and the assertion on the passage's own closing sentence fails. With the evidence block, it passes.

**The eval run (S5), and what it can and cannot show.** The default `make eval-run` scores the
**clarify** path; this task's review prompt is part of the **research arm**, so the run used
`--baselines research`. Two runs were made, and the first is the evidence for S4:

| Run | Review prompt | Jobs | Review skips | Result |
| --- | --- | --- | --- | --- |
| first (stopped) | v2 + evidence, **fixed 16,000 budget** | 3 | **1** — `finish reason "length"` | review silently skipped |
| second (complete) | v2 + evidence, **budget scales** (S4) | 11 | **0** | 113/144 dimensions |

**The run reports `cost_usd: $2.6901`, and almost none of that is measured spend.** Decomposed:
$2.25 is `9 × research.job_budget_usd` — `evalResearchBaseline` adds the *whole per-job budget* once
per question as a stand-in, because the research job's own model calls are made through a chain built
with a nil recorder (`eval.go:728`, `model.NewChainFromConfig(…, nil)`), so nothing measures them.
Of the remaining $0.4401 of clarify and judge tokens, about $0.22 is real: those calls ran off-peak
and were priced at the peak sheet. The jobs themselves are not in this number at all — what the day's
bill leaves after everything measurable is removed puts their model calls at **at most** $0.11 a job,
over 12 jobs, measured by nothing. Read the cost column in this task and in T107 as a bound, not a bill.

So S4 is proved by comparison: the same prompt skipped a review under the fixed ceiling and skipped
none once the budget scaled. The second arm also shows reviews really ran rather than being skipped
for another reason: its log holds **22 review transitions across 9 jobs** (9 `reviewing → done`,
9 `reviewing → harvesting`, 4 `reviewing → writing`), against 2 `→ done` and 5 `→ harvesting` in the
3-job pre-fix run.

The second run's measurement, `backend/evals/out/t109-review-v2/`:

| Dimension | Failed / scored |
| --- | --- |
| citation_mechanics | 5/9 |
| citation_precision | 5/9 |
| faithfulness | 5/9 |
| analytic_depth | 4/9 |
| completeness | 4/9 |
| contradiction_integrity | 2/9 |
| dialectical_structure | 2/9 |
| sense_accuracy | 2/9 |
| comprehensiveness | 1/9 |
| section_fidelity | 1/9 |
| abstention, attribution, citation_scholarship, critical_reflexivity, provenance, skeleton_coverage | 0/9 |

**What it does not show: a before/after delta.** No committed run scores the research arm at review
v1 over this 11-question set — the reports in `backend/evals/out/` are single-question sets at other
prompt versions — so this is a baseline measurement, not a comparison. The claim this task makes is
narrower and stated in the intent: a verdict is now made on the evidence rather than on a rendering,
which the reviewer test pins and which the skipped-review finding above demonstrates was not even
happening before S4. Whether unsupported claims stop climbing across rounds is what T110's live runs
measure, because that is a behaviour of the loop and not of one prompt.

Two questions were skipped by design (`class "general"` and `"work_absent"` are not answerable), which
is why 9 of 11 are scored.

- `make docs` builds 60 pages.
- `make verify-all` stays for T110: this task added no route and no browser path.
- Definition of done: security — no untrusted input path, auth or secret changed; `ChunkTexts` reads
  ids the search already returned. Observability — the path already logs `research_review
  outcome=skipped` with the error class, which is the line that exposed the S4 defect; a store read
  that fails logs `research_harvest outcome=chunk_texts_failed`.

## Files Modified

- `backend/research/harvest.go` (`HarvestDeps.ChunkTexts`, `attributeQuote`, `chunkTexts`,
  `readPrompt`, `writePassage`, `labelsEveryConstituent`, `traceHit.Chunks`, `evidenceOf`)
- `backend/research/harvest_attribution_test.go` (new), `followup_prompt_test.go`
- `backend/research/write.go` (`evidenceBlock`, `Review`, `reviewTokens`)
- `backend/research/review_evidence_test.go` (new), `review_budget_test.go` (new),
  `service_review_test.go`
- `backend/prompts/research_review.prompt` (v2)
- `backend/stack/research_service.go` (`ChunkTexts: st.ChunkTextsByID`)
- `docs/src/content/docs/concepts/research.md`

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Store a quote against the chunk that holds it. | `f5524e5` |
| S2 | Hand the reviewer the evidence the writer had. | `172a736` |
| S3 | Describe which chunk a quote belongs to. | `e6f237c` |
| S4 | Size the review budget from the prompt it reads. | `dee87f3` |
| S5 | Record the eval run the review prompt bump needed. | folded into S6 |
| S6 | Record close-out for the quote that names its own chunk. | `fa3af71` |

The eval run's record and the close-out landed in one commit: the run produced no code, so its table
and the Verification section that reads it were one diff.


## Notes

**The constituent texts were the missing input, and splitting the joined passage is not a way to
recover them.** `search.Assemble` joins adjacent chunks with `"\n\n"`, so the first idea was to split
`Hit.Passage` on that separator and zip the parts with `ChunkIDs`. A chunk's own body contains blank
lines, so the part count does not track the id count and the mapping breaks on exactly the books this
corpus is made of. `store.ListChunkTexts` already returns the bodies by id, so the harvest takes a
`ChunkTexts` resolver instead — the same shape T106 added to the clarify engine.

**A shortlist's id is a handle; a read prompt's id is a citation.** The shortlist labels a hit with
its first chunk id and that is correct there: the model is choosing a hit to read, and the id is how
`parseChunkIDs` finds it again. The read prompt's label becomes the evidence row's chunk, so only
that one had to change — which is why `traceHit.ChunkID` stays and `Chunks` was added beside it.

**A prompt that grows needs a budget that grows.** S2 put the evidence into the review prompt and left
`reviewTokens` at a fixed 16,000 that had been measured against a much shorter prompt. The first eval
run showed the consequence in one line: `research_review … outcome=skipped … finish reason "length"`.
A skipped review is not an error the reader sees — the report ships — so this would have shipped as a
silent loss of the mechanism the whole task is about. The budget now scales like the writer's.

## Learnings

**Validate against the text you attribute to, or the validation is theatre.** The old save loop
checked a quote against `hit.Passage` — the joined text of every constituent — and then stored
`ChunkIDs[0]`. A quote from the second chunk passed the check and was filed under the first, so 13 of
95 rows in one run were attributed to a passage that does not contain the quote. The check was not
missing; it was aimed at a different object than the write.

**A rendering is not evidence, and a verdict on one is a verdict on the rendering.** The reviewer read
`rep.Markdown()`, whose footnote lines clip each quote to 240 runes. Against a clipping, a claim whose
support sits in the next sentence reads as unsupported, which is why unsupported counts ran 16 → 27 →
10 across three rounds of the same report. Handing the reviewer the same block the writer read makes
the question it answers the one the intent asks: does the evidence carry this claim.

**A "skip on failure" path hides a regression that a test would have caught.** `Review` returns no
verdict on a bad response and `skipReview` records it and lets the report ship — correct for a
transient provider fault, and exactly wrong for a deterministic one. The distinguishing evidence was
`finish reason "length"`, i.e. the prompt had outgrown its budget. The lesson is not "fail loudly"; it
is that the budget is a function of the prompt, so it belongs beside the prompt, not in a constant
chosen once.

**A baseline is not a comparison, and saying which you have matters.** No committed run scores the
research arm at v1 over this question set, so the second arm is a baseline measurement, not a delta.
Reporting it as an improvement would be the kind of claim the eval rule exists to prevent: the number
that changed is review *skips* (1 → 0), and that one is a comparison.

## Manual test

1. Start the local stack with the debug export on and run a research question whose report cites
   several works. Let it reach `done`.

2. Inspect the evidence rows against the chunk text they name:

   ```bash
   PGPASSWORD=tributary psql -h 127.0.0.1 -U tributary -d development -tAc "
     select e.chunk_id, left(c.text, 60)
     from research_evidence e join chunks c on c.id = e.chunk_id
     where e.job_id = '<job-id>' limit 10"
   ```

   Success: each row's chunk is the passage the quote came from. A stronger check is to confirm the
   quote appears in that chunk's own text rather than in a neighbouring one.

3. Download the bundle (`DEBUG` in the thread, or the `debug.json` route) and inspect a read trace's
   chosen hits:

   ```bash
   jq '[.jobs[].trace[] | select(.kind=="read") | .payload.chosen[]? | {chunk_id, chunks}] | .[0:5]' debug.json
   ```

   Success: each chosen hit shows `chunk_id` and a `chunks` list; where `chunks` has more than one
   entry, the prompt labelled every one of them.
4. Confirm the reviewer read the evidence, not the draft's footnotes. In the bundle:

   ```bash
   jq -r '.prompts[] | select(.file=="research_review.prompt") | .version' debug.json
   jq -r '.jobs[].trace[] | select(.kind=="review") | .payload.prompt' debug.json | head -40
   ```

   Success: the version is `v2`, and the prompt contains a `Draft:` section followed by an
   `Evidence (cite the id):` block whose passages run past 240 characters where the footnote line
   would have stopped.

5. Confirm no review was skipped:

   ```bash
   jq '[.jobs[].trace[] | select(.kind=="review_skipped")] | length' debug.json
   ```

   Success: `0`. A nonzero value with `finish reason "length"` means the review prompt outgrew its
   budget again, which is the defect S4 fixed.
