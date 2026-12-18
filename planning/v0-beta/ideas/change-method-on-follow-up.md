# Change the research method on a finished turn

**Status**: Idea sketch (not scheduled, not numbered)

## What

On every finished turn in a thread, let the reader change the research method to
any of the other methods for the next turn. A simple-retrieval answer could be
followed up as a Literature Review, Compare Sources or Build a Timeline; a
Literature Review could be continued as Simple Retrieval, and so on.

## Why

Today a follow-up inherits the method that produced the report. Simple Retrieval
is the clearest gap: a reader who gets a list of works often wants to turn that
answer into a deeper synthesis, a comparison, or a timeline, but must start a
new chat and retype the question. Changing method on any finished turn makes the
thread a continuous workspace rather than a one-way track.

## What exists today

- A finished report's follow-up inherits `method` from the newest report in
  `frontend/src/views/ChatView.vue` (`inheritedMethod`); the composer footer hides
  the Clarify / Research more choice for Simple Retrieval and labels its submit
  button "Retrieval".
- `FollowUpPanel.vue` shows method-specific context for the three research
  methods (still-open aims, compare pickers, focus works); Simple Retrieval has
  no strip and only the follow-up prompt.
- `POST /v1/research` already accepts `method`, `follow_up_of`, and works, so the
  backend contract for starting a follow-up under another method exists.
- Simple Retrieval keeps its retrieved works in the report payload/citations and
  the next turn receives the prior question and kept works as context
  (`backend/research/simple.go`).

## Sketch

- Always show a method chooser for the next follow-up on a finished turn, with
  the current method selected by default.
- Switching methods sets the follow-up's method and lets that method's own
  continuation options appear (for example, Compare Sources pickers or the
  timeline range) without losing the reader's prompt.
- When moving from Simple Retrieval to a research method, carry the retrieved
  works as focus works/context for the next turn so the report deepens the same
  answer rather than starting from scratch.
- Explain the change to the reader in the dock before they submit, and show the
  new method's label on the submit button.

## Open questions

- Should the method chooser live in the composer footer, inside the continuation
  strip, or as a small control next to the method label?
- Which works should be carried forward from Simple Retrieval by default: all
  listed works, or only the works the reader selects?
- Does changing method reset the continuation options (aims, compare pair,
  focus works) that belonged to the old method?
- What happens when switching to a method with requirements the turn cannot
  satisfy (for example Compare Sources needing two works or Build a Timeline
  needing a period)?
- How is the method change described in the report's continuation metadata?

## Related ideas

- [`styling-improvements.md`](styling-improvements.md) — composer and chrome polish.
- [`paragraph-preservation.md`](paragraph-preservation.md) — reader panel improvements.
