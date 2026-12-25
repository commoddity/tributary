# T83 — Research turns navigator

**Status**: Pending
**Feature**: F07
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T81
**Next**: T84
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a vertical navigator rail just right of the chat's left side panel lists a flat
series of small lines for every research turn's Plan and Report anchors. Hover shows
a concise label and highlights the active anchor as the reader scrolls, and clicking
a line smooth-scrolls the transcript to that phase anchor.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-24 | created | — | Pending | stub from the confirmed F07 intent | |

## Requirements

- [ ] New navigator component renders just right of the chat's left side panel as a
      flat vertical series of small lines, one per research turn's `PhaseSection` Plan
      and Report anchors across the thread; it uses concise tooltip labels (e.g.
      "Plan — turn 1", "Report — turn 2") and highlights the active anchor with
      scroll-spy as the transcript moves.
- [ ] Clicking a line smooth-scrolls the transcript to the matching `PhaseSection`
      anchor; `PhaseSection` exposes stable data attributes / anchor ids and the
      navigator reads them without altering the research payload.
- [ ] The navigator uses only Plan and Report anchors (no reading/progress rows), shows
      no rail for an empty or single-anchor thread, and stays usable without overlapping
      the chat column.
- [ ] Component tests cover the flat anchor ordering, labels, click-to-scroll, active
      highlight, and hidden states; `make verify-all` green.

## Verification

- `make verify-all` green; navigator component tests cover every requirement.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `vue.mdc` and `security.mdc`; reuses existing `PhaseSection` anchors with no
  API change.
- Existing anchors live in `frontend/src/views/ChatView.vue` (`#phase-<jobId>-<phase>`)
  and `frontend/src/components/PhaseSection.vue`.
