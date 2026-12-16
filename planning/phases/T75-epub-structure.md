# T75 — EPUB structure

**Status**: Done
**Feature**: F13
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T103
**Next**: T76
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

An EPUB imports at its real structure: chapters named as the reader knows them, front matter
excluded, and no section left holding a positional label.

The EPUB reader parses the OPF spine and nothing else. When a spine document carries no
`<h1>`/`<h2>`/`<h3>`, the section is named for its position
(`if title == "" { title = fmt.Sprintf("Section %d", len(sections)+1) }`). Measured on the
local corpus: 2,550 of 37,846 book chunks (6.7%) carry a bare `Section N` path, across 34 of 150
books. `Guerrilla Warfare` has 167 distinct paths for 176 chunks; `Unity and Struggle` is
505 of 505 bare.

There is no table-of-contents parsing anywhere in the file: `nav` and `ncx` appear nowhere.

Two things were measured on 2026-12-15 that this task must handle, and neither is visible from
the bare-`Section N` count:

- **A whole book in one spine document.** 15 of 99 EPUBs keep ≥90% of their text in a single
  spine item. *Worldview and Philosophical Methodology of Marxism-Leninism* is one file with
  92 headings and 136 TOC fragments that resolve to anchors inside it; *Orientalism* is one
  file with no headings and 15 paragraph-level titles. Both are stored as 1–2 sections today.
- **A re-import would delete bare-section books.** `chunk.IsNonProse` treats a bare `Section N`
  path as apparatus, so `splitSections` drops those sections before chunking. Running today's
  extractor over the stored EPUBs yields **0 chunks for 2 books and 1 chunk for 3 more**, where
  the database holds 138–505. Ingest does not refuse an empty chunk list, so the re-import this
  task demands would replace those documents with empty ones.

The task therefore has a survey that prints every book's shape, so the fix is proved
against the whole corpus rather than the three books that happened to be looked at. That
survey is **T102**, sharing one scorer with the ingest eval rather than duplicating the walk;
this task consumes it, and T102's own file records what it reports.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-09 | created | — | Pending | from the F13 intent | |
| 2026-12-15 | revised | Pending | Pending | Extended for the single-spine-document class, the deletion defect and the date-precision defect. The shape survey moved to T102, which shares one scorer with the ingest eval | |
| 2026-12-16 | started | Pending | InProgress | S1-S4a implemented and verified | |
| 2026-12-16 | completed | InProgress | Done | S1 landed precision and nullable dates; S2 empty-chunk guard; S3/S3a TOC parsing and fragment splitting; S4/S4a single-document ladder, front matter drop, TOC range merge | |

## Requirements

- [x] **S1, a date stops claiming a day it never had.** Landed before S2: `published_at`
      gains a `date_precision` (`year` / `month` / `day` / `unknown`, defaulting to `day` so
      every stored row reads as it does today), the import stops copying `time.Now()` into
      `PublishedAt` when a source states no date (`document.go:56`), and a `published_at` later
      than the run that wrote it is refused by the contract and by the importer. Measured: 58
      books carry a year padded to 1 January, 78 carry a month padded to the 1st, and 6 carry the
      import clock to the second. The EPUB's own `dc:date` is read here too, against the
      manifest: of the 99 files 57 state no date, 12 a year, 9 the `0101-01-01` sentinel, and 11
      of the 33 that state a real date disagree with the stored one by more than a year —
      *Capital* I and II are swapped. Details and the order of the four steps are in defect 7 of
      the F13 intent.
      **The undated question is settled (F13 decision 17): an item with no stated date is
      stored, and its precision says `unknown`.** So `documents.published_at` becomes nullable
      and so does `chunks.filter_published_at` — the latter is written from the former with
      `Valid: true` (`store.go:263`), so it has to take its validity from whether a date exists.
      A date filter excludes an undated row, which is what a NULL comparison already does, and a
      test pins that rather than leaving it incidental.
      **It goes before S2** because a migration plus a contract change has the widest blast
      radius here, and because the undated decision had to land before anything re-imports. This
      letter is reused deliberately: the survey that held `S1` moved to T102 and no T75 commit
      ever used it, so nothing is renumbered.
