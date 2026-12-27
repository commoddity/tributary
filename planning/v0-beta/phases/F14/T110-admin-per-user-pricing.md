# T110 — Per-user pricing view on the admin modal

**Status**: Pending
**Feature**: F14
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T106, T109
**Next**: T111
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: an admin opens the admin modal Spend section and reads each user's
pricing, not only a month-to-date dollar total. The current table keys
subjects by id and shows spend and in-flight reservations. The new view
lists each user by email with month-to-date cost, token split, cost by
usage kind and research method, provider/model mix, and route-reason
counts. Selecting a user shows that user's jobs. The view is
`admin:manage` only and carries no question text or corpus passage.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-27 | created | — | Pending | stub from the confirmed F14 intent | |

## Requirements

- [ ] An admin-only read returns per-user pricing for the current UTC
      month: email, `spend_usd`, outstanding reservations, uncached input
      tokens, cached input tokens, output tokens, reasoning tokens, cost
      by usage kind (`quick`, `research`, `utility`, `eval`), cost by
      research method, cost by provider and model, and counts of route
      reasons `trigger`, `refusal`, `pin` and `provider_error`.
- [ ] Selecting a user returns that user's jobs for the month: job id,
      method, corrected `spend_usd`, token split, and whether the job
      was fallback-pinned. The payload has no question text and no
      passage text.
- [ ] The admin modal Spend section renders the per-user table and the
      selected user's job list. Empty, loading, error and forbidden
      states are covered. The existing instance total and monthly-cap
      form stay.
- [ ] Users are shown by email. A subject id alone is not the label.
- [ ] `GET /v1/usage/me` still hides spend, cap and outstanding amounts
      from a non-admin caller.
- [ ] OpenAPI and the admin docs describe the new read. Register the
      route family in the spec test.
- [ ] Frontend tests cover empty spend, one user with a method split,
      job drill-down, and a non-admin refusal.
- [ ] DB integration test joins usage rows to research jobs for the
      method split.

## Verification

- `make verify` green; `go -C backend test ./api/ -run TestRoutesMatchSpec`
  passes.
- Admin modal Spend section exercised in the browser: open a user, read
  the method split, confirm no question text is shown.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `vue.mdc`, `accounts.mdc` and `security.mdc`. No new permission:
  the existing `admin:manage` guard stays.
- T110 depends on T106 for the corrected bill and T109 for route
  reasons. If T109 has not landed route reasons, the view still ships
  the cost breakdown and shows route counts as zero.
