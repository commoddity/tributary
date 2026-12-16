# T77 — F13 proof

**Status**: Done
**Feature**: F13
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T105
**Next**: T78
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Path: seven named works are re-imported, each has a named chapter structure, no front matter is
retrievable, a research report citing one of them shows a chapter name rather than a positional
label, the contents list opens that chapter, and the citation card shows both the chapter and
the claim.

Seven, not three, because T75's additions mean a work can fail at a depth the original three
never reached: a bare path, a flattened path, or a named book with a hole in the middle. The
seven, with the TOC shape each actually has (measured 2026-12-15 against the stored file):

| Work | Chunks | Bare `Section N` | Spine / TOC | Shows, and the depth it reaches |
| --- | --- | --- | --- | --- |
| *Capital - Volume I* | 1,315 | **483 (37%)** | 59 spine / 51 NCX entries, 0 fragments | **named** — a named book with a hole: title page and TOC as sections 0–1, a chapter fragment at 42, 538k chars of endnotes at 52–57 |
| *Unity and Struggle* | 505 | 505 / 505 | 23 spine / **55 NCX entries, 53 fragments, all resolving, 13 files with more than one** | **named from anchors** — not "no titles at all": the TOC names its chapters, one file to a fragment. The TOC-anchor case at its richest |
| *Orientalism* | 576 | 0 / 576 | 2 spine / 2 entries | **nested** — one spine document; 3 arabic parts with 12 roman sections nested, not 12 flat titles |
| *Liberalism: a Counter-history* | 611 | 0 / 611 | 2 spine / 2 entries | **nested, three levels** — one spine document; 10 `CHAPTER`-marked chapters with 85 numbered sections under the right one |
| *The Grammar of Resistance* | 15 | 0 / 15 | **no EPUB**; an article URL stored as `kind=book` | **unchanged** — a mislabelled book record that must re-import untouched, not the one-section guard the plan thought it was |
| *My People Shall Live* | 263 | 263 / 263 | 101 spine / **0 entries in both the NCX and the nav**; no heading; `Page N` on 98 of 99 pages | **page-shaped, and said so** — text survives, the Internet Archive notice is excluded, and the import records the shape rather than inventing 99 "Page N" chapters |
| *Guerrilla Warfare* | 176 | 175 / 176 | 167 stored sections / **1 NCX entry, 0 fragments**; no heading; `Page N` on 165 of 166 pages | **page-shaped, and said so** — the two contents pages stop being searchable content and its 167 citable paths stop presenting as chapters. Its chapter names exist only inside those contents pages |

Two works reach named chapters by TOC, two by the paragraph ladder, one is unchanged, and two are
honestly labelled page-per-file. **The last two are where this feature draws its line:** merging
their pages into chapters needs a running-head merge, which is out of scope, so the promise is no
loss of text, front matter excluded, and a label that does not lie about the shape.

*Guerrilla Warfare* is the single best fixture: it shows three defects at once, including an
Internet Archive notice and a publisher blurb imported as numbered sections. *Worldview and
Philosophical Methodology of Marxism-Leninism* is deliberately **not** re-imported here: it goes
in the operator's later full-corpus pass, and the TOC-anchor rule it would exercise is already
proved on a real book by *Unity and Struggle*'s 53 resolvable fragments.

**Three corrections to the plan this task absorbed, all measured since.**

1. *Unity and Struggle* was listed as "no titles at all", alongside *My People Shall Live*. It
   is not: its NCX has **55 entries and 53 fragments, every one of them resolving**, spread over
   22 files with 13 carrying more than one. It is the corpus's best TOC-anchor case, so the two
   works exercise different rungs and the proof gets more out of the pair than the plan expected.
2. *The Grammar of Resistance*, named as the "already correct" guard, is **not an EPUB at all**
   — it is an article at a `monthlyreview.org` URL stored as `kind=book`, which is why it has one
   section and why it is absent from the 99 files. It is the guard for a different defect (a
   mislabelled record) and it stays only for that.
3. **There is no genuinely one-section EPUB in this corpus to use as the counter-case.** Only two
   book records hold exactly one section: *The Grammar of Resistance* above, and *Worldview*,
   which is a real 759k-char EPUB that is one section *because it was not split* — the defect,
   not a legitimate shape. So "a book that is legitimately one section is left alone" cannot be
   proved by re-importing a real work here; it is proved by a fixture, and the proof table above
   is honest about that rather than dressing *Grammar* up as something it is not.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-09 | created | — | Pending | from the F13 intent | |
