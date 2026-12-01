# T13 — Reading units

**Status**: Pending
**Feature**: F02
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T12
**Next**: T14
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

Delivers `internal/reading`: small-to-big expansion of a hit into its readable parent unit (whole article or its section, the book section window, the transcript window), a locator on every unit and hit, and deep links (text fragments, media time offsets, book citation strings) that never point at denied hosts. It follows T12 because it expands T12's hits, and precedes the display policy (T14) because the policy trims the units built here.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |

## Requirements

- [ ] Article unit: whole article when ≤ 4,000 tokens, else the section containing the hit (F02 D6)
- [ ] Book/report unit: deepest-level section containing the hit, capped at 4,000 tokens as a window centred on the hit (F02 D6)
- [ ] Transcript unit: 120 s before to 120 s after the hit (configurable), or the provider-supplied chapter when present (F02 D6)
- [ ] Locator on every unit and hit: `{document_id, section_path | start_ms/end_ms, char_start/char_end}` (F02 D6)
- [ ] Deep links: article canonical URL + `#:~:text=start,end` from the passage's first/last few words; video known-platform `t=`/`start=` (platform list chosen during `/task-1-plan`) else `#t=<seconds>`; podcast `#t=<seconds>`; book citation string (title, section path) plus a reader-view link when policy allows (route chosen during `/task-1-plan`; view lands in T24) (F02 D7)
- [ ] Host deny-list (config, e.g. `links.deny_hosts`): no link to a denied host is ever emitted (F02 D7)
- [ ] `Retriever.Expand(ctx, chunkID)` returns the reading unit; T12 hits carry `deep_link` and full locator (F02 D11)
- [ ] Token counts reuse F01's approximate tokenizer (F01 D11)

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Suggested files: `internal/reading/{unit.go,locator.go,links.go}`, `queries/reading.sql`.
- Deep-link builder is a pure function of (document metadata, locator, passage text, deny-list) — table-test it per kind. Percent-encode fragment terms and escape `-`, `,`, `&` per the text-fragment syntax.
- Read `.cursor/rules/retrieval.mdc`, `.cursor/rules/database.mdc`, `.cursor/rules/go.mdc`.
- Pitfalls: char offsets must index normalized stored text (F01 D10), not provider text; window centring at document start/end must clamp; merged hits from T12 diversity need a locator spanning both chunks.
- Reference: `planning/intents/F02.md` D6, D7; F01 D6 (segments, `canonical_url`, `media_url`).

## Execution plan (filled by /task-1-plan)

**Date:**
**Codebase snapshot:**
**Feature:** F02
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

- Without T14: unit table tests for unit selection rules (short/long article, deep book section, window clamping, transcript ± window and chapter override), locators, and deep links per kind (fragment encoding, known vs unknown video platform, denied host → no link). Integration (`//go:build integration`, sample corpus): `Expand` on one article, one book section and one transcript chunk returns correct offsets/timestamps.
- Commands: `make verify`; `make test-integration`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] `Expand` returns the correct parent unit for an article, a book section and a transcript window with correct offsets/timestamps
- [ ] Every search hit and unit carries a locator and a deep link appropriate to its kind
- [ ] A document whose URL host is on the deny-list yields no link
- [ ] Docs site retrieval concept page describes reading units, locators and deep links; configuration reference lists the new keys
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
