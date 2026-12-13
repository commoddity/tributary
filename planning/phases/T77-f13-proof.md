# T77 — F13 proof

**Status**: Pending
**Feature**: F13
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T76
**Next**: T78
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Path: the three named works are re-imported, each has a named chapter structure, no front matter
is retrievable, and a research report citing one of them shows a chapter name rather than a
positional label.

The three fixtures, and what each demonstrates:

| Work | Chunks | Bare `Section N` | Distinct paths | Shows |
| --- | --- | --- | --- | --- |
| *Unity and Struggle* | 505 | 505 / 505 | 22 | no titles at all |
| *My People Shall Live* | 263 | 263 / 263 | 99 | no titles at all |
| *Guerrilla Warfare* | 176 | 175 / 176 | 167 | over-fragmentation, plus front matter as content |

*Guerrilla Warfare* is the single best fixture: it shows all three defects at once, including an
Internet Archive notice and a publisher blurb imported as numbered sections.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-09 | created | — | Pending | from the F13 intent | |

## Requirements

- [ ] Re-importing the three named works leaves **zero** bare `Section N` paths.
- [ ] No table of contents, copyright page or publisher blurb survives as searchable content.
- [ ] *Guerrilla Warfare* has a plausible chapter count rather than 167 distinct paths for 176
      chunks.
- [ ] A research report citing any of the three resolves to a name a reader recognises.
- [ ] The re-import is shown to have rewritten the rows, not reported them `unchanged`.

## Tests to add

- `TestReimport_rewritesAffectedRows` — the fingerprint trap the corpus rules record: after a
  corrected rule, a re-run must rewrite rather than trust the `unchanged` counter.
- A count assertion that the proportion of bare-section paths in the corpus falls, with the
  before and after figures recorded.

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

## Out of scope

- Everything T71 and T72 do not cover.

## Execute model recommendation

Any capable model for the assertions; the manual re-import needs the operator.