- [x] **S2, no book loses its text.** A document is never replaceable with an empty chunk list.
      Ingest refuses it as a failed item, and a bare `Section N` path stops being classified as
      apparatus. A test re-imports a book whose sections are all bare and finds it still
      chunked; today the same input yields zero chunks.
- [x] **S3, the TOC is read.** The EPUB 3 navigation document or the NCX is parsed, and a spine
      document takes its title from the TOC entry that points at it. Hrefs resolve against the
      navigation document's directory first, then the package document's, and are
      percent-decoded: 2 EPUBs in this corpus write them relative to the nav, 102 and 244
      entries, and 2 percent-encode a space.
- [x] **S3a, a TOC entry that points inside a document splits it.** Naming a whole document is
      only half the rule, and the corpus says so: *Unity and Struggle*'s NCX has **55 entries
      and 53 fragments, all resolving, over 22 files — 13 of them carrying more than one entry,
      one carrying nine.** Titling the document from one entry would leave nine chapters as a
      single section named for the first of them. So an entry with a fragment becomes a section
      boundary within that document, at the anchor, in spine order. This is a different
      mechanism from S4's ladder and runs before it: a book whose TOC names its chapters never
      reaches the paragraph rung. Where a fragment does not resolve, fall back to titling the
      document rather than dropping it, and report the miss.
- [x] **S4, a single-document book is split by the ladder.** When one spine document holds most
      of the book, split it on the first signal that exists: internal headings, then resolvable
      TOC fragments to anchors, then numbered paragraph titles. A book with none of the three
      stays one section and the import says so. Measured across the 15 single-document EPUBs:
      **3** split by headings, **3** by numbered paragraph titles, **0** by TOC fragments alone
      (the 3 that have them also have headings), and **9** have no signal. The paragraph rung's
      exact conditions, the three-level nesting (`CHAPTER` marker, then arabic parts, then roman
      sections), and the corpus-wide measurement that it splits no apparatus document are in the
      F13 intent; the constants carry that count beside them.
- [x] **S4a, the paragraph rung is proved against its two false friends.** A footnote list and a
      table of contents are both runs of `N.` paragraphs. Tests must show all three: a numbered
      note list produces no split (*A Dying Colonialism* has 45 such notes); a TOC section
      produces no split (36 apparatus-titled spine documents, 0 split); and a genuine two-level
      outline nests rather than flattens (*Orientalism* gives 3 parts and 12 sections, not 12
      flat sections).
- [x] Front matter is not searchable content: a TOC, a copyright page, a publisher blurb and an
      Internet Archive notice are excluded. Title-based, following `nonProseTitles`: a title has
      to name apparatus explicitly to be dropped.
- [x] `extractorVersion` is bumped in the same commit as the adapter change.
- [x] A re-import rewrites the affected rows and does not report them `unchanged`.

## Tests to add

- **The survey's own tests moved to T102** and are listed there, not here:
  `TestSurveyReportsOneSectionBook`, `TestSurveyAgreesWithExtract`,
  `TestSurveyReportsPagePerFile`, `TestSurveyReportsNavInSpine`, `TestSurveyReportsBareLabels`,
  `TestSurveyExitCodeIgnoresOneSectionBook`, `TestSurveyResolvesNavRelativeHrefs`. They are
  named here only so a reader of this task knows where the survey's guarantees are proved.
- `TestImportRefusesEmptyChunkList` — a document whose every section is apparatus is a failed
  item, not a stored document with no chunks.
- `TestBareSectionPathIsChunked` — a book whose sections are all `Section N` still chunks; this
  fails today, and it is the regression guard for the deletion defect.
