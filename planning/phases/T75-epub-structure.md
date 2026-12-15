# T75 — EPUB structure

**Status**: Pending
**Feature**: F13
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: —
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

The task therefore begins with a survey that prints every book's shape, so the fix is proved
against the whole corpus rather than the three books that happened to be looked at.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-09 | created | — | Pending | from the F13 intent | |
| 2026-12-15 | revised | Pending | Pending | Extended for the single-spine-document class and the deletion defect; the shape survey added as S1 | |

## Requirements

- [ ] **S1, the survey.** One command reads a manifest or a directory of EPUBs through the real
      extraction path and reports each book's shape: one row per book, its class, and the
      numbers behind the signal. It writes no document, needs no server and no database, and
      contacts no network from a test. A test asserts its section count equals
      `len(Extract(...).Sections)` for every fixture, so it cannot drift from the importer. It
      reports the classes and counts in the F13 intent, and exits non-zero only for a shape a
      reader cannot cite — never for a book that is genuinely one section.
- [ ] **S2, no book loses its text.** A document is never replaceable with an empty chunk list.
      Ingest refuses it as a failed item, and a bare `Section N` path stops being classified as
      apparatus. A test re-imports a book whose sections are all bare and finds it still
      chunked; today the same input yields zero chunks.
- [ ] **S3, the TOC is read.** The EPUB 3 navigation document or the NCX is parsed, and a spine
      document takes its title from the TOC entry that points at it. Hrefs resolve against the
      navigation document's directory first, then the package document's, and are
      percent-decoded: 2 EPUBs in this corpus write them relative to the nav, 102 and 244
      entries, and 2 percent-encode a space.
- [ ] **S4, a single-document book is split by the ladder.** When one spine document holds most
      of the book, split it on the first signal that exists: internal headings, then resolvable
      TOC fragments to anchors, then numbered paragraph titles. A book with none of the three
      stays one section and the import says so. Measured across the 15 single-document EPUBs:
      **3** split by headings, **3** by numbered paragraph titles, **0** by TOC fragments alone
      (the 3 that have them also have headings), and **9** have no signal. The paragraph rung's
      exact conditions, the three-level nesting (`CHAPTER` marker, then arabic parts, then roman
      sections), and the corpus-wide measurement that it splits no apparatus document are in the
      F13 intent; the constants carry that count beside them.
- [ ] **S4a, the paragraph rung is proved against its two false friends.** A footnote list and a
      table of contents are both runs of `N.` paragraphs. Tests must show all three: a numbered
      note list produces no split (*A Dying Colonialism* has 45 such notes); a TOC section
      produces no split (36 apparatus-titled spine documents, 0 split); and a genuine two-level
      outline nests rather than flattens (*Orientalism* gives 3 parts and 12 sections, not 12
      flat sections).
- [ ] Front matter is not searchable content: a TOC, a copyright page, a publisher blurb and an
      Internet Archive notice are excluded. Title-based, following `nonProseTitles`: a title has
      to name apparatus explicitly to be dropped.
- [ ] `extractorVersion` is bumped in the same commit as the adapter change.
- [ ] A re-import rewrites the affected rows and does not report them `unchanged`.

## Tests to add

- `TestSurveyReportsOneSectionBook`, `TestSurveyAgreesWithExtract`,
  `TestSurveyReportsPagePerFile`, `TestSurveyReportsNavInSpine`, `TestSurveyReportsBareLabels`,
  `TestSurveyExitCodeIgnoresOneSectionBook`, `TestSurveyResolvesNavRelativeHrefs` — S1.
- `TestImportRefusesEmptyChunkList` — a document whose every section is apparatus is a failed
  item, not a stored document with no chunks.
- `TestBareSectionPathIsChunked` — a book whose sections are all `Section N` still chunks; this
  fails today, and it is the regression guard for the deletion defect.
- `TestExtractEPUB_navTitles` — a fixture EPUB whose spine documents carry no heading takes its
  titles from the nav document.
- `TestExtractEPUB_ncxTitles` — the same for an EPUB 2 NCX.
- `TestExtractEPUB_navRelativeHrefs` — a TOC whose hrefs only resolve against the nav's
  directory, and one whose hrefs are percent-encoded.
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

## Verify commands

```bash
go -C backend test ./corpus/ -run 'TestSurvey' -v
go -C backend test ./corpus/ -run 'TestExtractEPUB_' -v
go -C backend test ./ingest/ -run 'TestImportRefusesEmptyChunkList|TestBareSectionPathIsChunked' -v
go -C backend run ./cmd/tributary-cli corpus survey --help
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

## Out of scope

- Chunking. Boundaries are section-bounded today and this task does not change them, except
  that the chunker must stop discarding a bare-path section.
- Retrieval, ranking and evaluation.
- The two page-per-file EPUBs, one page per spine document with no headings at all. They need a
  merge by TOC or by running head, which is a different mechanism from the ladder.
- PDF books. Their structure is already mapped from headings.
- Attribution of reproduced text, which is T76.

## Execute model recommendation

Any capable model for S1 and S2; S3 and S4 need care with fixtures, and the risk is in the
fixture rather than the code.
