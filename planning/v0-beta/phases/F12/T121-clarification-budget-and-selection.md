# T121 — Clarification budget and passage selection

**Status**: Pending
**Feature**: F12
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T97
**Next**: T122
**Layer**: L4
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a clarification of a finished research report supplies every cited passage
the report used, in an order that puts the passages the question names first, and
the budget it reads them under is a decision recorded in code rather than the
current 16,000-token default. Today a follow-up can omit cited chunks because
`chat.context_budget_tokens` (default 16,000) cannot hold them; a measured run cited
fifty-seven chunks at a median of 377 tokens each, about 21,500 tokens, so roughly
forty fit and the rest are left out. The `Limit:` line names the omission today,
which is honest but not the goal. This task changes what a clarification reads and
records what it did; T122 measures whether the result is good enough, and T123
settles the disagreement shape.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-28 | created | — | Pending | stub from F12 Open item 1, folded in by the F12 grilling; F12's third pull request | |

## Requirements

- [ ] Passage selection is explicit and ordered: the cited passages the question
      names come first, then a search over the cited works uses whatever budget
      remains. The order is a named function with tests, not an incidental map
      iteration.
- [ ] The unit supplied is a decision, not a default: chunk body or parent reading
      unit, chosen and recorded in this task with the reason. If parent units are
      supplied, the count that fit is recorded per run.
- [ ] `chat.context_budget_tokens` is not changed by this task unless T122's
      measurement justifies it; the selection and ordering work first, so the
      measurement has something to measure.
- [ ] When any cited passage is left out, the stored answer keeps the server-appended
      `Limit:` line naming how many of the report's cited passages it read. The line
      is never model-generated and never suppressed by the model.
- [ ] A replay test proves a clarification with more cited passages than the budget
      holds reports the omitted count rather than silently dropping them, and that
      the passages the question names are the ones kept.
- [ ] Trace/debug records the supplied count, the omitted count, the unit supplied and
      the budget in force, so T122 can compare arms without guessing.

## Verification

- `make verify` green; replay tests cover the ordering, the omitted count and the
  `Limit:` line.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `harness.mdc` and `retrieval.mdc`. F12 Open item 1 states the goal: no
  valuable citation or context lost, and quality stays high.
- The corpus-chat measurement that favoured 16,000 over 64,000 used expanded sections
  on a whole-corpus question, which is a different passage set; do not carry that
  result over as if it settled this one.
- This task does not change the clarify prompt; that is T123.
