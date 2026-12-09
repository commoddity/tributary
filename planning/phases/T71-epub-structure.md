# T71 — EPUB structure

**Status**: Pending
**Feature**: F13
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: —
**Next**: T72
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

An EPUB imports at its real structure: chapters named as the reader knows them, front matter
excluded, and no section left holding a positional label.

The EPUB reader parses the OPF spine and nothing else. When a spine document carries no
`<h1>`/`<h2>`/`<h3>`, the section is named for its position
(`if title == "" { title = fmt.Sprintf("Section %d", len(sections)+1) }`). Measured on the
local corpus: 2,550 of 68,126 chunks (3.7%) carry a bare `Section N` path, across 34 of 150
books. `Guerrilla Warfare` has 167 distinct paths for 176 chunks; `Unity and Struggle` is
505 of 505 bare.

There is no table-of-contents parsing anywhere in the file: `nav` and `ncx` appear nowhere.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-09 | created | — | Pending | from the F13 intent | |

## Requirements

- [ ] An EPUB's navigation document (EPUB 3) or NCX (EPUB 2) is read, and a spine document
      takes its title from the TOC entry that points at it.
- [ ] A spine document with no TOC entry and no heading inherits the nearest preceding titled
      section rather than being named for its position.
- [ ] Front matter is not searchable content: a TOC, a copyright page, a publisher blurb and an
      Internet Archive notice are excluded. Title-based, following `nonProseTitles`: a title has
      to name apparatus explicitly to be dropped.
- [ ] `extractorVersion` is bumped in the same commit as the adapter change.
- [ ] A re-import rewrites the affected rows and does not report them `unchanged`.

## Tests to add

- `TestExtractEPUB_navTitles` — a fixture EPUB whose spine documents carry no heading takes its
  titles from the nav document.
- `TestExtractEPUB_ncxTitles` — the same for an EPUB 2 NCX.
- `TestExtractEPUB_frontMatterExcluded` — a nav entry titled "Contents" or "Copyright" produces
  no section.
- `TestExtractEPUB_noTOCNoHeading` — a spine document with neither inherits its neighbour.

## Verify commands

```bash
go -C backend test ./corpus/ -run 'TestExtractEPUB_' -v
make verify
```

## Risks / pitfalls

- The spine order is the reading order, not filename order. Do not sort by href.
- Endnotes are often separate spine documents with no heading. Merging them into the preceding
  chapter may be more honest than naming them; decide from a real fixture, not from the spec.
- A book with no TOC at all must still import. Falling back to a title is not a failure.

## Out of scope

- Chunking. Boundaries are section-bounded today and this task does not change them.
- Retrieval, ranking and evaluation.

## Execute model recommendation

Any capable model. The work is parsing and a fixture, and the risk is in the fixture, not the code.