- `TestExtractEPUB_navTitles` — a fixture EPUB whose spine documents carry no heading takes its
  titles from the nav document.
- `TestExtractEPUB_ncxTitles` — the same for an EPUB 2 NCX.
- `TestExtractEPUB_navRelativeHrefs` — a TOC whose hrefs only resolve against the nav's
  directory, and one whose hrefs are percent-encoded.
- `TestExtractEPUB_tocFragmentSplitsWithinDocument` — one spine document carrying three TOC
  entries with resolvable fragments yields three sections named from the entries, in spine
  order; the fixture is the *Unity and Struggle* shape, where the TOC is richer than the spine.
- `TestExtractEPUB_unresolvedFragmentFallsBackToTitle` — an entry whose fragment is not in the
  document titles the whole document rather than dropping it, and the miss is reported.
- `TestExtractEPUB_singleDocumentSplitByHeadings`, `..._SplitByTOCAnchors`,
  `..._SplitByParagraphTitles`, `..._OneSectionWhenNoSignal` — the four rungs, one fixture each.
- `TestParagraphRungIgnoresFootnoteList` — 45 numbered notes, none of them ending in a full
  stop, produce no split. This is the fixture the caveat on this task was about.
- `TestParagraphRungIgnoresTableOfContents` — a spine document titled "Table of Contents" whose
  entries are an exact numbered run produces no split, because apparatus is excluded first.
- `TestParagraphRungNestsPartsAndSections` — arabic part titles with roman sections restarting
  at `I.` inside each part give 3 parts and 12 sections, not 12 flat sections.
- `TestParagraphRungIgnoresNumberedListInProse` — a numbered list inside body text does not
  become chapters: the items are followed by further list items, not by paragraphs of 400
  characters.
- `TestExtractEPUB_frontMatterExcluded` — a nav entry titled "Contents" or "Copyright" produces
  no section.
- `TestExtractEPUB_noTOCNoHeading` — a spine document with neither inherits its neighbour.
- `TestImportStoresThePrecisionTheSourceStated` — a manifest line stating a year stores
  precision `year` with 1 January, a month stores `month`, a full date stores `day` — S1.
- `TestImportNeverStampsTheClock` — an item with no stated date does not acquire the run's
  `time.Now()` as its `published_at`; today it does, at `document.go:56`. It is stored with a
  NULL date and precision `unknown` instead, and its chunk's `filter_published_at` is NULL too
  rather than being written `Valid: true` from a date that does not exist.
- `TestUndatedDocumentIsStoredAndSearchable` — an undated book imports, is retrievable by its
  text, and a date filter excludes it while an unfiltered search returns it, so "undated" reads
  as unknown rather than as absent-from-the-corpus.
- `TestImportRefusesAFutureDate` — a stated date after the run's clock is a refused item,
  through the contract and through the importer, from the manifest and from `dc:date` alike.
- `TestExtractEPUB_readsDCDate` — an EPUB whose OPF states `1867-01-31` yields that date and a
  file stating `1867` yields precision `year`; a file with no `dc:date` yields none rather than
  a guess.
- `TestImportWarnsWhenTheFileDisagreesWithTheManifest` — a manifest line a decade off the
  file's `dc:date` keeps the file's date and warns with both values, which is how the swapped
  *Capital* volumes surface.

## Verify commands

```bash
go -C backend test ./corpus/ -run 'TestExtractEPUB_' -v
go -C backend test ./ingest/ -run 'TestImportRefusesEmptyChunkList|TestBareSectionPathIsChunked' -v
go -C backend test ./ingest/ -run 'TestImportStoresThePrecisionTheSourceStated|TestImportNeverStampsTheClock|TestUndatedDocumentIsStoredAndSearchable|TestImportRefusesAFutureDate|TestImportWarnsWhenTheFileDisagreesWithTheManifest' -v
go -C backend test ./corpus/ -run 'TestExtractEPUB_readsDCDate' -v
make eval-ingest
make verify
```

