# T76 — Change the research method on a finished turn

**Status**: Pending
**Feature**: F11
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T69
**Next**: T77
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: every finished turn in a thread exposes a method chooser for the next turn,
letting a reader switch between Simple Retrieval and the research methods while
carrying the right continuation context and showing the new method's options and
submit label before submitting.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-21 | created | — | Pending | stub from the confirmed F06/F11 intent | |

## Requirements

- [ ] A method chooser appears on every finished turn with the current method selected
      by default; switching sets the follow-up method and shows that method's
      continuation options without losing the reader's prompt.
- [ ] Moving from Simple Retrieval to a research method carries preserved works as
      focus works/context so the next report deepens the same answer; the dock explains
      the change and the submit button shows the new method's label.
- [ ] Switching methods resets or reconciles continuation options (aims, compare pair,
      focus works) and handles methods whose requirements the turn cannot satisfy (e.g.
      Compare Sources needing two works, Build a Timeline needing a period).
- [ ] Continuation metadata records the method change; component/API tests cover
      switching in both directions, carried works, continuation options and metadata;
      `make verify` green.

## Verification

- `make verify` green; component tests for method chooser, continuation strip, carried
  context, submit label and metadata.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Captured from the F06/F11 intent; original idea content is preserved in the intent and this stub.
- Open questions to settle in execution planning: chooser placement (composer footer vs
  continuation strip vs method-label control); carried works scope (all listed vs
  selected); reset semantics; unmet method requirements; continuation metadata shape.
- `POST /v1/research` already accepts `method`, `follow_up_of`, and works.
