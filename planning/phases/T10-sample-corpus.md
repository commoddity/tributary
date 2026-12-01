# T10 — Sample corpus

**Status**: Pending
**Feature**: F01
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T09
**Next**: T11
**Layer**: L7
**Behavior change**: no
**Irreversible**: no

## Description

Adds a small, neutral, public-domain or openly licensed sample corpus in contract JSON under `samples/`: 2–3 books with chapter structure, 5–10 articles, and 1–2 audio recordings with timestamped transcripts, plus `samples/PROVENANCE.md`. It also adds a docs quick start that uses `make samples-push`. Behavior change is `no`: the `make samples-push` target already exists and `tributary push` is T09; this task adds data, a validation test over that data, and docs. If planning finds that push needs a code change, flip to `yes`. It sits after the ingest API because the samples are pushed through it, and they feed the foundation proof (T11), later search tests and the public evaluation set (F06).

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |

## Requirements

- [ ] 2–3 Project Gutenberg books with chapter structure, converted to `sections` (F01 D19).
- [ ] 5–10 openly licensed articles (CC BY or public domain) as `sections` (F01 D19).
- [ ] 1–2 public-domain audio recordings with timestamped transcripts as `segments` with word timings (F01 D19).
- [ ] Specific sources chosen during /task-1-plan. Each must be verifiably public domain or openly licensed, neutral in topic, and contain nothing identifying (F01 D21, private-material.mdc 2–3).
- [ ] `samples/PROVENANCE.md`: source URL and licence per file, plus attribution where CC BY requires it (F01 D19, ingest.mdc 11).
- [ ] Every sample file validates against the contract (a unit test runs `samples/` through the T05 validator) and has a stable `provider`/`external_id`, because F06 reuses them.
- [ ] `make samples-push` (= `tributary push samples/`) ingests all samples on a running local stack and reports per-document counts (F01 Success).
- [ ] Docs site quick start: stack up → migrate → `make samples-push` (F01 D18, D19).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Tributary never transcribes (ingest.mdc 1). The timed transcripts with word timings must come from a public-domain source that already has them, or be produced outside Tributary with the method recorded in PROVENANCE. A paid transcription call needs an explicit human yes and a cost cap; never from tests or CI.
- Pitfall: Project Gutenberg texts carry a licence header/footer tied to its trademark. Strip it (keep the public-domain text) and record that in PROVENANCE. Choose the stripping rule during /task-1-plan.
- Keep the repo small: size budget for `samples/` chosen during /task-1-plan; avoid committing audio files (store `media_url` only, if the licence allows linking).
- The pre-commit private-term scan covers `samples/**`; do not draw examples from operator material or `.private/`.
- Spokes: `ingest.mdc`, `private-material.mdc`, `docs.mdc`.
- Reference: F01 D6, D8, D19, D21; F06 intent (public evaluation set reuses samples).

## Execution plan (filled by /task-1-plan)

**Date:**
**Codebase snapshot:**
**Feature:** F01
**Execute model:** medium/small (default) | large (only if justified)
**Behavior change:** no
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

- Proven without T11: a unit test validates every file under `samples/` with the T05 validator and checks that every file is listed in `PROVENANCE.md`; chunk the samples with T06 and sanity-check counts (no DB).
- Runtime: `make stack-up`, `tributary migrate`, `tributary serve`, `make samples-push` → every document `created` with non-zero chunk counts.
- `scripts/check-private-terms.sh --all` passes.
- Commands: `make verify` (lint + tests, and build when the Makefile wires it), `make samples-push`
- Behavior changes: none expected (data and docs); the validation test is new coverage.

## Acceptance Criteria

- [ ] `samples/` holds 2–3 books (sections), 5–10 articles (sections) and 1–2 transcripts (segments with word timings), all valid contract JSON
- [ ] `samples/PROVENANCE.md` lists source URL and licence for every file, and a test enforces full coverage
- [ ] `make samples-push` on the local stack reports every document `created` with per-document counts
- [ ] The private-term scan passes; no sample names the operator's corpus, sources or projects
- [ ] Docs site: Getting started quick start uses the sample corpus; README quick start points to it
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
