# T06 — Enforce the monthly cap per subject

**Status**: Pending
**Feature**: F01
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T05
**Next**: T07
**Layer**: L4
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a subject hits their own monthly cap without affecting another subject. The
monthly cap is evaluated per subject per month instead of the instance-wide sum.
`ReserveUsage` filters settled spend and outstanding reservations by the request's
subject, research job creation checks the owner's own spend and outstanding
reservations, and the admin spend view reports per-subject spend. The limits UI is
reviewed with no new pages.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F01 intent | |

## Requirements

- [ ] `SumMonthlySpend`, `SumOutstandingReservations` and the `ReserveUsage` guard filter
      on the request's subject; two subjects each get their own monthly cap and one
      subject's spend never counts against another's.
- [ ] Research job creation checks the owner subject's own monthly spend and outstanding
      reservations rather than the instance-wide sum.
- [ ] Admin spend read returns per-subject spend (and instance totals where the screen
      already shows them), and the limits UI is reviewed without adding pages.
- [ ] A concurrency test proves two concurrent over-cap requests for the same subject
      cannot both pass a cap that admits one; `make sqlc` regenerates any changed query.
- [ ] Existing ledger behavior tests updated for per-subject semantics; `make verify` and
      `make test-integration` green.

## Verification

- `make verify` and `make test-integration` green against the local Compose DB.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- `backend/database/queries/usage.sql` has the three subject-unscoped sums; changing
  their signatures ripples through `sqlc`, `store/usage.go`, `store/research.go` and the
  admin `UsageReader` adapter.
- Keep the row-level guard atomic in `ReserveUsage` — the check and insert stay in one
  statement so the concurrency guarantee holds after the subject filter is added.
