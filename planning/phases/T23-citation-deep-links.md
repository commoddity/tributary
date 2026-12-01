# T23 — Citation deep links

**Status**: Pending
**Feature**: F03
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T22
**Next**: T24
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: ask → cited answer. This task proves the check step: clicking a citation lands on the cited article passage (URL text fragment), seeks an embedded video player or an HTML5 `<audio>` player to the cited second, or shows a book citation. It delivers per-kind deep-link behavior in the T22 citation cards, using the `deep_link` and `locator` F02 already emits. It follows T22 because it extends its citation cards, and precedes the reader view (T24), which becomes the book target.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-01 | created | — | Pending | stub seeded by bootstrap | |

## Requirements

- [ ] Article: open the canonical URL with the text fragment from the server's `deep_link` in a new tab (`rel="noopener noreferrer"`) (F03 D10; F02 D7)
- [ ] Video: embedded player with `start=<s>` when the platform allows (allowed platforms and embed details chosen during `/task-1-plan`), else open the media URL with `#t=<s>` (F03 D10)
- [ ] Podcast: HTML5 `<audio>` with `#t=<s>` and a "play from here" control that seeks to the cited second (F03 D10)
- [ ] Book: link to the reader view at the section when the display policy permits, else show the citation text (title, section path); until T24 lands, citation text only (F03 D10; F02 D7)
- [ ] UI never builds links from raw document URLs; it renders server-provided `deep_link` values, so the host deny-list holds (F02 D7)
- [ ] Players keyboard operable and labelled; embeds load only on user action (no third-party requests on page load) (F03 Constraint, Quality bar)

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Suggested files: `web/src/components/CitationCard.*`, `web/src/components/MediaPlayer.*`, `web/src/lib/links.ts`.
- Read `.cursor/rules/astro.mdc`, `.cursor/rules/security.mdc`, `.cursor/rules/retrieval.mdc` (deep-link bullet).
- Pitfalls: text fragments are ignored by some browsers and when the target page changed — the card must still show the quote; `#t=` on `<audio>` needs a seek after `loadedmetadata` for some sources; iframe embeds need a Content-Security-Policy `frame-src` allowance chosen in planning; third-party embeds conflict with "no third-party trackers" unless click-to-load.
- Reference: `planning/intents/F03.md` D10; `planning/intents/F02.md` D7.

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

- Without T24: web unit tests (via `yarn`) for link/player selection per kind (article, known-platform video, other video, podcast, book with and without reader permission). Manual browser run on the local stack with the sample corpus and a fake model scripted to cite an article passage and an audio segment: article opens at the highlighted passage; audio "play from here" starts at the cited second; book shows citation text.
- Commands: `make verify`
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] An article citation opens the source at the cited passage via text fragment
- [ ] An audio citation's "play from here" plays from the cited second; a video citation seeks the embedded player (or opens the media URL) at the cited second
- [ ] A book citation shows its citation text; no link points at a denied host
- [ ] Docs site citations concept page describes per-kind deep-link behavior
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
