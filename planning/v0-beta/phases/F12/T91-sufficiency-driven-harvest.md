# T91 — Sufficiency-driven harvest and active review gap rounds

**Status**: Pending
**Feature**: F12
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T90
**Next**: T92
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: harvest continues or stops based on whether each sub-question's evidence is
sufficient, and a review round's `gaps` actually trigger a targeted harvest. Today
`DefaultHarvest()` runs each sub-question for `MaxToolCalls = 3` turns regardless
of what was found, and `DefaultReviewCaps()` / `research.gap_round_cap` default to
0, so the already-implemented `Reviewing → Harvesting` path (`reasonReviewGaps`,
`TargetedHarvest`) never fires unless an operator raises the cap. A later
literature-review run confirmed that path stayed dead: the reviewer named gaps,
including missing evidence from a self-described cohort the question asked about,
and the job went `reviewing → writing → done` with spend well under budget. A
sub-question that asks what a named group held is not answered by a passage that
only reports another author's view of that group.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-25 | created | — | Pending | stub from the confirmed F12 intent | |
| 2026-12-27 | amended | Pending | Pending | later run: gap rounds stayed off; reported-speech passages do not make a named-group sub-question sufficient | |

## Requirements

- [ ] `research.gap_round_cap` defaults to a small positive value (for example 1)
      in `backend/config/config.go`; the existing cap, `research.rewrite_round_cap`,
      the job budget and wall-clock bound still apply, and setting the key to 0
      restores the old behavior. **The default moves only after the gate below
      passes**: a capped paired eval on the restored corpus shows the judged quality
      improves. If it does not improve, the default stays 0 and the measurement is
      recorded as the reason, with the wiring and sufficiency signal still shipped.
- [ ] The gate measurement: a paired run over the operator's restored corpus,
      same questions, one arm at `gap_round_cap: 0` and one at `1`, under one
      explicit cap, reporting judged quality and per-method spend side by side. Its
      spend is recorded and the result is written into T97's proof, naming which
      meter the figures came from.
- [ ] When the reviewer emits `gaps` and the gap cap allows it, the service runs a
      targeted harvest (`TargetedHarvest`) for the gaps, then re-writes and
      re-reviews as the state machine already permits; gaps that have used the cap
      are reported in `unresolved` as today.
- [ ] Harvest records a per-sub-question sufficiency signal: the read stage can
      return whether the kept evidence answers the sub-question, or an equivalent
      deterministic check, so a sub-question with thin evidence (e.g. one kept
      passage below a threshold) may use one extra bounded turn or be marked
      thin/unanswered for the report. The `MaxToolCalls` ceiling remains the hard
      bound and scoped sub-questions keep their existing cap. Do not raise the
      default `MaxToolCalls` in this task; decision 2 measures that by eval first.
- [ ] A sub-question whose text asks what a named group, tradition or cohort held
      is not sufficient when every kept passage only reports another author's
      view. The sufficiency signal stays false, the extra bounded turn may run,
      and the report may mark the sub-question thin. The check is domain-agnostic:
      it looks at reported-speech wording and the sub-question, not at a stored
      list of groups.
- [ ] The sufficiency signal is additive to stored outcomes (e.g. a harvest
      finish reason/flag) without breaking existing replay fixtures; a sub-question
      already finished for the same text is still skipped on resume.
- [ ] Trace/debug output records gap rounds and sufficiency decisions clearly
      enough to tell why a harvest kept searching or stopped.
- [ ] Tests: a fake reviewer returning gaps drives a second harvest round when
      `gap_round_cap` is positive and stops when it is 0; a thin first turn adds
      one bounded follow-up turn (never exceeding `MaxToolCalls`); budget
      exhaustion stops gap rounds; the full review-gap loop still terminates.
      A named-group sub-question whose only kept quote is reported speech stays
      insufficient and may take the extra bounded turn.

## Verification

- `make verify` green; fake models and fake retriever only.
- Unit tests cover the default config value, the gap-round transition, the
  sufficiency extra-turn bound and the zero-cap restoration.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `harness.mdc` and `go.mdc`. See `backend/research/harvest.go`
  (`TargetedHarvest`, `gapIDForReviewPass`, `DefaultHarvest`),
  `backend/research/state.go` (`ReviewCaps`, `AllowedWithCaps`) and
  `backend/research/service.go` (`reviewStep`, `reasonReviewGaps`).
- The gap loop is already wired in `reviewStep`; keep its branch conditions
  coherent with the raised default and add tests rather than rewriting the
  state machine.
- Docs: update the configuration reference and research concepts page where
  `research.gap_round_cap`'s default and the harvest turn behavior are stated.
