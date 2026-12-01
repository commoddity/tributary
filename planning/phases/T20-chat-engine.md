# T20 — Quick-chat engine

**Status**: Pending
**Feature**: F03
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T19
**Next**: T21
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: ask → cited answer. This task proves the answer step: a question goes in and a grounded answer comes out as an ordered event stream (status, tokens, verified citations, warnings, done with usage), or the explicit "not covered" answer. It delivers `internal/chat` (understand → retrieve → assemble → generate → verify → stream) and the versioned Dotprompt files under `prompts/`. It follows T19 (models) and uses F02's internal `Retriever`; it precedes the SSE API (T21), which only transports what this engine emits.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |

## Requirements

- [ ] Understand: utility model extracts filters and up to 3 search rewrites; skipped for short questions (threshold chosen during `/task-1-plan`) (F03 D5.1)
- [ ] Retrieve via `Retriever` (`Search` → `Expand`), merging rewrite results; bounded tool loop for multi-hop, default max 4 tool calls (F03 D5.2; F02 D11)
- [ ] Assemble passages `[1]…[n]` with title, source, date, locator and full parent text — never policy-trimmed (F03 D5.3; F02 D8)
- [ ] Generate with instructions: cite only supplied numbers; attribute claims to sources; label general knowledge; present disagreements with both sides; say plainly when not covered (F03 D5.4)
- [ ] Verify in code: citation numbers map to supplied passages; quoted spans found in cited text after normalization (case, whitespace, quote marks); invalid citations dropped and logged; factual answer with no valid citation → "not covered" answer (F03 D5.5, Quality bar)
- [ ] Emit events matching the SSE vocabulary (`status` searching|reading|writing, `token`, `citation`, `warning`, `done` with usage/model/provider) through a Go sink/channel the T21 handler consumes (F03 D5.6, D7)
- [ ] Dotprompt files under `prompts/` embedded with `go:embed`, version in front matter, version logged per answer (F03 D6)
- [ ] Usage of every model call reported through T19's `UsageRecorder` with prompt version (harness.mdc)

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Suggested files: `internal/chat/{engine.go,understand.go,assemble.go,verify.go,events.go}`, `prompts/{embed.go,chat_answer.prompt,chat_understand.prompt,refusal_check.prompt}` (names chosen during `/task-1-plan`).
- Keep `verify.go` (citation parse + normalized substring match) and `assemble.go` pure; table-test with paraphrased, partial and exact quotes.
- Read `.cursor/rules/harness.mdc`, `.cursor/rules/genkit.mdc`, `.cursor/rules/go.mdc` (logging).
- Pitfalls: citations stream mid-answer — decide in planning whether `citation` events are emitted on first reference or after verification at the end (the verify step needs the full quote); tool-loop cap must hold even when the model keeps requesting tools; no answer text at info level in logs.
- Reference: `planning/intents/F03.md` D5, D6; `planning/intents/F02.md` D11.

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

- Without T21: end-to-end engine tests with T19's scripted fake model (rewrites, tool calls, streamed tokens) and a fake `Retriever` returning fixed passages — no network. Cases: valid cited answer; paraphrased quote dropped; citation to an unsupplied number dropped; all citations invalid → "not covered"; unanswerable question → "not covered"; tool loop stops at 4; short question skips understand; event order. Verify-step table tests. Optional integration (`//go:build integration`) with the real retriever on the sample corpus and the fake model.
- Commands: `make verify`; `make test-integration`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] A sample question with a scripted fake model yields an answer whose every surviving citation quotes its passage verbatim
- [ ] Invalid citations are dropped and logged; an answer left with none becomes the "not covered" answer
- [ ] Events are emitted in a documented order ending with `done` carrying usage, model and provider
- [ ] Prompt files are embedded with versions and the version appears in the per-answer log; docs site citations concept page updated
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
