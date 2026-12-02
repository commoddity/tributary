# T32 — Proof fixtures

**Status**: Pending
**Feature**: F04
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T31
**Next**: T33
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: prove the highlight and the seek. Add one public-domain timed audio sample and one public-domain YouTube sample so a person can try playback on the local stack. Add a Playwright suite that drives a mocked API and local media files, and run it as `make test-e2e` in CI, not in the pre-commit gate.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-02 | created | — | Pending | stub seeded for the Vue web app | |

## Requirements

- [ ] Add a public-domain audio document with kind `podcast_episode` and hand-timed segments, and a public-domain YouTube video document with timed segments. List both in `samples/PROVENANCE.md` with source URL and licence (F04 D17). Ingest rules apply: we do not download or transcribe; the files we commit are the document JSON plus a tiny local media file for the browser test.
- [ ] Playwright, mocked `/v1/chat` SSE and content fixtures, plus tiny local audio and video files. Assert the reader highlight is in view, audio and video `currentTime` equal the cited second, and the YouTube iframe is created with `start` and a `postMessage` seek (F04 D17).
- [ ] `make test-e2e` runs that suite. A CI job runs it with Chromium. `make verify` and the pre-commit hook do not (F04 D17, Constraint).
- [ ] No paid API, and no live YouTube network call, in the suite (F04 Constraint).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `samples/` documents, `samples/PROVENANCE.md`, `web/e2e/` or `e2e/`, `Makefile` target, `.github/workflows/ci.yml` job.
- Spokes: `ingest.mdc` (samples and provenance), `private-material.mdc` (no operator corpus), `ci.mdc`.
- The YouTube sample's media URL is a real public-domain video. The Playwright test must not contact YouTube; stub the iframe.
- Pitfall: a sample that is not public domain, or whose licence is missing from `PROVENANCE.md`, fails the sample rule.
- Reference: `planning/intents/F04.md` D17.

## Execution plan (filled by /task-1-plan)

**Date:**
**Codebase snapshot:**
**Feature:** F04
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
1. `F04 T32 S1 One imperative sentence.`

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

- Playwright: book or article fixture scrolls the highlight into view; audio fixture reports `currentTime` at the cited second after metadata; video fixture does the same; YouTube fixture's iframe `src` contains `start` and the page posts a seek.
- CI workflow contains a job that runs `make test-e2e` and the main `verify` job does not.
- `samples/corpus_test.go` still passes with the new documents.
- Commands: `make verify` (lint + tests, and the web build once `web/` exists)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] `make test-e2e` passes locally and in CI.
- [ ] The two new samples are public domain or openly licensed and listed in `samples/PROVENANCE.md`.
- [ ] `make verify` does not run Playwright.
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F04 T32 Sn One sentence.`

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