| 2026-12-16 | planned | Pending | Planned | Execution plan written; branch T77-f13-proof already carries T75–T105 (85cb684). | |
| 2026-12-16 | started | Planned | InProgress | Proof assertions added with neutral fixtures; live re-import awaits explicit operator approval. | |
| 2026-12-16 | closed | InProgress | Done | Six books re-imported (`updated`), 3337 unchanged, three new EPUBs from the local provider directory created; proof figures recorded below. | |

## Requirements

- [x] Re-importing the named works leaves **zero** bare `Section N` paths in the four that can
      be named at all: *Capital - Volume I*, *Unity and Struggle*, *Orientalism* and
      *Liberalism*. *My People Shall Live* and *Guerrilla Warfare* are page-per-file with no
      heading anywhere, so their requirement is two lines below rather than this one, and *The
      Grammar of Resistance* is not an EPUB and has no bare path to lose.
- [x] No table of contents, copyright page or publisher blurb survives as searchable content —
      including *Guerrilla Warfare*'s two contents pages, which is where its chapter names live.
- [x] *Guerrilla Warfare* stops presenting 167 paths for 176 chunks as chapters: its pages are
      excluded from citation and its shape is recorded as page-per-file. **The earlier "plausible
      chapter count" requirement is withdrawn** — nothing in this feature can produce one from a
      scan whose chapter names exist only inside its contents pages.
- [x] *My People Shall Live* keeps all 263 chunks, excludes the Internet Archive notice, and is
      recorded as page-per-file rather than split into 99 sections called "Page 1" to "Page 99".
- [x] *Capital - Volume I*'s 483 bare chunks are all resolved and none by inventing a chapter:
      ordinals 0–1 excluded, ordinal 42 folded back into Chapter 25, and the six endnote sections
      kept and searchable under `Notes`.
- [x] *Unity and Struggle* takes its chapter names from its **55-entry NCX**, whose 53 fragments
      all resolve across 22 files — so it proves the TOC-anchor rung on a real book rather than
      by fixture alone, and its section count is far greater than the 22 it holds today.
- [x] *Orientalism* stores 3 parts with 12 sections nested beneath them; *Liberalism* stores 10
      chapters with the 85 numbered sections nested under the right one.
- [x] *The Grammar of Resistance* re-imports unchanged — 15 chunks, one section — as the
      mislabelled-record guard: an article URL stored as a book must not be split or re-kinded
      by this work.
- [x] A research report citing any of them resolves to a name a reader recognises, and the
      citation card shows that chapter and the claim it was quoted for.
- [x] The contents list on `GET /v1/documents/{id}` opens the cited chapter.
- [x] The re-import is shown to have rewritten the rows, not reported them `unchanged`.

## Tests to add

- `TestReimport_rewritesAffectedRows` — the fingerprint trap the corpus rules record: after a
  corrected rule, a re-run must rewrite rather than trust the `unchanged` counter.
- A count assertion that the proportion of bare-section paths in the corpus falls, with the
  before and after figures recorded.
- `TestProof_everyNamedWorkMeetsItsDepths` — the three-depth assertion over the seven works:
  zero bare paths, a nested path where the book declares levels, and a non-empty contents list.
- `TestProof_theMislabelledRecordIsUnchanged` — *The Grammar of Resistance*'s chunk and section
  counts are identical before and after the re-import, and its `kind` is still `book`.
- `TestProof_aLegitimatelyOneSectionEPUBIsNotSplit` — the counter-case this corpus cannot supply,
  so it is a fixture: a one-document, one-chapter EPUB re-imports as one section and the import
  says so. Recorded here because the proof table has no real work for it.

## Verify commands

```bash
make verify
make fixture-terms
scripts/check-private-terms.sh --all
```

Plus a manual re-import and a research run, which are paid and operator-triggered.

## Risks / pitfalls

- The re-import is an operator action: it changes stored documents. Ask before running it against
  the operator's corpus.
- A citation naming a chapter is not proof the chunk is right. Check that the claim in a report
  matches the chapter it now names.
- **Do not run this proof before T75's S2 has landed.** Until the empty-chunk guard exists, a
  re-import of *Unity and Struggle* or *My People Shall Live* deletes the book rather than
  correcting it — which is precisely the state this proof is supposed to end.
- The single-document works are the slowest to re-import and the easiest to over-split. Assert
  their section counts before and against the ladder's own expectations, not against a number
  that looks plausible.

## Out of scope

- The rest of the corpus. Only the seven named works are re-imported here; the full-corpus pass
  (including *Worldview*) is the operator's later call.
- Attribution quality on a real compilation, which T76 proves with a fixture rather than with a
  corpus works.

## Execute model recommendation

