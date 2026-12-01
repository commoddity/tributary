# T14 — Display policy

**Status**: Pending
**Feature**: F02
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T13
**Next**: T15
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

Delivers `internal/policy`: the one shared helper that decides how much verbatim text leaves the server under `display.full_text` (`quotes_only` default, `no_external_original`, `all`). It follows T13 because it trims the reading units and passages built there, and must exist before any outbound surface (HTTP T16, MCP T17, reader view T24) so none of them builds text output on its own.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |

## Requirements

- [ ] Config `display.full_text` ∈ {`quotes_only` (default), `no_external_original`, `all`}; unknown value fails startup (F02 D8; F01 D3)
- [ ] `quotes_only`: verbatim output limited to a quote of at most 60 words per passage (configurable, e.g. `display.quote_words`) plus the deep link (F02 D8)
- [ ] `no_external_original`: full text only for documents without `canonical_url`, else quote + link (F02 D8)
- [ ] `all`: full text everywhere (F02 D8)
- [ ] The helper is the only code that trims text; outbound types can only be built through it (F02 D8)
- [ ] Internal harness reads (`Retriever` used in-process) are never trimmed (F02 D8)
- [ ] Quote selection rule (which 60 words: hit span vs passage start) chosen during `/task-1-plan`

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Suggested files: `internal/policy/{policy.go,policy_test.go}`. Pure function over (policy, document metadata, text, hit span) → outbound text + `truncated` flag.
- Consider an unexported-field output type (e.g. `policy.Text`) so endpoints cannot construct trimmed output without the helper.
- Read `.cursor/rules/retrieval.mdc` (display-policy bullet), `.cursor/rules/go.mdc`.
- Pitfalls: word counting on Unicode text (use `unicode` classes, not byte splits); ellipsis markers must not create quotes that fail F03 citation substring checks.
- Reference: `planning/intents/F02.md` D8; `planning/intents/F03.md` D11 (reader view uses the same helper).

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

- Without T15: table tests per policy value × (document with / without `canonical_url`) × (short passage / passage over the word cap); config test that an unknown value fails; a test that the internal `Retriever` path returns untrimmed text under `quotes_only`.
- Commands: `make verify`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] Each policy value yields the output in the retrieval.mdc reference table for both document shapes
- [ ] Quotes never exceed the configured word cap and always carry the deep link
- [ ] Internal reads stay untrimmed under every policy value
- [ ] Docs site display-policy concept page and configuration reference describe `display.full_text` and the quote cap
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
