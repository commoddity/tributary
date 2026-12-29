# T122 — Measure clarification quality at the chosen budget

**Status**: Pending
**Feature**: F12
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T121
**Next**: T123
**Layer**: L6
**Behavior change**: no
**Irreversible**: no

## Description

Path: a capped paired measurement on the operator's restored corpus shows whether a
clarification that reads every cited passage keeps answer quality high. The arms are
the budget and the unit T121 made selectable, run over the same questions and the
same judge, with the spend of each arm recorded. The result decides two things that
are still Open: whether `chat.context_budget_tokens` changes, and which disagreement
shape T123 settles on.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-28 | created | — | Pending | stub from F12 Open items 1 and 2; the measurement that settles both | |

## Requirements

- [ ] The measurement states its cap before it runs, records the spend it used, and
      runs against a full restore of the production database chosen from the
      gitignored `.env.evals`; the eval target refuses a database with no documents.
- [ ] Arms are the same questions and the same judge, differing only in the budget
      and the unit T121 made selectable. Results report judged quality and per-method
      spend side by side, with the meter named.
- [ ] The result is written into T124's proof, including a flat or negative finding.
      A finding that a larger budget does not help is a valid result and is recorded
      as the reason the default stays where it is.
- [ ] The disagreement-shape decision is carried into T123: the measurement records
      which shape the paired runs used, so the choice T123 makes is the one that was
      measured rather than a separate guess.
- [ ] No code change is required by this task beyond what T121 exposes; if the
      measurement needs a flag, it is a documented operator flag, not a new default.

## Verification

- The recorded measurement exists under a gitignored eval path, with its cap, spend,
  arms and result.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `evals.mdc` and `private-material.mdc`. Question sets and bundles live under
  gitignored paths; tracked files never name the corpus.
- `tributary-cli eval compare` is not a paired A/B comparison (F12 Open item, already
  recorded); use the operator script T98 permits or extend it.
- This is the task that makes T123's choice measured rather than asserted.
