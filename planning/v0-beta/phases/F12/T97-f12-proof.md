# T97 — F12 proof

**Status**: Pending
**Feature**: F12
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T96
**Next**: —
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Path: the F12 pipeline enhancements are proved together on a local
literature-review run (or replay with fakes where model calls would be paid):
expanded passages reach harvest and writer, gap rounds fire on review gaps,
sufficiency extends thin harvests, a seeded vocabulary produces a split-sense
plan, relations appear with dispositions, the reviewer returns missed tensions,
the post-harvest checkpoint gates writing, and the evidence block is no longer
clipped at 2,000 characters. The proof also covers the later-run defects folded
into this feature: a reported-speech side is not stored as a contradiction, a
later narrower harvest quote does not erase an earlier span, the citation
highlight covers the passage the writer read, literature-review reports do not
repeat one marker on consecutive sentences, a false contradiction is refused,
and coverage shows kept quotes and harvest notes. End state `make verify-all`
green.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-25 | created | — | Pending | stub from the confirmed F12 intent | |
| 2026-12-27 | amended | Pending | Pending | proof includes later-run contradiction, quote, highlight, marker and coverage findings | |

## Requirements

- [ ] End-to-end or replay proof covering each F12 task with fake models and a
      fake retriever: parent text appears in read and writer prompts; a review gap
      triggers a targeted harvest round under the default config; a thin
      sub-question gets one bounded extra turn; a synthetic vocabulary seeds
      concepts/senses/relations; relations carry confirmed/refuted/not_reached
      dispositions; reviewer tensions route to rewrite or harvest; the
      post-harvest checkpoint, turned on for the proof, blocks writing until
      approved; a >2,000-char passage renders unclipped. The same proof shows a
      reported-speech contradiction side dropped, two harvest quotes from one
      chunk kept, the citation quote equal to the writer passage, no repeated
      literature-review marker on consecutive sentences, a both-can-be-true pair
      refused, and coverage carrying kept quotes and harvest notes. Follow-up
      jobs still skip the post-harvest gate.
- [ ] Config defaults and docs updated (`research.gap_round_cap`, checkpoint key,
      vocabulary key if any) in `docs/src/content/docs/reference/configuration.md`
      and the research concepts page; `tributary.template.yaml` reflects new keys.
- [ ] OpenAPI updated for additive fields/endpoints; `TestRoutesMatchSpec` green.
- [ ] Run the version-guarded migration path (`make db-migrate` or equivalent)
      and `make sqlc-check`; migration down path verified on a scratch DB.
- [ ] Confirm fixture-term/private-term scans pass and no domain vocabulary exists
      in tracked files.
- [ ] `make verify-all` green.

## Verification

- `make verify-all` green; manual proof recorded.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `harness.mdc`, `security.mdc` and `database.mdc`; close-out applies
  `planning/checklists/definition-of-done.md`.
- F12 is independent of F09/F10/F11; its proof does not require a public VPS.