## Risks / pitfalls

- The spine order is the reading order, not filename order. Do not sort by href.
- Endnotes are often separate spine documents with no heading. Merging them into the preceding
  chapter may be more honest than naming them; decide from a real fixture, not from the spec.
- A book with no TOC at all must still import. Falling back to a title is not a failure.
- **A missing title must never mean "drop the text."** The bare-path section was dropped because
  the chunker read the placeholder as apparatus, which was harmless only while those documents
  were chunked before that rule existed. Whatever the fix, the guard in S2 is what makes the
  next such mistake a failed item rather than a silent deletion.
- The split ladder stops at the first signal and does not combine rungs. A book that is
  genuinely one section stays one section; inventing chapters is the same defect as dropping
  them.
- Paragraph-title detection is the weakest rung: it will split a book on a numbered list item
  that ends with a sentence break. The signal needs a following paragraph long enough to be
  body text, and a fixture that proves a numbered list does not become chapters.
- The survey reports shapes; it must not become an import gate. The operator decides.
- **Precision cannot be inferred from the stored value.** 58 books are dated 1 January because
  their source stated a year, and *Capital - Volume I* is dated 1 January because someone typed
  the wrong year — the same value, two different claims. That is why S1 adds a column rather
  than a heuristic, and why a backfill of existing rows would encode a guess.
- **The clock fallback is load-bearing today, and removing it is what makes the two columns
  nullable.** `document.go:56` fills `PublishedAt` from `time.Now()` exactly so a manifest line
  without a date still validates against a `NOT NULL` column; 57 of the 99 EPUBs state no
  `dc:date` at all, so removing it without the nullable column would fail over half the corpus.
  F13 decision 17 settles the answer (store it, precision `unknown`), so S1 lands the removal
  and the two nullable columns in one commit — never the removal alone.
- **A future date has no single gate.** The contract and the corpus importer are separate
  writers of the column, and `dc:date` is a third. A test that only proves the contract refuses
  one leaves the EPUB path open, which is the path this task adds.

## Out of scope

- Chunking. Boundaries are section-bounded today and this task does not change them, except
  that the chunker must stop discarding a bare-path section.
- Retrieval, ranking and evaluation.
- **The four page-per-file EPUBs** — *Guerrilla Warfare* (165 of 166 pages), *The Thorn and the
  Carnation* (179 of 180), *My People Shall Live* (98 of 99) and *Strategy for the Liberation of
  Palestine* (75 of 76) — one HTML page per spine document, no heading anywhere, a `Page N`
  running head on almost every page. They need a merge by contents page or running head, which
  is a different mechanism from the ladder; naming 99 pages "Page 1" to "Page 99" would be
  `Section N` in a different word.
- PDF books. Their structure is already mapped from headings.
- Attribution of reproduced text, which is T76.

## Execute model recommendation

Any capable model for S1 and S2; S3 and S4 need care with fixtures, and the risk is in the
fixture rather than the code.

## Commits

| Subject | SHA |
| ------- | --- |
| F13 T75 S1 Give documents a date precision, nullable dates and TOC-driven EPUB chapters. | bdd9d44 |
| F13 T75 S2 Record close-out for the EPUB structure task. | — |

## Learnings

Routine implementation following the intent; the main care points were TOC href fallback resolution against the archive, keeping the empty-section guard from deleting bare-path books, and verifying the paragraph ladder against its footnote-list and numbered-list false friends.

## Manual test

1. Re-import an EPUB with the local stack (`go -C backend run ./cmd/tributary-cli import ...`) and inspect the stored document: sections are named from the TOC, front matter is absent, and undated books have `published_at = null` with `date_precision = unknown`.
2. Run `make verify`: lint, boundary, comment and unit tests pass.
