# T93 — A comparison sets its works side by side

**Status**: InProgress
**Feature**: F18
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T74
**Next**: T94
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: a reader asks a comparison → the works stand beside each other → each disagreement
names the two works that hold it.

F12 T73 made `compare-sources` produce one section per work, and T74 proved the shape. The
reader still gets one column of prose, because the work a section speaks for is dropped before
the client sees it: `report.Section.ID` carries it (`backend/research/write.go:111`) and
`reportSectionPayload` sends only `Title` and `Blocks` (`backend/research/conversation.go:296`).

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-14 | created | — | Pending | First half of the requested F12a/F12b work | |
| 2026-12-14 | depends-on | Pending | Pending | Off T74, not T92: this is F12's report work continued, and it does not touch peer grading | |
| 2026-12-14 | planned | Pending | Planned | The identity and its kind travel as payload data; a `method` of `compare-sources` draws columns, every other method keeps today's rendering | |
| 2026-12-14 | started | Planned | InProgress | The scaffold and the plan commit first, alone, as operating files | |

## Requirements

- [ ] `reportSectionPayload` carries the section's identity and its kind (`work`, `period`,
      `sub_question`), derived where `sectionIdentity` derives it, in the write path and in
      `shiftReportFootnotes`.
- [ ] The payload change is additive: a turn stored before this task still parses and renders.
- [ ] A `compare-sources` report renders one column per work, in the payload's section order
      (which `sortByWork` already set to the plan's work order), each headed by the work and
      holding that work's own prose with live citations.
- [ ] A disagreement names both works and cites both sides, and sits with the pair rather than
      in one list below the report.
- [ ] The view keys off the job's method, so a `literature-review` report that happens to
      declare works still renders as a survey.
- [ ] A narrow screen stacks the columns rather than scrolling a work off-screen.
- [ ] The three exporters are untouched: Markdown, print page and EPUB stay byte-identical.

## Verification

- `make verify-all` green.
- A unit test on the payload builder proves the identity and kind survive for a per-work
  section, a per-period section and a survey section.
- A component test proves the columns are drawn per work, in order, and that a disagreement
  renders under the works it names.
- A test proves a `literature-review` payload renders no columns.

## Notes

- `report.Section.ID` is the work, else the period, else the sub-question id
  (`backend/research/write.go:111`). One helper derives the pair; two copies of it are the
  defect this task exists to avoid.
- Which work a contradiction side belongs to is a citation lookup:
  `citations[n].document_id`, with the title as the label. `report.Contradiction` does not
  grow a field for a view's convenience.
- `shiftReportFootnotes` rebuilds every section, so a field added to the payload but not to
  that copy is dropped on any report whose thread already holds citations.

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Record the operating files and phase stubs. | `2c9c4bd` |
| S2 | Send the work a section speaks for with the report. | `6e3833a` |
| S3 | Read the report's view off its method. | `1c1a27e` |
| S4 | Set a comparison's works side by side. | `4602cef` |
| S5 | Say what a comparison looks like in the web app. | — |

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-14
**Codebase snapshot:** `5867c24` (T74 merged)
**Feature:** F18
**Behavior change:** yes
**Irreversible:** no

### Size note

The title names one capability — a comparison drawn as a comparison — and the criteria are one
payload field plus one component. It is one task.

### Context for executor

The server already knows which work or period each report section speaks for; it throws that
away one line before sending. Carry it, then let the client draw `compare-sources` as columns.

Key files:

- `backend/research/write.go:111` — `sectionIdentity`, which prefers `Work`, then `Period`,
  then `SubQuestionID`. It is the only place that rule exists.
- `backend/research/write.go:529` — `assemble` builds `report.Section{ID, Title, Blocks}`.
- `backend/report/report.go:64` — `Section{ID, Title, Blocks, Partial}`. `ID` is never rendered
  by any exporter, which is why this field is free to carry data.
- `backend/research/conversation.go:284` — `reportPayload`; `:296` `reportSectionPayload`;
  `:340` the loop that builds it; `:446` `shiftReportFootnotes`, which rebuilds every section.
- `backend/research/compile.go:103` — the compile path's own copy of the loop.
- `frontend/src/lib/api.ts:64` — `ResearchTurnPayload`; `:95` the `sections` type to extend.
- `frontend/src/components/ResearchReportMessage.vue` — the component that renders a report.
  It provides `citationContextKey`, renders `CitedAnswer`, then the contradictions.
- `frontend/src/lib/citation-markdown.ts` — `linkCitationMarkers`, the one way `[n]` becomes a
  chip.
- `frontend/src/components/CitedAnswer.vue` — how prose is rendered today, including the
  "Cited N works" disclosure and the copy button.

Invariants that apply:

- A payload is additive or it is a break. `Report` in `backend/openapi.yaml:143` is the
  documented shape and gains the field in the same commit.
- `shiftReportFootnotes` rebuilds sections field by field, so anything added to
  `reportSectionPayload` and not copied there vanishes on any report whose thread already
  holds a citation.
- Prose reaches the page through `MessageResponse`, which resolves `[n]` links to chips from
  the injected citation context. A column must not invent a second renderer.
- No new dependency; the columns are a CSS grid (`vue.mdc`: Tailwind v4, no config file).
- Every comment is one line and states what the code cannot say.

### Binding decisions

1. **The kind is derived in Go, never inferred in the client.** `sectionIdentity`'s sibling
   returns `(identity, kind)`; the payload carries both. A client that pattern-matches the
   heading is guessing at prose.
2. **A compiled report draws no columns.** `report.Combine` (`backend/report/synthesis.go:42`)
   re-titles sections `Turn N · <title>` and merges several turns, so one work can appear
   twice; the compiled payload also carries no `method`. Its identity fields travel for
   consistency but the view is chosen by method.
3. **A column's prose is rendered per section, not by slicing the whole `content` string.**
   Slicing markdown by heading is a parse of prose. The sections already hold their blocks.
4. **A contradiction is attached to its pair by citation.** `citations[n].document_id` names
   the work; the pair renders once, under the two columns it names, and the existing single
   list is not also printed in compare mode.
5. **Anything that is not `compare-sources` renders exactly today's markup.** The survey is the
   default and the fixture; a regression there is the failure mode this task must not cause.

### Steps

1. **S1 — record this plan.** Fill this section, set Status `Planned`, add the Status History
   row, update the INDEX row's Notes. → verify: this file's header reads `**Status**: Planned`
   and `grep -c "planned" planning/phases/T93-compare-view.md` includes the new history row.

2. **S2 — the identity reaches the payload.** Write a failing test first in
   `backend/research/conversation_test.go`: build the three section kinds through
   `assemble` + `shiftReportFootnotes` and assert each carries its identity and kind.
   → verify: the test fails because `reportSectionPayload` has no such fields.

3. **S2, continued — the implementation.** Add `Identity` and `Kind` to
   `reportSectionPayload`; add the kind alongside `sectionIdentity` in `write.go`; set kind on
   `report.Section`; carry both in `conversation.go:340`, in `shiftReportFootnotes`, and in
   `compile.go:103`; add the fields to `backend/openapi.yaml`'s `ResearchReport.sections`
   items. Run `make sqlc`-free (no schema change) and the API spec test.
   → verify: the S2 test passes and `go -C backend test ./api/ -run TestRoutesMatchSpec` is green.

4. **S3 — the client knows the fields.** Extend `ResearchTurnPayload.sections` in
   `frontend/src/lib/api.ts` with `identity?: string` and `kind?: 'work' | 'period' |
   'sub_question'`. Add `frontend/src/lib/report-view.ts` with `reportView(payload)`
   returning `'comparison' | 'timeline' | 'prose'` from `payload.method` alone, and
   `groupByWork(payload)` returning the columns in payload order. Unit-test both.
   → verify: `make web-test` green; a test proves a survey payload with work identities is
   still `'prose'`.

5. **S4 — the comparison view.** Add `frontend/src/components/ComparisonView.vue`: a CSS grid
   of one column per work, each column a `SectionHeading` with the work and a `MessageResponse`
   per block with `linkCitationMarkers` applied; below the grid, one block per disagreement
   naming both works. Wire it in `ResearchReportMessage.vue` behind
   `reportView(payload) === 'comparison'`, leaving the survey path untouched. Component-test
   the columns' order, the labels, the chip rendering, and the survey case.
   → verify: `make web-test` green and `make web-typecheck` clean.

6. **S5 — the docs sentence.** Update `docs/src/content/docs/concepts/research.md` where it
   describes the report's sections, so a comparison's columns and its per-pair disagreements
   are stated as what the web app draws.
   → verify: the sentence matches the component's actual behaviour, read side by side.

### Tests to add

- `backend/research/conversation_test.go` — identity and kind for work, period and survey
  sections, through `shiftReportFootnotes`.
- `frontend/src/lib/report-view.test.ts` — `reportView` by method; `groupByWork` order and
  shape; a survey payload with work identities stays prose.
- `frontend/src/components/ComparisonView.test.ts` — one column per work in order, each headed
  by its work, prose per column with a live chip, a disagreement naming both works, and a
  missing-work case that still draws the column.

### Commit subjects

1. `F18 T93 S1 Record the operating files and phase stubs.`
2. `F18 T93 S2 Send the work a section speaks for with the report.`
3. `F18 T93 S3 Read the report's view off its method.`
4. `F18 T93 S4 Set a comparison's works side by side.`
5. `F18 T93 S5 Say what a comparison looks like in the web app.`

### Verify commands

- `go -C backend test ./research/ -run 'TestASectionPayload|TestAComparison'`
- `go -C backend test ./api/ -run TestRoutesMatchSpec`
- `make verify`

### Risks / pitfalls

- **A field added to `reportSectionPayload` and not to `shiftReportFootnotes` disappears for
  any report in a thread that already has citations.** That is most of them.
- **Slicing `content` by heading to find a work's prose** is the tempting shortcut and it is a
  prose parse. The sections carry their own blocks.
- **Rendering per section changes what a reader sees** for a comparison, so the copy button and
  the "Cited N works" disclosure must still be reachable. Keep them outside the view switch.
- A work whose declared name differs in case from the citation's title is the same work; match
  the pair on `document_id`, never on the string.
- `make verify` does not run the browser suite. `T95` is where the rendered result is proved.

### Pause points

- none. No auth, no migration, no deletion, no paid call.

### Out of scope

- Prompt, planner, writer, reviewer and method-document changes.
- Any change to `literature-review`'s markup beyond the fields it now ignores.
- A per-work contradiction model in `report.Contradiction`.
- The timeline; that is T94.
