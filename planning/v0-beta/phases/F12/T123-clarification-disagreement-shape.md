# T123 — Settle the disagreement shape in the clarify prompt and docs

**Status**: Pending
**Feature**: F12
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T122
**Next**: T124
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a clarification states a disagreement one way, chosen by T122's measurement,
and the clarify prompt, the citation docs and whichever surface draws the pair all
follow it. Today decision 10 asks for `Disagreement A:` / `Disagreement B:` closing
lines so the client can draw the report's pair component, while the 2026-12-27
gap-surface grilling chose to hide those lines and keep the same facts in the answer
body as ordinary sentences. That conflict is F12 Open item 2, and it is settled here.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-28 | created | — | Pending | stub from F12 Open item 2, folded in by the F12 grilling; decision 10 rewritten by whichever shape is chosen | |

## Requirements

- [ ] The chosen shape is recorded by rewriting F12's decision 10 in the intent, so
      the intent and the code agree rather than the intent describing the loser.
- [ ] The clarify prompt matches the chosen shape and its version is bumped. A prompt
      change needs the clarification eval under an explicit cost cap; T122's run is
      that eval and its result is cited rather than a new claim being made.
- [ ] If the closing lines go, the same facts appear in the answer body as ordinary
      sentences, and the report's pair component is not drawn for a clarification. If
      they stay, the client pairs them into the report's `contradictions` shape and
      the existing pair rules apply unchanged: a side with no citation, or two sides
      resting on the same passages or the same work, stays prose.
- [ ] The server-appended reduced-passage `Limit:` line stays visible until a follow-up
      reads every cited passage; once it does, this task states whether any remainder
      still needs a visible warning and where that statement lives.
- [ ] The citation docs describe what a reader actually sees, and a prompt test pins
      the chosen shape.
- [ ] Trace/debug records the prompt version, so a later run can be attributed to the
      settled shape.

## Verification

- `make verify` green; prompt test pins the shape; docs updated.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `harness.mdc` and `docs.mdc`. The gap-surface pull request did not change the
  clarify prompt; this task is where it changes.
- The `Limit:` line is server-appended and never model-generated; keep that property
  whichever shape wins.
