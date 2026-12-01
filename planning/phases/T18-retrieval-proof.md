# T18 — Retrieval proof

**Status**: Pending
**Feature**: F02
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T17
**Next**: T19
**Layer**: L8
**Behavior change**: yes
**Irreversible**: no

## Description

Holistic proof of F02: walks every F02 Success bullet end to end on the local Compose stack with the sample corpus (HTTP API and an MCP client), fixes any gap found, and records the measured latency numbers in the docs. It closes F02 so F03's harness (T19 onward) builds on a retriever that is proven, measured and documented.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |

## Requirements

- [ ] `GET /v1/search?q=…` and `POST /v1/search` return expected sample passages with locators and deep links (F02 Success; D9)
- [ ] Each filter narrows correctly; filtered vector search fills full pages (F02 Success; D3)
- [ ] Reranker configured → reordered; timeout/disabled → fused order + `rerank_degraded` log + `warnings` entry (F02 Success; D5)
- [ ] `expand` on an article, a book section and a transcript window returns correct offsets/timestamps (F02 Success; D6)
- [ ] An MCP client lists and calls all four tools; `fetch` pages a long book section (F02 Success; D10)
- [ ] Each `display.full_text` value changes `fetch`/content output; internal `Retriever` reads unchanged (F02 Success; D8)
- [ ] p50 latency without and with reranking measured and recorded in docs; scale method (sample corpus vs synthetic ~400k chunks) as decided in T12 planning; targets ≤ 300 ms / ≤ 1.5 s (F02 Success, Quality bar)
- [ ] Gaps found are fixed with a failing test first, each in its own commit

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Build a checklist mapping each F02 Success bullet → command/test → observed result; keep it in this file's Verification section.
- Reranker run with a real vendor key is an optional operator step (cost in cents); automated proof uses the fake/`httptest` reranker and a forced timeout.
- Read `.cursor/rules/retrieval.mdc`, `.cursor/rules/local-stack.mdc`, `.cursor/rules/docs.mdc`, `.cursor/rules/mcp-go-sdk.mdc`.
- Pitfalls: latency measured cold vs warm — record both and the chunk count; never touch other projects' containers or a shared embedding server beyond normal query use.
- Reference: `planning/intents/F02.md` Success, Quality bar.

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

- Without T19: `docker compose -f deploy/compose/compose.yaml up -d`, `make samples-push`, then `curl` against `/v1/search`, `/v1/expand`, `/v1/documents/{id}/content`, `/v1/facets` with the dev token; an MCP client (SDK client script or an MCP-capable editor) against `POST /mcp`; restart with each `display.full_text` value; reranker timeout forced via config. Integration suite covers each Success bullet that can be automated.
- Commands: `make verify`; `make test-integration`; `make samples-push`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] Every F02 Success bullet has a recorded command and observed result
- [ ] Latency p50 numbers (with/without rerank, chunk count, hardware) are recorded in the docs
- [ ] Any gap found has a regression test that failed before its fix
- [ ] Docs site search API, MCP tools and configuration pages match observed behavior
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
