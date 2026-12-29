# T112 — F14 proof

**Status**: Done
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
| 2026-12-29 | completed | InProgress | Done | `make verify-all` green; INDEX ✅ | |

## Requirements

- [x] Unit and integration proof: corrected cost formula, missing price
      row, chain order, empty trigger list, trigger pin, `key_missing`,
      and admin per-user pricing read.
- [x] Frontend proof: admin Spend section shows email, method split and
      job drill-down, and hides question text.
- [x] A fake or replay path shows a content-filter refusal completing
      without `plan_invalid`. A live refused question runs only with an
      explicit human cost cap.
- [x] Debug dump and eval report costs match the ledger for the proved
      jobs.
- [x] T111's recommendation is recorded. No payment surface exists.
- [x] Docs and OpenAPI match the chain, trigger list, price rows and
      admin pricing read.
- [x] `make verify-all` green.
- [x] Older `usage_events` rows that used the previous formula are named
      as a caveat if they were not repriced.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F14 T112 S1 Prove a planning refusal completes without a plan error. | a7626e31 |
| S2 | V0B F14 T112 S2 Record the study note for the pricing instrument. | a7e95b80 |
| S3 | V0B F14 T112 S3 Name the old meter as a caveat and clear the stale eval pointer. | a655ac46 |
| S4 | V0B F14 T112 S4 Record close-out for the pricing feature. | — |

## Verification

- `make verify-all` green: `make verify` (lint, tests, build, both term scans), the
  integration suite, 139 frontend files / 1608 tests, and 38 browser specs.
- `TestAPlanningRefusalCompletesWithoutPlanInvalid` was checked to fail for the right
  reason: with the fallback hop removed it reproduces
  `research: plan invalid: model: all providers failed: model: refused`.
- The claim check over `planning/v0-beta/learnings/F14.md` reported CLAIMS OK.
- `/audit-rules` left one `STALE` (a stale F12 pointer in `evals.mdc`, fixed here),
  two pre-existing `GAP` size findings, and one expected `PENDING_SCAFFOLD`.
- Observability: nothing to observe. F14 added no server, daemon or worker; the two
  admin reads are ordinary request paths whose failures already log through
  `admin`'s `internalError`/`providerError` with an operation and error class.
- Manual: admin modal per-user pricing view; one refused or
  trigger-listed question if a cost cap is approved.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Learnings

Nothing to capture beyond the study note. Three facts outlive this task.

**The proof that mattered was the one that failed before it passed.** The
planning-refusal test was written, then the fallback hop was removed to confirm it
reproduced the original `plan_invalid` error. A test for a fixed bug that was never
seen failing on that bug proves only that the code compiles.

**A study note's claims are checkable, and two were not.** The claim check found
every behavioural statement already covered, because each F14 slice wrote its test
first. The note's value is the map, not new coverage.

**An audit's findings are not all mine to fix.** The stale F12 pointer was a
one-sentence correction inside this feature's own subject area; the two size
findings predate F14 and are recorded, not acted on, because splitting a spoke is
a decision for a human.

## Notes

- Follow `private-material.mdc`. Proof fixtures stay neutral.
- This proof does not close F10, F12 or F13.
