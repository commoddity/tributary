# T61 — Beta-feedback improvement skill

**Status**: Pending
**Feature**: F10
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T60
**Next**: T62
**Layer**: L6
**Behavior change**: yes
**Irreversible**: no
## Description

Path: the operator hands exported JSONL feedback to an improvement skill that reads the
latest state of the F05 research-quality skill, clusters repeated feedback patterns
separately from one-off opinions, challenges each tester's claim against the cited
passage and evidence, and labels every point confirmed, debatable or unsupported. It
proposes research-flow fixes only after explicit human approval and never fixes
automatically.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-18 | created | — | Pending | stub from the confirmed F10 intent | |

## Requirements

- [ ] The skill builds on the current `.cursor/skills/research-quality` (F05) and
      records which version of that skill it extends; it must be re-read at
      implementation time because the F05 skill may change.
- [ ] It reads exported JSONL bundles, separates repeated patterns from single opinions,
      and challenges each tester claim against the cited passage and evidence rather
      than accepting it at face value.
- [ ] Every feedback point is labelled confirmed, debatable or unsupported with its
      evidence; confirmed points lead to a proposed research-flow fix with a test.
- [ ] No fix is applied without explicit human approval; the skill stops at the proposal
      and records the approval gate.
- [ ] A fixture/dry-run test proves the report shape, critique labels and approval gate;
      `make verify` green.

## Verification

- `make verify` green; dry run against a synthetic neutral fixture.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `evals.mdc`, `private-material.mdc`; keep fixtures neutral and never use paid
  API calls in tests.
