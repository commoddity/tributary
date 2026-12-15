# T109 — A quote belongs to the chunk that holds it

**Status**: Planned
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
- [x] **S4, the review budget scales with the prompt it now reads.** The first eval run after S2
      showed `research_review … outcome=skipped … finish reason "length"`, so the review was being
      silently skipped: `reviewTokens` was a fixed 16,000 that the longer prompt spent on reasoning
      before writing a verdict. It now scales like the writer's `writeTokens`, floor 16,000, ceiling
      32,000.
- [x] **S3, the docs say which chunk a quote belongs to.** `research.md` states that a quote is
      stored against the chunk that holds it, that a quote in none is dropped, and that the
      reviewer reads the evidence rather than the rendered footnote lines.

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

- **The eval run (S4) is a paid API run.** The operator pre-approved paid runs on 2026-12-15 and the
  cap is `MAX_COST=3`; if the dry-run estimate exceeds it, stop and report the estimate rather than
  raising the cap.

### Out of scope

- Rewriting stored evidence rows for old jobs.
- A per-constituent locator or span.
- Changing the read budget (T101's weight note and the read window stay as they are).
- The writer prompt: it already receives the full evidence block, which is what the reviewer is now
  given too.

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Store a quote against the chunk that holds it. | `f5524e5` |
| S2 | Hand the reviewer the evidence the writer had. | `172a736` |
| S3 | Describe which chunk a quote belongs to. | `e6f237c` |
| S4 | Size the review budget from the prompt it reads. | — |
| S5 | Record the eval run the review prompt bump needed. | — |
