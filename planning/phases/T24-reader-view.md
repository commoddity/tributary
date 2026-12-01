# T24 — Reader view

**Status**: Pending
**Feature**: F03
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T23
**Next**: T25
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: ask → cited answer. This task proves the read step: from a citation a user opens Tributary's own reader view showing the document's metadata and the parent unit around the cited passage with the passage highlighted, as far as `display.full_text` allows. It delivers the reader route in `web/` over F02's expand/content endpoints, with all trimming done server-side by the T14 policy helper, and makes it the book-citation target from T23. It is the last UI step before the F03 holistic proof (T25).

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |

## Requirements

- [ ] Reader route (path and parameters chosen during `/task-1-plan`) showing document metadata and the parent unit around the cited passage with the passage highlighted (F03 D11)
- [ ] `all` → full text; `no_external_original` → full text only when the document has no `canonical_url`, else quote + links; `quotes_only` → quote + links (F03 D11; F02 D8)
- [ ] Text arrives already trimmed from `/v1/expand` and `/v1/documents/{id}/content` (T14 helper); the UI never trims or un-trims (F02 D8)
- [ ] Highlight positioned from locator char offsets returned by the server (F02 D6)
- [ ] Book citations (T23) and the F02 book reader-view deep link resolve to this route when policy permits (F03 D10; F02 D7)
- [ ] Keyboard operable; visible empty/loading/error states (including unknown document id) (F03 Quality bar)

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Suggested files: `web/src/pages/read/*`, `web/src/components/ReaderView.*`; server changes only if the expand/content responses lack offsets the highlight needs.
- Read `.cursor/rules/astro.mdc`, `.cursor/rules/retrieval.mdc`, `.cursor/rules/security.mdc`.
- Pitfalls: under `quotes_only` the unit text is a quote, so highlight offsets differ — define the response shape in planning; render text as text (no HTML injection); SPA fallback (T22) must cover the reader route for deep-link reloads.
- Reference: `planning/intents/F03.md` D11; `planning/intents/F02.md` D6–D8.

## Execution plan (filled by /task-1-plan)

**Date:**
**Codebase snapshot:**
**Feature:** F03
**Execute model:** medium/small (default) | large (only if justified)
**Behavior change:** yes
**Irreversible:** no

### Context for executor
- …

### Steps
1. … → verify: …
2. Behavior change: failing test → verify: it fails for the intended reason
3. Implementation → verify: the test passes

### Tests to add
- …

### Commit subjects
1. `Fnn Tnn S1 One imperative sentence.`

### Verify commands
- `make verify`

### Risks / pitfalls
- …

### Pause points
- none

### Out of scope
- …

### Execute model recommendation
- medium/small (default) | large — rationale: …

## Test Plan

- Without T25: Go table tests on the endpoints the reader uses, per policy value × (document with / without `canonical_url`); web unit tests (via `yarn`) for highlight placement from offsets. Manual browser run on the local stack with the sample corpus under each `display.full_text` value: open a book citation and an article citation in the reader; reload the reader URL directly.
- Commands: `make verify`; `make test-integration`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] The reader view shows metadata and the parent unit with the cited passage highlighted
- [ ] Each `display.full_text` value produces the documented text in the reader for both document shapes
- [ ] Book citations open the reader at their section when policy permits; reloading a reader URL works
- [ ] Docs site display-policy concept page describes the reader view per policy value
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `Fnn Tnn Sn One sentence.`

## Definition of Done

Standing bar, separate from the acceptance criteria above:
[`planning/checklists/definition-of-done.md`](../checklists/definition-of-done.md).
`/task-3-complete` checks it. Security and observability checklists load when
the task requires them.

## Verification

*(Filled by `/task-2-execute`; re-confirmed by `/task-3-complete`)*

## Files Modified

*(Filled by `/task-2-execute`)*

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| | | |

Next sub-task id is one greater than the highest `S` for this task. The first
commit is `S1` when the table and `git log` are empty. The close-out row’s
SHA stays `—`. Earlier SHAs are filled from `git log` at close-out.

Subject machine check:

```
^F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
```

## Manual test (for humans)

*(Filled by `/task-3-complete` — runnable commands and what to look for, or
`Nothing to test — <why>`)*

## Learnings

*(Filled by `/task-3-complete` / dialectic — link rule entries)*

## Reality notes

*(Amended by an upstream `/task-3-complete` when a prior task changed assumptions)*
