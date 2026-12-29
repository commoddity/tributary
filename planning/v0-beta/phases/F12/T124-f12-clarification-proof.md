# T124 — F12 clarification proof

**Status**: Pending
**Feature**: F12
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T121, T122, T123
**Next**: —
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Path: the clarification work is proved on a local report follow-up against the
restored corpus, under a recorded cap. The proof shows that a clarification of a
finished report reads every cited passage the report used, in the order T121
implements, that the measured run of T122 is recorded with its cap and spend, that
the settled disagreement shape of T123 is what a reader sees, and that the
`Limit:` line still names any omission that remains. It closes F12's Open items 1
and 2 with evidence rather than an assertion, and it records any item left open.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-28 | created | — | Pending | third F12 pull request's proof task | |

## Requirements

- [ ] Manual proof on a local report follow-up: every cited passage the report used
      is supplied, the passages the question names come first, the `Limit:` line
      reports zero omissions or names the remainder with its reason.
- [ ] T122's measurement is referenced with its cap, spend, arms and result, including
      a flat or negative finding if that is what it found.
- [ ] The chosen disagreement shape is visible in the answer the reader gets, and the
      citation docs match it.
- [ ] F12's Open items 1 and 2 are marked settled in the intent, with the evidence
      named; any item still open is recorded with what would settle it.
- [ ] `research.job_budget_usd` and `chat.context_budget_tokens` are at whatever T90
      and T122 measured, or the close-out says why they are not.
- [ ] `make verify-all` green.

## Verification

- `make verify-all` green; manual proof recorded.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `harness.mdc`, `security.mdc` and `evals.mdc`; close-out applies
  `planning/checklists/definition-of-done.md`.
- This is F12's third pull request and the last of the feature; the two earlier ones
  are T90–T91 and T92–T98.