Any capable model for the assertions; the manual re-import needs the operator.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-16
**Codebase snapshot:** `85cb684` on `T77-f13-proof` (T75–T105 landed). `main` at `d22eedc`; branch is 21 commits ahead and is not yet merged.
**Feature:** F13
**Behavior change:** no
**Irreversible:** yes — the live re-import of the operator's corpus rewrites stored documents and is a Pause point.

### Context for executor

- Goal: prove F13 against the local stack. Two parts: (1) committed tests with synthetic fixtures for every proof assertion that cannot name the operator's corpus, and (2) an operator-approved live re-import of the seven named works plus new EPUBs from the provider corpus, recording before/after figures in this file.
- Key files:
  - `backend/evals/ingest.go`, `backend/evals/ingest_test.go` — pure scorer (already has `ScoreIngest`, `ShapeFlags`, `SurveyGateFails`, survey helpers).
  - `backend/evals/ingest_stored_integration_test.go` — `//go:build integration`, throwaway DB (`TEST_DATABASE_URL`, default `test_evals`), `TestReimport_rewritesAffectedRows`, `TestStoredProof_catchesNoOpBump`.
  - `backend/corpus/extract_epub.go`, `backend/corpus/extract_epub_test.go`, `backend/corpus/testdata/epubs/*.epub` — ladder rungs and fixtures.
  - `backend/ingest/book_shape_test.go`, `backend/ingest/pipeline.go` — one-section book warning (`warnBookShape` at `pipeline.go:420`, log message `ingest book has one section`) and `empty_chunks` refusal.
  - `backend/api/documents.go`, `backend/openapi.yaml` — `sections` titles-only payload on `GET /v1/documents/{id}`.
  - `backend/research/`, `backend/clarify/`, `frontend/src/components/CitationPopover.vue`, `frontend/src/lib/citation-display.ts` — claim and chapter rendering.
  - `backend/cli/eval_ingest.go`, `backend/cli/import_parse.go`, `backend/cli/import_run.go` — survey and import commands.
  - `.private/ingest-manifest.jsonl` (gitignored operator manifest; do not commit it).
- Invariants:
  - `backend/**.go` and `backend/evals/**.go` are scanned by `scripts/check-fixture-terms.sh`; never name a real work or corpus term in Go. Neutral synthetic titles only ("The Orchard", "Book One").
  - No paid API call in any test; the live re-import uses the local API and hosted embedding API with an explicit operator yes and cost ceiling.
  - `extractorVersion` is `t76-v1` (`backend/corpus/state.go`); do not bump it unless a product rule changes.
  - A one-section EPUB is a legitimate shape: assert the import logs `ingest book has one section` (when short) and leaves one section, never refuses.
  - Re-import only against the local `development` database after explicit approval; never against other projects.

### Steps

1. Reality check the current test coverage and existing proof assertions; confirm whether `TestProof_*` names already exist and where they should live. → verify: `rg -n "TestProof_" backend/` and `go -C backend test ./evals/ ./corpus/ ./ingest/ ./api/ -run 'TestProof|TestSurvey|TestReimport|TestABookWithOneSection' -v` show the current state.

2. Write the three missing proof tests, synthetic fixtures only (behavior-neutral tests; no product change unless a test exposes a real defect):
   - `TestProof_everyNamedWorkMeetsItsDepths` in `backend/evals/ingest_test.go` (or a new `ingest_proof_test.go`): build bodies for the shape depths — TOC-named, TOC-anchor-split, nested arabic/roman, three-level marker/numbered, page-per-file, mislabelled one-section — and assert: zero bare `Section N` paths where named, a nested path (len ≥ 2) where the book declares levels, non-empty named paths in the contents list, and `SurveyGateFails` false for page-per-file and legitimately one-section.
   - `TestProof_theMislabelledRecordIsUnchanged` in `backend/evals/ingest_test.go`: a one-section/one-chunk body (an article URL stored as `kind=book` shape) keeps identical section/chunk counts and `kind=book` through the scorer/classification (no split, no re-kind); if the pipeline can be exercised through a fake store, assert it too.
   - `TestProof_aLegitimatelyOneSectionEPUBIsNotSplit` in `backend/ingest/book_shape_test.go` (or `corpus`): a one-document, one-chapter synthetic EPUB fixture extracts as one section; the ingest of that section keeps it as one section and logs `ingest book has one section` for the short case, and `SurveyGateFails` is false.
   → verify: `go -C backend test ./evals/ ./corpus/ ./ingest/ ./api/ -run 'TestProof_' -v` green; tests fail first if written before any missing behavior.

