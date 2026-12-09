# T72 — Per-section attribution

**Status**: Pending
**Feature**: F13
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T71
**Next**: T73
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

A section that reproduces another work records which work it reproduces.

The defect this exists for, measured: the four `Marxist-Leninist Reading Hub Curriculum` books
are stored as `kind=book` with authors empty or the publisher's name, and their section paths
carry **another work's chapter names** — `Chapter 13: Main Cases of Attempts at Raising Wages` —
because the compilation reproduces that work's text under its headings. A writer told "this is a
book, section Chapter 13" concludes, reasonably and wrongly, that it is reading the original.

Worse, the numbering collides. *Capital - Volume I* has its own `Chapter 13: Co-operation`, and
the compilation's chapter 13 is from a different work. Verified: the compilation's chapter text
appears nowhere in the *Capital* volume we hold, so the attribution cannot be recovered by
matching.

The general rule: **a passage inherits the authorship of the text it reproduces, not of the
container it sits in.** A compilation is one instance. So is an article quoting a primary text
for three pages, a review reproducing passages, and an anthology of one author's essays.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-09 | created | — | Pending | from the F13 intent | |

## Requirements

- [ ] A section carries an optional attribution: the work and author whose text it reproduces.
- [ ] The writer's evidence block names the reproduced work when a section has one, so a claim
      from a curriculum passage reads as the quoted author's words inside that curriculum.
- [ ] The reader-facing citation distinguishes container from source.
- [ ] `extractorVersion` is bumped, and a re-import is shown to rewrite the affected rows.
- [ ] The attribution is a fact the pipeline can check where possible: a section whose text
      matches another document's text closely is flagged rather than trusted to a manifest.

## Tests to add

- `TestWriterPrompt_namesTheReproducedWork` — an evidence row with an attribution prints it.
- `TestCitation_separatesContainerFromSource` — the rendered citation names both.
- `TestDetectReproduction` — a fixture whose section text is a near-copy of another document is
  flagged.

## Verify commands

```bash
go -C backend test ./research/ ./reading/ ./corpus/ -v
make verify
make fixture-terms
```

## Risks / pitfalls

- A manifest claim is a belief, not a fact. The corpus rules already record this pattern: an
  English-only corpus had to check the body rather than the export's `language` field.
- Do not name the operator's corpus in a test fixture. Public examples are written fresh about
  neutral, public-domain material.
- Detection that flags near-copies will flag quotations too. A long quotation is not a
  compilation, so the threshold has to be a share of the section, not an absolute length.

## Out of scope

- Deleting or merging duplicate documents. A magazine issue and a standalone essay both being
  present is a deduplication question, not an attribution one.
- Retrieval and evaluation.

## Execute model recommendation

A strong model for the attribution design; the detection threshold wants measured fixtures rather
than an invented number.
