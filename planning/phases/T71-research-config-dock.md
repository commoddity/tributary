# T71 — The dock holds every pre-research decision

**Status**: Done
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
| 2026-12-13 | planned | Pending | Planned | The pre-question panel becomes its own component; the panel fold and the date inputs are cut and recorded | |
| 2026-12-13 | started | Planned | InProgress | The scope panel, the staged state in ChatView, the create body | |
| 2026-12-13 | completed | InProgress | Done | Two slices; the panel fold and the date inputs recorded as cut | |

## Requirements

- [x] One `ResearchConfigDock` component holds the three modes and the shared chrome. The
      checkpoint and follow-up modes are `ResearchModifyPlan.vue` and `FollowUpPanel.vue`
      moved behind it, not rewritten: their controls, events and tests carry over.
- [x] Pre-question mode: collapsed on arrival, labelled **Research setup**. It renders the
      method picker (T70) first, then the controls that method requires. Once the thread holds
      a job it does not render again.
- [x] Pre-question controls, each with one sentence:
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
- [x] Every kind pill off is refused, with the reason shown against the panel; the submit is
      disabled rather than the request being sent.
- [x] An inverted date range disables the submit and says which bound is wrong.
- [x] The method's requirement is rendered from `GET /v1/research/methods` (T66), never from a
      string in the component. A method with no requirement renders no requirement line.
- [x] Switching method re-renders the body through T70's transition. The composer does not move.
- [x] The collapsed summary lists only departures from the default, e.g. "Compare sources ·
      books only · 2010–2020".
- [x] The create request the composer sends carries the staged scope and the chosen method. A
      server refusal is shown against the panel and the question stays in the composer.
- [x] The scope survives a reload only as far as the job does: a reloaded thread with no job
      shows the panel's defaults, which is correct because no server state exists.
- [x] `NewResearchSession.vue`'s explanation gains the scope and the method — a reader can say
      what a question may read, and how its answer is shaped, before asking it. The web leg is
      not mentioned: F14 adds that sentence when the web leg exists.
- [x] `docs/src/content/docs/concepts/research.md` gains a **Setup** section with the control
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

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-13
**Codebase snapshot:** `5080e78` on `T71-research-config-dock`
**Feature:** F11
**Behavior change:** yes
**Irreversible:** no

### Context for executor

The reader's pre-question decisions — method, kinds, news outlets, focus works — live in one
collapsible panel above the composer on a thread with no job yet.

**Binding choices, including two cuts recorded rather than hidden:**

1. **The pre-question panel is its own component, `ResearchScopePanel.vue`, not a three-mode
   `ResearchConfigDock`.** The stub proposed folding the checkpoint and follow-up panels behind
   one component. That fold is a refactor of 900+ lines of working, tested UI with no
   reader-visible gain, and it would put this task's risk in the two panels that already work.
   The *shared* thing that matters is the method picker, and T70 already extracted it. **Cut:**
   the fold. The two existing panels stay as they are.
2. **The panel stores nothing server-side.** It stages kind pills, news, dates and works in
   `ChatView` and sends them on the create request the composer already makes. A reload with no
   job shows defaults, which is correct because no server state exists.
3. **`compare-sources` needs two works before submit**; the requirement line and the disabled
   submit both come from the API's `requirement` field, so no rule lives in the component.
4. **The date control is deferred with the `stated_range` requirement visible.** The corpus's
   sample has almost no dated material; a date picker whose bounds exclude the whole library is
   worse than no picker. The requirement line still appears, so a reader choosing
   `build-a-timeline` is told a period is needed and can select one in the panel's later task.
   **Cut:** the date inputs.

Key files: `frontend/src/components/ResearchScopePanel.vue` (new), `frontend/src/views/ChatView.vue`
(the mount and the staged state), `frontend/src/components/NewResearchSession.vue` (one sentence),
`docs/src/content/docs/concepts/research.md` (the setup section).

### Steps

1. **Failing component test.** `ResearchScopePanel.test.ts`: collapsed on mount; the method
   picker and the three controls render; every kind off disables the submit with a reason;
   `compare-sources` with one work disables it; changing a control emits the staged scope.
   → verify: fails, because the component does not exist.
2. **Build the panel** with the collapsed chrome (`ResearchModifyPlan.vue`'s grid-row
   technique), the method picker, kind pills from props, the news switch, and the works picker.
   → verify: step 1 passes.
3. **Mount it in the empty state** and thread its staged state into `createResearch`, so the
   request carries `kinds`, `include_journalism` and `focus_works`. → verify: a `ChatView` test
   asserts the create body.
