# T105 — The citation card says where and why

**Status**: Closed
**Feature**: F13
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T104
**Next**: T77
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a report cites a passage → the card names the chapter first, shows the claim it was
quoted for, and points to the source.

`CitationPopover.vue` is re-ranked around the chapter: publication is demoted to a footer
line, and the path splits into part and chapter. `CitationChip.vue` and
`frontend/src/components/ai-elements/inline-citation/` are deleted — nothing outside
`CitationChip.test.ts` uses them, and two components doing one job is drift.

The claim is a new `claim` string on the citation payload, built from
`research_evidence.note` on the report path and from the verified sentence around each
marker in `backend/clarify`. It reaches `research/conversation.go`, `research/compile.go`,
`openapi.yaml` and `frontend/src/lib/api.ts`.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | Written from the F13 intent's T105 slice | |
| 2026-12-16 | closed | Pending | Closed | Claim carried on report and clarify paths, popover re-ranked, duplicate components deleted; verify passed | |

## Requirements

- [x] The citation payload carries a `claim` string on both the report and clarify paths.
- [x] `CitationPopover.vue` is re-ranked around the chapter with publication in a footer
      line and the path split.
- [x] `CitationChip.vue` and `frontend/src/components/ai-elements/inline-citation/` are
      deleted with no remaining references.
- [x] `backend/openapi.yaml` and `frontend/src/lib/api.ts` carry the claim.

## Tests to add

- Existing `CitationPopover.test.ts` cases pass.
- A new case asserts the claim and the split chapter render.
- A Go test asserts the server builds the claim from `research_evidence.note` and from the
  clarified sentence.

## Verify commands

```bash
go -C backend test ./research/ ./clarify/ ./api/ -v
make web-test
make verify
```

## Risks / pitfalls

- A model-written summary would be a second, unreviewed claim; the claim comes from server
  facts.
- The current payload returns `sections` by section text; do not duplicate full text into
  the citation payload.

## Out of scope

- A new citation route.
- Changes to retrieval or evaluation.

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