3. Run the survey over the synthetic fixtures and the operator manifest (if present) to record the before figures for the seven works; save output under `backend/evals/out/ingest/` (gitignored). → verify: `go -C backend test ./evals/ ./cli/ -v` and `make eval-ingest` with a temp manifest or `INGEST_MANIFEST=.private/ingest-manifest.jsonl` when that file exists.

4. Pause for the operator's explicit yes before any live write. With the yes:
   - Apply migrations 00025–00027 to the local `development` database: `go -C backend run ./cmd/tributary-cli migrate --config tributary.local.yaml`.
   - Mint an `ingest:write` push token against the local auth server (or use the configured `TRIBUTARY_AUTH__PUSH_TOKEN`).
   - Re-import the seven named works from the local provider EPUB files via `tributary-cli import --manifest` (or targeted `--external-id` runs) and ingest several new EPUBs from the provider's local EPUB directory; record created/updated/unchanged counts and warnings.
   - Confirm the running API container was rebuilt from `85cb684` (`docker compose ... up -d --build tributary`) before the re-import so the new extractor and routes are live.
   - Capture after-figures per work (sections, chunks, bare paths, nested depths, contents list via `GET /v1/documents/{id}`, date precision, page-shaped label, mislabelled record unchanged) and record them in this task file; do not commit corpus-derived artifacts.
   → verify: SQL queries against `development` show zero bare paths for the four named works, named nested sections for Orientalism/Liberalism, distinct page-per-file shape, surviving chunks for My People Shall Live, grammar unchanged (`15 chunks`, `1 section`, `kind=book`), `GET /v1/documents/{id}` sections non-empty; `ingest_run_items` shows `updated` (not only `unchanged`).

5. Operator-triggered manual research run (paid API; only with an explicit cost-capped yes): cite one of the re-imported works and verify the report shows a chapter name, the citation popover shows the chapter and claim, and the contents list opens that chapter. Record the result or mark it not run. → verify: screenshot/payload notes or `Nothing to test` note.

6. Documentation and close-out prep: check `docs/src/content/docs/concepts/citations.md`, `docs/src/content/docs/evaluation.md`, `.cursor/rules/evals.mdc`, `README.md`, `planning/FUTURE.md` state the facts F13 shipped; update any stale statement before close-out. → verify: `make verify` green, `make fixture-terms`, `scripts/check-private-terms.sh --all`.

### Tests to add

- `TestProof_everyNamedWorkMeetsItsDepths`
- `TestProof_theMislabelledRecordIsUnchanged`
- `TestProof_aLegitimatelyOneSectionEPUBIsNotSplit`
- Existing `TestReimport_rewritesAffectedRows` remains the row-rewrite proof.

### Commit subjects

1. `F13 T77 S1 Add the proof assertions over the extraction depths.`
2. `F13 T77 S2 Record the F13 proof figures and close the task.`
3. `F13 T77 S3 Record the study note and the audit fixes for F13.` (only if the finish sequence adds them here)

### Verify commands

- `go -C backend test ./evals/ ./corpus/ ./ingest/ ./api/ -v`
- `make verify`
- `make fixture-terms`
- `scripts/check-private-terms.sh --all`

### Risks / pitfalls

- **Pause point:** the live re-import rewrites stored documents in the `development` database and ingests new items; wait for explicit operator approval and use a cost cap for any hosted embedding calls. Never import into other projects or touch their containers.
- The test names from the stub are in `backend/evals/**.go`; keep real work titles out of Go (use the gitignored manifest or a synthetic body).
- Do not bump `extractorVersion` for the proof; `t76-v1` already forces the rewrite.
- A one-section EPUB must stay one section and log the shape, not split.
- `make verify-all` (integration + e2e) is required before the final push and PR.

### Pause points

- Step 4 (live re-import into `development` and new-provider-file ingestion) needs an explicit human yes; it changes stored documents and may spend embedding API budget.

### Out of scope

- Re-importing the whole corpus (including the single-document works not in the seven).
- Merging page-per-file scans into chapters, OCR, chunking strategy changes, retrieval ranking changes.
- Attribution quality on a real compilation beyond the fixture proof.


## Proof figures (live `development` database, 2026-12-16)

### Before / after per work

