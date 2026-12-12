# T71 — The dock holds every pre-research decision

**Status**: Pending
**Feature**: F11
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T70
**Next**: T72
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the reader makes every decision about a question before it is asked, in one place.

One component, `ResearchConfigDock`, mounted in two positions and showing three modes:

- **pre-question** — on a thread with no job: the method picker, then whichever controls
  that method requires (works, dates, kinds, news). Collapsed on arrival; the collapsed
  summary states the current aim.
- **modify-plan** — beside an approved-pending plan: what `ResearchModifyPlan.vue` shows
  today, with the method picker now shared and the requirement rendered from the API.
- **follow-up** — under a finished report: what `FollowUpPanel.vue` shows today, with the
  method picker shared and each method's description visible.

One chrome for all three — chevron, display-face label, one-line summary when closed — and
one method picker (T70). Three separate panels each inventing that chrome is the duplication
this feature exists to remove.

The pre-question mode renders **inside the start screen's column**, above the composer that
`NewResearchSession`'s `#prompt` slot supplies, not in the dock row: the dock row renders
only when a thread exists (`ChatView.vue`'s `messages.length > 0`), and the start screen's
composer was placed deliberately under the examples. So the component is shared and its
mount position is not.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-11 | created | — | Pending | Docked pre-question panel, copy, docs | |
| 2026-12-12 | rewritten | Pending | Pending | One `ResearchConfigDock` in three modes instead of a fourth panel; web control moved to F14 | |

## Requirements

- [ ] One `ResearchConfigDock` component holds the three modes and the shared chrome. The
      checkpoint and follow-up modes are `ResearchModifyPlan.vue` and `FollowUpPanel.vue`
      moved behind it, not rewritten: their controls, events and tests carry over.
- [ ] Pre-question mode: collapsed on arrival, labelled **Research setup**. It renders the
      method picker (T70) first, then the controls that method requires. Once the thread holds
      a job it does not render again.
- [ ] Pre-question controls, each with one sentence:
      - **Kinds** — a pill per kind the facets report, minus `other` and kinds with no
        documents, all on. "What this library may be cited for. Anything filed as other is
        never searched."
      - **News outlets** — on by default. "Outlets marked as journalism, which report events.
        This does not separate a paper from an opinion piece. Off drops those documents from
        the library."
      - **Published** — two dates, shown when the method requires a range and optional
        otherwise. "Limits the library by publication date. Choose All time to search the whole
        period the library covers."
      - **Works** — the picker that method declares, worded from the method: **Compare these**
        under `compare-sources` (required, at least two, filters the search), **Read these too**
        under `literature-review` (optional, adds to it). Absent under `build-a-timeline`.
- [ ] Every kind pill off is refused, with the reason shown against the panel; the submit is
      disabled rather than the request being sent.
- [ ] An inverted date range disables the submit and says which bound is wrong.
- [ ] The method's requirement is rendered from `GET /v1/research/methods` (T66), never from a
      string in the component. A method with no requirement renders no requirement line.
- [ ] Switching method re-renders the body through T70's transition. The composer does not move.
- [ ] The collapsed summary lists only departures from the default, e.g. "Compare sources ·
      books only · 2010–2020".
- [ ] The create request the composer sends carries the staged scope and the chosen method. A
      server refusal is shown against the panel and the question stays in the composer.
- [ ] The scope survives a reload only as far as the job does: a reloaded thread with no job
      shows the panel's defaults, which is correct because no server state exists.
- [ ] `NewResearchSession.vue`'s explanation gains the scope and the method — a reader can say
      what a question may read, and how its answer is shaped, before asking it. The web leg is
      not mentioned: F14 adds that sentence when the web leg exists.
- [ ] `docs/src/content/docs/concepts/research.md` gains a **Setup** section with the control
      sentences, what the report's provenance line means, that a producer may omit the
      journalism field, and that the setup is fixed once the question is asked.

## Verification

- `make verify-all` green, including the browser suite.
- UI tests: an empty thread shows the dock collapsed; a thread with a job does not; choosing
  `compare-sources` makes the works control required and turns off the submit with one work;
  choosing `build-a-timeline` shows dates with All time selected and submits; every kind off
  disables the submit; the create request body matches the staged setup after editing each
  control.
- A test asserts the requirement line comes from the API payload, by passing a method whose
  requirement the fixture invents.

## Notes

- Reuse `ResearchModifyPlan.vue`'s grid-row expansion and chevron; the modes never appear
  together, so they can share the visual language without sharing state.
- Kind pills come from `GET /v1/facets`, which the search view already loads. Do not hard-code
  `article` and `book`: a library that holds reports should offer them.
- The panel deliberately has no publisher picker and no presets. Both were considered and
  deferred; see the intent's Decisions and `planning/FUTURE.md`.
- The works control reuses `GET /v1/research/sources` and `searchPlanSources`
  (`ChatView.vue:573`). No new route: it is the same corpus search the checkpoint already makes.

## Reality notes

- `ChatView.vue` is 1,730 lines and already owns the composer's two placements: the empty
  state's `NewResearchSession` slot and the dock row guarded by `messages.length > 0`. This
  task adds one mount point inside the empty state and one component boundary; if `ChatView`
  grows past what the vue spoke tolerates, extracting the composer column is the split.
- `ResearchModifyPlan.vue` (612 lines) and `FollowUpPanel.vue` (316 lines) already share the
  collapsed-header pattern by convention, not by component. Folding them behind one component
  is the change; their tests move with them and must not be rewritten to assert new markup.
- `frontend/src/lib/method-label.ts` keeps `METHOD_EXPLAINER` and `METHOD_HINT`. Only the
  hard-coded `compare-sources` comparison (`ResearchModifyPlan.vue:154`) goes, in T70.
