# T30 — Media playback

**Status**: Pending
**Feature**: F04
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T29
**Next**: T31
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: play from the citation. A podcast citation plays audio from the cited second, a YouTube citation seeks the embedded player to that second, and a direct video file does the same. The cited passage sits under the player. One source is open at a time.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-02 | created | — | Pending | stub seeded for the Vue web app | |

## Requirements

- [ ] YouTube uses a youtube-nocookie iframe with `enablejsapi=1`. Seek with `postMessage`. Do not load the YouTube IFrame API script. If the player never answers, reload the iframe with `start=` (F04 D10, Constraint).
- [ ] Direct video files use `<video>`. Podcasts that are not YouTube use `<audio>`. Set `currentTime` only after metadata has loaded (F04 D10, D11, Quality bar).
- [ ] The cited passage is shown under the player with a play-from-here control that seeks to the citation again (F04 D11).
- [ ] The same media seeks in place. A different source stops playback (F04 D12).
- [ ] Any other video host is an external link with `#t=` seconds (F04 D10).

## Implementation Plan

*(Filled by `/task-1-plan` — do not invent during bootstrap beyond high-level notes.)*

### High-level notes (bootstrap)

- Files: `YouTubePlayer.vue`, `MediaElement.vue`, wiring in the source pane from the ported `links` presentation.
- No new remote origin beyond the iframe's `frame-src`, which already allows `https://www.youtube-nocookie.com`.
- Pitfall: setting `currentTime` before `loadedmetadata` is ignored. Wait for the event.
- Pitfall: a YouTube iframe ignores `start` when only the query changes on an already-mounted player. Seek with `postMessage`, and reload when that does not apply.
- Reference: `planning/intents/F04.md` D10, D11, D12.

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
1. `F04 T30 S1 One imperative sentence.`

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

- Unit test the seek decision: YouTube embed URL gains `enablejsapi=1` and a start; a podcast URL becomes an audio source plus a second count; an unknown video host becomes an external URL with `#t=`.
- Component test with a stubbed media element: `currentTime` is assigned after the metadata event, not before.
- Commands: `make verify` (lint + tests, and the web build once `web/` exists)
- Behavior changes: a test that fails before the production edit

## Acceptance Criteria

- [ ] A podcast citation starts audio at the cited second and can be sent there again with play from here.
- [ ] A YouTube citation seeks the nocookie player without a remote script tag.
- [ ] A direct video file seeks the same way. Any other host opens in a new tab at `#t=`.
- [ ] Opening a different source stops the one that was playing. Another citation of the same media seeks without reloading it.
- [ ] Tests added or updated for new behavior
- [ ] `make verify` green
- [ ] Verification commands recorded and passing
- [ ] No secrets committed
- [ ] Each commit subject is `F04 T30 Sn One sentence.`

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

Checked on 2026-12-03 after T29. The source pane exists. A book, article, or report chip calls `useSourcePane().open` with `readerHref` and stays on `/`. Podcast, video, documentary, and other return null and do not open the pane. The aside is `aria-label="Source"`, `fixed` below `lg` and `lg:static`. `ReaderPanel` is the reader; add players there. Do not add a second pane or Pinia. `/read/:id` is `ReadView` (same panel, no Close). `/search` is still `Shell.vue`. `tributary.dev.yaml` sets `display.full_text: all`. `tributary.example.yaml` stays `quotes_only`.
