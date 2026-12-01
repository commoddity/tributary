# T25 — Chat proof

**Status**: Pending
**Feature**: F03
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T24
**Next**: T26
**Layer**: L8
**Behavior change**: yes
**Irreversible**: no

## Description

Path: ask → cited answer. Holistic proof of F03: walks the whole path — ask in the browser, streamed answer, verified citations, deep links, reader view — against every F03 Success bullet on the local stack with the sample corpus, demonstrates provider fallback with a fake failing first provider, fixes any gap found, and records the results. It closes F03 before F04 (T26) puts authentication in front of the same path.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |

## Requirements

- [ ] Sample questions asked in the browser stream answers whose citation quotes appear verbatim in the cited passages (F03 Success; D5)
- [ ] Citation deep links open the right article passage or seek the embedded player to the cited second (F03 Success; D10)
- [ ] An unanswerable sample question yields an explicit "not covered" answer with no fabricated citations (F03 Success; D5.5)
- [ ] Provider fallback demonstrated: first provider in the `chat` chain is a fake that errors/refuses; the answer completes through the next provider and a `warning` event is shown (F03 Success; D3, D7)
- [ ] The reader view honours each `display.full_text` value (F03 Success; D11)
- [ ] Optional operator step: one manual run with real providers, cost per answer noted (target well under one US cent) — never in tests or CI (F03 Constraint; hub quality bar)
- [ ] Gaps found are fixed with a failing test first, each in its own commit

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Build a checklist mapping each F03 Success bullet → browser action/command → observed result; keep it in this file's Verification section.
- Fake providers: an OpenAI-compatible fake endpoint (reuse T19's `httptest` fake as a small local helper, or a scripted mode chosen during `/task-1-plan`) configured as the first chain entry; a second fake (or the optional real provider) answers.
- Read `.cursor/rules/harness.mdc`, `.cursor/rules/astro.mdc`, `.cursor/rules/local-stack.mdc`, `.cursor/rules/docs.mdc`.
- Pitfalls: a scripted fake model cannot prove answer quality — say so in the record; only this project's Compose services may be started or rebuilt.
- Reference: `planning/intents/F03.md` Success, Quality bar.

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

- Without T26: `docker compose -f deploy/compose/compose.yaml up -d`, `make samples-push`, `tributary serve` with the fake provider chain; in a browser ask each sample question and the unanswerable one, click article/audio/video/book citations, open the reader under each `display.full_text` value, trigger fallback. Automated: chat engine and SSE handler suites from T20/T21 plus any regression tests for gaps found.
- Commands: `make verify`; `make test-integration`; `make samples-push`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] Every F03 Success bullet has a recorded browser action or command and observed result
- [ ] Fallback through a failing fake first provider completes the answer and surfaces a warning
- [ ] Any gap found has a regression test that failed before its fix
- [ ] Docs site getting-started, SSE events and configuration pages match observed behavior; optional real-provider cost recorded if run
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
