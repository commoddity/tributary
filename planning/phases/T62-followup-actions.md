# T62 — Two follow-up actions

**Status**: Pending
**Feature**: F10
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T61
**Next**: T63
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: report → clarification → cited answer, and report → research further → new
report. After a report the composer is replaced by a **Follow-up** panel, its own
surface rather than a variant of the plan checkpoint: the checkpoint edits a plan
that has not run, and this continues from a report that has. The typed question
goes to whichever action is selected, and the choice is visible before typing,
because a clarification is a single model call and research further is minutes and
a job budget.

The panel is also where the reader aims the follow-up: the report's "Still open"
questions are tickable rows, focus works can be added from the library, and the
inherited method and works are shown and changeable.

Clarification reads the report's stored citations and runs its own read-verify-cite step over
them. It does **not** call into `backend/chat`: that package is deprecated, F07 removed chat
from the product, and it is retained only until this task exists to replace it. Reusing the
engine would have made the last live dependency on the deleted path a feature added after its
removal.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-06 | created | — | Pending | stub from the F10 intent | |

## Requirements

- [ ] The composer is replaced after a report by a Follow-up panel with a chat input and
      two actions: Clarification and Research further. The selection is visible before
      typing, and a plain Enter sends to the selected one.
- [ ] Clarification is the default action. The common follow-up is a question about the
      report — a definition, a re-reading, "which work said that" — and the failure this
      feature exists to fix was that the only path was a full research plan.
- [ ] **The acceptance case, taken from the measured failure:** after a report that uses
      the word *rupture*, sending "Can you define the term rupture in this context?" must
      produce a clarification answer and create no research job, no plan and no checkpoint.
      It must not draft sub-questions about the term's Marxist, decolonial, ecological and
      aesthetic usages. A seven-question plan for a one-word definition is the regression.
- [ ] The panel shows the report's `open_questions` as tickable rows, with a cap and a
      reason: ticking every one is a new research question, not a follow-up.
- [ ] The panel shows what the follow-up inherits — method and focus works — and both can
      be changed there. Changing them does not rewrite the plan that produced the report.
- [ ] Focus works can be added in the panel through the same title search the plan
      checkpoint uses (`GET /v1/research/sources`), staged the same way.
- [ ] The panel says the answer lands as a continuation turn in this thread with no plan
      checkpoint, so losing the review step is visible rather than surprising.
- [ ] The panel offers "Start a new question", so a reader whose next thought is not a
      follow-up is not left with a control that does the wrong thing.
- [ ] A follow-up sent on a **finished** report is treated as a follow-up, never as an
      edit of the plan that produced it. The stored plan payload says `awaiting_review`
      forever, so the panel and the send path both read live job state (F07 regression:
      it once answered "only a plan awaiting review can be changed").
- [ ] Clarification builds passages from the report's stored citations, runs the existing
      repair-verify-cite path, and streams the answer into the thread as a `chat` turn.
- [ ] A clarification searches only the documents the report cites when it needs more
      context. It never searches the wider corpus; a request for that is research further.
- [ ] A clarification that the report's works cannot answer says so, rather than answering
      from the model's own knowledge.
- [ ] A clarification creates no research job, no plan and no checkpoint.
- [ ] Research further creates a new job in the same thread with no checkpoint, inheriting
      the previous turn's method and sources.
- [ ] The new report lands as a new turn, and its citation numbering continues the
      conversation's as every report does.
- [ ] Decide which message kind a clarification uses. `messages_kind_check` allows `chat`,
      `research_plan`, `research_progress` and `research_report`; the choice is recorded, not
      assumed.

## Verification

- `make verify` green, plus the live browser spec.
- A test asserts a clarification creates no research job and that research further does.
- A test asserts the definitional question above creates no job and answers from the report's
  evidence. This is the case the feature is for; a passing suite that drafts a plan for it has
  missed the point.
- A test asserts a follow-up sent on a finished report reaches the follow-up path, not the
  plan edit endpoint — the regression that produced "only a plan awaiting review can be
  changed".
- Component tests: the still-open rows are tickable and capped; a toggled action changes
  where a plain Enter sends; adding a focus work stages it through the same path as the
  checkpoint's picker.
- A test asserts a clarification's citations resolve to stored quotes, the same check a
  report's footnotes get.

## Notes

- `backend/chat` and `POST /v1/chat` were deliberately kept in F07 for this task. That has
  changed: the package is deprecated and this task is what replaces it, so the clarification
  path reads report evidence directly rather than reusing a rejected engine. See F10 decision 2.
- The panel is not a plan editor. That separation is deliberate: the two were conflated
  once and a follow-up on a finished report was answered as a refused plan edit.
- `open_questions` is already on the report payload, so the tickable rows need no new
  endpoint. The cap matters: a follow-up answers one gap, and six gaps is a new question
  wearing a follow-up's clothes.
- The measured failure to keep in view: "Can you define the term rupture in this context?"
  after a report on that term produced a seven-sub-question, eight-concept plan. Every
  design choice here should make that question answer in seconds without a checkpoint.
  If a change makes defining a word more expensive, it is the wrong change.
