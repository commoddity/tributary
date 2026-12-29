# T112 — F14 proof

**Status**: Pending
**Feature**: F14
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T105, T106, T107, T108, T109, T110, T111
**Next**: —
**Layer**: L8
**Behavior change**: no
**Irreversible**: yes

## Description

Path: F14 is proved together. A corrected bill matches a hand-computed
cache-hit fixture. A debug dump and an eval report print that bill. A
refused or trigger-listed question completes on the fallback chain with
no `plan_invalid` shown to the reader. The admin modal shows that user's
pricing. The recommendation from T111 is present. Live calls, if any,
run only under an explicit cost cap.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-27 | created | — | Pending | stub from the confirmed F14 intent | |
| 2026-12-29 | started | Pending | InProgress | proof test for a planning refusal, then the full gate | |

## Requirements

- [ ] Unit and integration proof: corrected cost formula, missing price
      row, chain order, empty trigger list, trigger pin, `key_missing`,
      and admin per-user pricing read.
- [ ] Frontend proof: admin Spend section shows email, method split and
      job drill-down, and hides question text.
- [ ] A fake or replay path shows a content-filter refusal completing
      without `plan_invalid`. A live refused question runs only with an
      explicit human cost cap.
- [ ] Debug dump and eval report costs match the ledger for the proved
      jobs.
- [ ] T111's recommendation is recorded. No payment surface exists.
- [ ] Docs and OpenAPI match the chain, trigger list, price rows and
      admin pricing read.
- [ ] `make verify-all` green.
- [ ] Older `usage_events` rows that used the previous formula are named
      as a caveat if they were not repriced.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F14 T112 S1 Prove a planning refusal completes without a plan error. | a7626e31 |
| S2 | V0B F14 T112 S2 Record the study note for the pricing instrument. | — |

## Verification

- `make verify-all` green.
- Manual: admin modal per-user pricing view; one refused or
  trigger-listed question if a cost cap is approved.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `private-material.mdc`. Proof fixtures stay neutral.
- This proof does not close F10, F12 or F13.
