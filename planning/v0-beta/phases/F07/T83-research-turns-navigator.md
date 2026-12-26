# T83 — Research turns navigator

**Status**: Planned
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
| 2026-12-26 | planned | Pending | Planned | execution plan for the sticky rail, spy and scroll handler | |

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

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-26
**Codebase snapshot:** `cf41fc90` (T81 close-out)
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F07
**Task:** T83
**Behavior change:** yes
**Irreversible:** no

### Context for executor

`PhaseSection.vue` already renders `id="phase-<jobId>-<phase>"` with `data-phase` and
`data-job-id`, and `ChatView.vue` mounts one `PhaseSection` per plan turn and per report
turn (`message.kind === 'research_plan' | 'research_report'`) plus one for the live flow
(`phase="reading"`). `ChatChrome.vue` owns the app shell: the left sidebar slot
(`sidebar-slot`), the chat `<slot />`, and the right `source-slot`. The navigator is a
thin rail between the left sidebar and the chat column.

Invariants:
- The navigator reads anchors from the DOM (`#phase-<jobId>-<plan|report>`) or from the
  message list; it must not change the research payload or add a field to it.
- `vue.mdc`: no `tailwind.config.js`; `make web-lint`, `yarn typecheck` and `yarn build`
  are the gates. Tailwind v4.
- The rail must not overlap the chat column or the left panel; the chat column is
  `max-w-3xl` and centred inside the scroll area.

Binding choices:
1. The navigator is a new `frontend/src/components/TurnsNavigator.vue` mounted inside
   `ChatView.vue`'s transcript area as a `position: sticky` rail in a flex row beside
   `ConversationContent`, not inside `ChatChrome`; `ChatChrome` owns panels, and the
   anchor list is chat content.
2. `TurnsNavigator` takes `turns: { jobId: string; label: string }[]` plus an
   `activeJobId`/`activePhase` pair, and emits `scroll-to(jobId, phase)`; `ChatView`
   builds `turns` from `visibleMessages` (plan turns first, report turns after) and does
   the scrolling with `document.getElementById(...)?.scrollIntoView({ block: 'start' })`.
   Reading anchors are never listed (intent decision 9).
3. Scroll-spy uses one `IntersectionObserver` over the plan/report sections, choosing
   the entry nearest the top of the viewport; it disconnects on unmount.
4. The rail renders nothing when fewer than two anchors exist (`v-if="turns.length > 1"`),
   and is `hidden lg:flex` so it cannot crowd a narrow viewport.
5. Labels are `Plan — turn N` and `Report — turn N`, numbered by the turn's position
   among turns (1-based), with a `title` attribute and `aria-label` for the tooltip.

### Reality check

- `PhaseSection.vue` already has the anchor id, `data-phase` and `data-job-id`; no
  change is needed there beyond adding `data-testid` on the section for the spy.
- `ChatView.vue` renders the plan `PhaseSection` with `v-if="message.kind === 'research_plan' && message.payload && !(flowStackVisible && …)"`, so a live job's plan
  section is inside `ResearchFlowStack` instead; the navigator must still find its
  anchor (`phase-<jobId>-reading`) or omit that turn until it settles. The intent lists
  Plan and Report anchors only, so a live turn contributes its anchors once the plan
  and report sections exist.
- `useChatTranscriptScroll.ts` owns transcript scrolling helpers; the navigator's own
  scroll is a one-shot `scrollIntoView`, which does not conflict.

### Steps

1. Add failing tests `frontend/src/components/TurnsNavigator.test.ts`: flat ordering of
   Plan/Report lines across two turns, labels, `hidden lg:flex`, nothing for a single
   anchor, click emits `scroll-to`, and the active line follows an intersection change
   (mock `IntersectionObserver`).
   → verify: the test file fails to resolve the component.

2. Create `TurnsNavigator.vue`.
   → verify: `TurnsNavigator.test.ts` passes.

3. Mount it in `ChatView.vue` beside `ConversationContent` with the turns derived from
   `visibleMessages`, the scroll handler, and the spy wired to the rendered sections.
   → verify: `ChatView` component tests still pass; `make verify` green.

### Tests to add
- `frontend/src/components/TurnsNavigator.test.ts` (new)
- `frontend/src/views/ChatView*.test.ts`: the rail lists a two-turn thread's four
  anchors and hides for a single-turn thread.

### Commit subjects
1. `V0B F07 T83 S1 Add the research turns navigator rail.`
2. `V0B F07 T83 S2 Scroll the transcript from the turns navigator.`
3. `V0B F07 T83 S3 Record close-out for the turns navigator.`

### Verify commands
- `yarn --cwd frontend vitest run src/components/TurnsNavigator.test.ts`
- `yarn --cwd frontend typecheck`
- `make verify`

### Risks / pitfalls
- A sticky rail inside a flex row can collapse the chat column; give the rail a fixed
  narrow width (`w-6`) and `shrink-0`, and keep the chat column `min-w-0`.
- `IntersectionObserver` is not implemented in jsdom; the test must stub it, and the
  component must tolerate its absence.
- A turn's report anchor only exists once the report renders; do not invent anchors for
  turns that have not produced one.

### Pause points
- none

### Out of scope
- Reading/progress anchors in the rail (intent: Plan and Report only).
- Changing `PhaseSection`'s anchor format.

## Commits

| S | Subject | SHA |
| --- | ------- | --- |
| 1 | V0B F07 T83 S1 Add the research turns navigator rail. | — |
| 2 | V0B F07 T83 S2 Scroll the transcript from the turns navigator. | — |
| 3 | V0B F07 T83 S3 Record close-out for the turns navigator. | — |