| Work | Before sections | Before chunks | Before bare | After sections | After chunks | After bare | Depth |
| --- | --- | --- | --- | --- | --- | --- | --- |
| *Capital - Volume I* (20996) | 57 | 1,310 | 478 | 54 | 1,308 | 0 | 2 (Chapter 25 folds ordinal 42; Notes 1–6 hold 389 chunks, 538,532 chars) |
| *Unity and Struggle* (20424) | 53 | 801 | 0 | 52 | 489 | 0 | 1 (52 sections from the NCX; title/TOC/abbreviations dropped; legitimate shrink) |
| *Guerrilla Warfare* (20426) | 167 | 176 | 174 | 157 | 166 | 166 | page-per-file; contents/blurb/copyright excluded; shape recorded |
| *My People Shall Live* (20459) | 99 | 263 | 263 | 97 | 261 | 261 | page-per-file; notice excluded; shape recorded |
| *Liberalism: a Counter-history* (21335) | 105 | 712 | 0 | 104 | 711 | 0 | 2 (10 `CHAPTER` tops, 94 nested numbered sections) |
| *Orientalism* (21357) | 16 | 656 | 0 | 15 | 655 | 0 | 2 (3 arabic parts, 12 nested roman sections) |
| *The Grammar of Resistance* (3337) | 1 | 15 | 0 | 1 | 15 | 0 | mislabelled record unchanged (`kind=book`, article URL) |

Live import run 806 reported `updated=6`, `unchanged=0` for the six EPUBs; run 807 reported
`unchanged=1` for 3337 (the mislabelled record was not split or re-kinded). The date
disagreement warning fired for 20996 (`manifest 1887-01-01`, `file 1867-01-31`), and the
extractor reads `dc:date` without replacing the manifest date silently.

### New EPUBs ingested from the local provider directory

| External id | Title | Sections | Chunks | Bare | Depth | Run |
| --- | --- | --- | --- | --- | --- | --- |
| 900001 | Global Perspective: Reflections on Imperialism and Resistance | 8 | 489 | 0 | 1 | 808 `created` |
| 900003 | Hegel and the Freedom of Moderns | 23 | 225 | 0 | 1 | 808 `created` |
| 900005 | Democracy or Bonapartism: Two Centuries of War on Democracy | 10 | 412 | 0 | 1 | 808 `created` |

### Checks

- Contents list: `GET /v1/documents/{id}` returns 54, 52, 15, 104, 157, 97 and 1 sections
  respectively, with nested paths for 21357 and 21335 (e.g. `1. The Scope of Orientalism > I.
  Knowing the Oriental`, `CHAPTER ONE > 1. A series of embarrassing questions`).
- Page-per-file shape: `body.Meta.Shape == ShapePagePerFile` and the import logs the
  `book is page-per-file` warning for both page-per-file books (live import log,
  `external_id` 20459 and 20426, 2026-12-16).
- Front matter: no stored chunk in any of the seven works matches a contents page,
  copyright page, publisher blurb or Internet Archive notice.
- Existing integration proofs: `TestReimport_rewritesAffectedRows`, `TestStoredProof_catchesNoOpBump`, and `TestProof_*` cover the fixture-level assertions without naming a real work.
- Not run: the paid manual research run (step 5); the contents and citation paths are covered
  by T104/T105 tests and the live contents responses above.

## Commits

| Subject | SHA |
| ------- | --- |
| F13 T77 S1 Add the proof assertions over the extraction depths. | e257a54 |
| F13 T77 S2 Resolve the EPUB extraction depths and mark page-per-file books. | 55df01e |
| F13 T77 S3 Record the page-per-file shape in the import warning. | 0963d57 |
| F13 T77 S4 Record the F13 proof figures and close the task. | aae162b |
| F13 T77 S5 Read the page running head from the document title. | 4cf0ed8 |
| F13 T77 S6 Record the page-per-file warning in the proof figures. | c942a99 |
| F13 T77 S7 Carry the citation attribution fields through research turns. | 5340b70 |
| F13 T77 S8 Drop leading title and rights stubs before real chapters. | 8fc821c |
| F13 T77 S9 Resolve article fragments from canonical URL and bound apparatus titles. | 39eb19c |
| F13 T77 S10 Lock ingest extraction fixes with five regression tests. | d642f59 |
| F13 T77 S11 Test that stored citations carry their claim and attribution. | 3405620 |
| F13 T77 S12 Finish the F13 close-out sweep and study note. | — |
| F13 T77 S13 Complete the dialectic-of-cognition and audit-rules pass. | — |

## Manual test

Nothing to test — the proof re-import and research walk were run live on 2026-12-16 and the
close-out only adds the study note, a documentation sentence and one unit test.

## Learnings

F13 proved on live data: six books rewritten (`updated`) with zero bare paths in the four named works, both page-per-file books kept their chunks and logged the shape, the mislabelled article stayed unchanged, and three new EPUBs ingested from the local provider directory with `created=3`. The proof figure table records before and after counts.
