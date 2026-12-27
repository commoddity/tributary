# T109 — Pre-route likely refusals and pin the job

**Status**: Pending
**Feature**: F14
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T108
**Next**: T110
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a question the operator's trigger list marks as likely to be refused
starts on uncensored DeepSeek and pins the research job while the
question's terms remain. The scan reads the current question and, on a
research job, the stored job question. A clarification scans only its own
question. Matching is whole words and phrases, case-insensitive, exact
tokens only. The list is file-only, default empty, with no env channel.
An empty list leaves DeepSeek first.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-27 | created | — | Pending | stub from the confirmed F14 intent | |

## Requirements

- [ ] Resolve the Open trigger-list ownership question, or land the empty
      default and record that the operator fills the list later.
- [ ] Config key for the trigger list is file-only, default empty, no
      environment-variable channel. `make lint-channels` stays green.
- [ ] Match whole words and phrases, case-insensitive. `labour` does not
      match `labor`. A phrase matches only as that phrase.
- [ ] Scan the current question and, on a research job, the stored job
      question. A clarification scans only its own question. Do not scan
      retrieved passages.
- [ ] A hit skips DeepSeek, starts on uncensored DeepSeek, and pins the
      job like a real refusal while the question's terms remain.
- [ ] A signed-in trigger hit still requires the user's DeepSeek key.
- [ ] Record route reason `trigger`, `refusal`, `pin` or `provider_error`
      on the usage row and the debug bundle. Additive migration with a
      down file; `make sqlc` output committed.
- [ ] A false-positive pin stays for that job. There is no unpin control.
- [ ] Tracked fixtures use neutral questions. Corpus trigger terms stay
      in the operator file outside the tree.
- [ ] Tests: empty list, whole-word hit, phrase hit, case fold, follow-up
      job-question scan, clarification scan, pin, and route reason.

## Verification

- `make verify` green; integration tests cover the new usage column.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `yaml.mdc`, `database.mdc` and `private-material.mdc`.
- Next migration number is the next free number when this task starts.
- Status, suggestion and other utility calls use the same scan of the
  question text they already carry.
