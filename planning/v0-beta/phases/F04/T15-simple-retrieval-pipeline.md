# T15 — Run direct retrieval, the light judge and the cited answer

**Status**: Pending
**Feature**: F04
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T14
**Next**: T16
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a question in `simple-retrieval` skips the plan card and review loop; the
first response retrieves the matching works, a light judge drops candidates whose
passages do not answer the question, and one structured generation call writes the
intro and per-work paragraphs with verified citations.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-17 | created | — | Pending | stub from the confirmed F04 intent | |

## Requirements

- [ ] The simple-retrieval run retrieves works and keeps at most five per kind
      (Books, Articles) after the judge filters weak or irrelevant candidates.
- [ ] A light judge evaluates the query and candidate passages and rejects candidates
      that do not actually answer the question; an empty judge result returns a
      "corpus does not cover this" response with no list.
- [ ] One structured generation call produces a short how/why paragraph per kept
      work, with citations in the existing format verified against the passages.
- [ ] Scope ceiling (kinds, `news_mode`) is honored; usage and spend are recorded in
      the same ledger and subject budgets.
- [ ] The existing three methods' plan/review flow is unchanged.
- [ ] Integration test against an isolated ParadeDB with fake models for the full
      payload; no paid API call in any test.
- [ ] `make verify` green.

## Verification

- `make verify` green.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Payload has an intro plus Books and/or Articles lists; each entry carries a title
  link, explanation, and citations.
