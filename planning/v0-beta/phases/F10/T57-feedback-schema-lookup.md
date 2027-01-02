# T57 — Beta-feedback schema and versioned bad-reason lookup

**Status**: Pending
**Feature**: F10
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T56
**Next**: T58
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no
## Description

Path: the database can hold one immutable feedback response per conversation snapshot,
its typed report-survey answers, its citation ratings and the versioned list of reasons
a citation can be marked bad. The schema is additive and does not alter existing corpus
tables.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-18 | created | — | Pending | stub from the confirmed F10 intent | |

## Requirements

- [ ] A migration adds a feedback-response root table carrying the frozen snapshot, the
      submitting subject, the conversation/report reference and an `unavailable` list
      of fields that could not be captured, with immutability enforced by the store.
- [ ] Checkpoint feedback from the post-harvest coverage card is stored (a table keyed
      by job id, conversation id and user id, carrying per-sub-question verdicts,
      free text, the action taken and a snapshot of the coverage payload the tester saw)
      so it joins the report survey, citation ratings and telemetry.
- [ ] Report survey answers are stored as typed rows keyed by question (overall
      usefulness 1–5, trust in citations 1–5, would use again yes/no/unsure, conclusion
      quality strong/mixed/unhelpful, one free-text field), with CHECK constraints.
- [ ] Citation ratings store good/bad, an optional note in both directions, a required
      category when bad, the rendered citation identity, passage context, report
      sentence context and producing method/model/prompt/rubric versions.
- [ ] The bad-reason lookup is versioned and seeded by migration with
      `claim_not_supported`, `quote_off_topic`, `wrong_work_or_section`,
      `misattributed_author`, `quote_truncated_or_missing`, `unrelated_passage` and
      `other`, with `other` carrying free text.
- [ ] sqlc queries cover create, read, list and export; `make sqlc` is idempotent.
- [ ] Integration tests assert a round trip and a duplicate submit is refused.
- [ ] `make verify` green.

## Verification

- `make verify` green; `make test-integration` covers the round trip and duplicate
  refusal.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `database.mdc`: migrations are goose SQL, generated sqlc output is never
  hand-edited, regenerate with `make sqlc`.
- No destructive migration.