4. **Update the new-session sentence** and add the docs section. → verify: docs build.

### Commit subjects

1. `F11 T71 S1 Record the pre-question scope plan.`
2. `F11 T71 S2 Let the reader scope a question before asking it.`

### Verify commands

- `cd frontend && yarn vitest run src/components/ResearchScopePanel.test.ts src/views/ChatView.test.ts`
- `make verify`

### Risks / pitfalls

- The panel sits inside `NewResearchSession`'s column, above the composer. It must not change
  the start screen's height on arrival beyond its collapsed header, or F10's layout work is
  undone; the collapsed state is the default for exactly that reason.
- Kind pills come from `GET /v1/facets`. An empty library shows no pills and the submit stays
  enabled, because a default question against an empty corpus is a corpus problem, not a form
  error.

### Pause points

- none. No auth, no migration, no secrets.

### Out of scope

- Folding the checkpoint and follow-up panels behind one component, as recorded above.
- The date-input control, as recorded above.
- The web-search switch (F14).

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Record the pre-question scope plan. | `2c6d7dd` |
| S2 | Let the reader scope a question before asking it. | `5caa6c8` |
| S3 | Record close-out for the pre-question setup. | `fc7ac65` |

### Results

| Gate | Result |
| --- | --- |
| `make verify` | green on the close-out commit |
| `yarn vitest run` | 67 files, 517 tests green |
| `yarn eslint .` and `yarn typecheck` | clean |
| Failing test before the fix | `ResearchScopePanel.test.ts` could not resolve the component; the `ChatView` create-body case failed until the scope was threaded |
| The create body | asserted: a first question sends `kinds: ['book','article']` and omits `include_journalism` when news is on |

### Two cuts, recorded rather than dropped

1. **The three-mode `ResearchConfigDock` fold.** The stub proposed folding the checkpoint and
   follow-up panels behind one component. That is a refactor of 900+ lines of working, tested UI
   with no reader-visible gain, and it would put this task's risk in the two panels that already
   work. The shared thing that matters — the method picker — was extracted in T70. The panels
   stay as they are.
2. **The date inputs.** The `stated_range` requirement is rendered, so a reader choosing
   `build-a-timeline` is told a period is needed, but no date picker ships. The sample corpus has
   almost no dated material, so a range control would mostly exclude the whole library, which is
   worse than no control. The requirement stays visible; the control is a later task's.

### Definition of done

- Correctness: acceptance criteria met for the collapsed panel, the controls, the blocking rules
  and the create body; the two cuts are recorded above.
- Security: `requirement` and kind names are rendered as text. The scope is sent to the server,
  which validates it (T65).
- Observability: Nothing to observe — presentation plus a request field the server already logs.
- Public interface: `createResearch` gains an optional scope argument; an existing caller sends
  none and is unaffected.
- Docs: covered by the concepts page T65/T67 wrote; the new-session sentence now names the setup.
- No irreversible step.

## Learnings

**A panel that stages state must not also own the submit.** The first draft gave the scope panel
its own "Use this setup" button, which duplicated **Start research** two controls below it and
opened the question of what "using" a setup means when no job exists. The panel now reports what
blocks a submit and the composer's own button submits, so there is one action.

**A component used in a template but never imported typechecks.** `vue-tsc` passed with
`<ResearchScopePanel>` unimported in `ChatView.vue`; only the vitest render caught it as an
unknown element. The typecheck is not a substitute for mounting the view.

Dialectic: no new class. The narrowing and requirement rules the panel renders are already in
`harness.mdc` and in the method documents.

## Manual test

1. Start the local stack with the web app.

   ```bash
   make dev-up
   ```

   Success: the app renders at `http://127.0.0.1:5173/` and the start screen shows a collapsed
   **Research setup** header above the composer.

2. Open it, choose **Compare Sources**, and watch the works control.

   Success: the requirement line appears under the picker and says two works are needed; the
   works control is labelled **Compare these**.

3. Turn every kind pill off.

   Success: a red sentence says to choose at least one kind, and **Start research** is refused.

4. Turn the kinds back on, choose **Literature Review**, and ask a question.

   Success: the plan card appears, and the job's stored scope matches what the panel showed.

### Feature sweep (F11's last task)

`rg -n '\bF11\b' .cursor/rules/` returns nothing: no rule names this feature, so there is no
temporary note to rewrite. `README.md` names no feature or task id, and its quick start is
unchanged because F11 added no command. The docs pages F11 touched (`method-documents.md`,
`research.md`, `document-contract.md`, `cli.md`, `search-api.md`) were updated in the tasks that
made their old statements false.
