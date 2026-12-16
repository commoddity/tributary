# T05 — Estimate usage reservations from assembled prompts

**Status**: Pending
**Feature**: F01
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T04
**Next**: T06
**Layer**: L4
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the clarification route reserves from the assembled prompt rather than the raw
question. `backend/api/clarify.go` currently reserves with `PromptBytes: len(question)`,
so a large assembled prompt reserves almost nothing and concurrent requests all pass the
cap. The handler gathers passages and assembles the prompt before opening the SSE
stream, estimates tokens/bytes from the assembled prompt, and reserves before streaming.
Chat and research steps are checked to confirm they reserve from their assembled prompt
bytes too.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F01 intent | |

## Requirements

- [ ] The clarification handler resolves passages and renders the full prompt before
      calling `Reserve`, and passes `PromptBytes` estimated from that assembled prompt,
      not from `len(question)`.
- [ ] The reservation happens before the SSE stream is opened, so a cap refusal is a
      normal HTTP error response rather than a mid-stream failure.
- [ ] Quick chat and research step reservations are verified to estimate from their
      assembled prompts; any remaining `len(userMessage)` estimate is fixed.
- [ ] Tests: a test proving the clarify reservation estimate tracks the assembled prompt
      size, and a test proving a refusal occurs before the stream opens; `make verify`
      green.

## Verification

- `make verify` green; `make test-integration` green where the ledger is touched.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- This absorbs the old F07 item recorded in the intent (`estimation from the assembled
  prompt`). See the F07 learning note about the reservation using the wrong input.
- The assembled-prompt estimate should reuse the existing token estimator used by
  `usage.Limiter`/`usage.Estimator` rather than inventing a second count.
- Keep the estimator cheap enough not to slow the first event; the prompt is already in
  memory when passages are gathered.
