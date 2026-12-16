# T93 — A comparison sets its works side by side

**Status**: Done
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
the client sees it: `report.Section.ID` carries it (`sectionIdentity` in
`backend/research/write.go`) and `reportSectionPayload` sends only `Title` and `Blocks`
(`backend/research/conversation.go`).

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-14 | created | — | Pending | First half of the requested F12a/F12b work | |
| 2026-12-14 | depends-on | Pending | Pending | Off T74, not T92: this is F12's report work continued, and it does not touch peer grading | |
| 2026-12-14 | planned | Pending | Planned | The identity and its kind travel as payload data; a `method` of `compare-sources` draws columns, every other method keeps today's rendering | |
| 2026-12-14 | started | Planned | InProgress | The scaffold and the plan commit first, alone, as operating files | |
| 2026-12-14 | completed | InProgress | Done | Five slices; the identity and its kind travel as payload data and the comparison draws columns, with one test class captured in `vue.mdc` | |

## Requirements

- [x] `reportSectionPayload` carries the section's identity and its kind (`work`, `period`,
      `sub_question`), derived where `sectionIdentity` derives it, in the write path and in
      `shiftReportFootnotes`.
- [x] The payload change is additive: a turn stored before this task still parses and renders.
- [x] A `compare-sources` report renders one column per work, in the payload's section order
      (which `sortByWork` already set to the plan's work order), each headed by the work and
      holding that work's own prose with live citations.
- [x] A disagreement names both works and cites both sides, and sits with the pair rather than
      in one list below the report.
- [x] The view keys off the job's method, so a `literature-review` report that happens to
      declare works still renders as a survey.
- [x] A narrow screen stacks the columns rather than scrolling a work off-screen.
- [x] The three exporters are untouched: Markdown, print page and EPUB stay byte-identical.

## Verification

- `make verify-all` green.
- A unit test on the payload builder proves the identity and kind survive for a per-work
  section, a per-period section and a survey section.
- A component test proves the columns are drawn per work, in order, and that a disagreement
  renders under the works it names.
- A test proves a `literature-review` payload renders no columns.

**Gates run in this chat, at `c0a5eca`:** `make verify` green; `make test-integration` green
(the whole `backend/...` tree, `research` 7.5s); `make test-e2e` green (12 specs, including
`setup-panel.spec.ts`). Python comment scan clean; `vue-tsc -p tsconfig.app.json` clean, checked
non-vacuous by appending a type error and watching it exit 2.

**Definition of done.**

- Correctness: every acceptance criterion met; four new test groups, each proved non-vacuous
  (deleting `report-view.ts` fails the library suite; removing the `ComparisonView` call fails
  two report-message cases).
- Security: the change accepts no new input. Section identity comes from the writer's own draft,
  is rendered through the same `escapeModelHtml` path as the rest of the prose, and no `v-html`
  was added. No new dependency.
- Observability: Nothing to observe — this is a rendering change on an existing path.
- Public interface: additive only. `ResearchReport` in `backend/openapi.yaml` gains two optional
  fields; a turn written before this task still parses and renders, proved by the
  `proseWithoutSections` and pre-identity section tests. `TestRoutesMatchSpec` green.
- Docs: `concepts/research.md` states what a comparison draws. No README sentence became false.
  `planning/FUTURE.md`'s items on a timeline view and cross-tradition comparison were accurate
  when this task closed; T94 owns the timeline's axis and rewrote the first of them.

**Tests.** `TestASectionKnowsWhatItStandsFor` covers the identity rule for a work, a period, a survey
section and an empty one; `TestTheSectionPayloadKeepsItsIdentity` covers the copy path through
`shiftReportFootnotes`. `ComparisonView.test.ts` has eight cases, including one column per work
in order, a live chip inside a column, a disagreement drawn once, and a section declaring no
work keeping its own column. `ResearchReportMessage.test.ts` gains five: a comparison draws
columns and never the same section twice, a survey with work identities stays prose, a timeline
stays prose until T94, and the copy action survives a comparison whose prose is only its
sections. Every new test was proved non-vacuous: deleting `report-view.ts` fails the library
suite, and removing the `ComparisonView` call fails two report-message cases.

## Files Modified

- `backend/research/write.go` — the three section kinds; `sectionKind` beside `sectionIdentity`
- `backend/report/report.go` — `Section.Kind`- `backend/report/synthesis.go` — the compile merge keeps identity and kind
- `backend/research/conversation.go` — the payload fields and the two copy paths
- `backend/research/compile.go` — the compile payload and `turnOf`
- `backend/openapi.yaml` — `identity` and `identity_kind` on a report section
- `frontend/src/lib/api.ts` — the section type
- `frontend/src/lib/report-view.{ts,test.ts}` — the view rule, the column grouping and the disagreement placement
- `frontend/src/components/ComparisonView.{vue,test.ts}` — the columns
- `frontend/src/components/ResearchReportMessage.{vue,test.ts}` — the view switch
- `docs/src/content/docs/concepts/research.md` — what a comparison renders

## Notes

- `report.Section.ID` is the work, else the period, else the sub-question id, and `sectionKind`
  beside `sectionIdentity` reads the same three fields in the same order. One helper derives the
  pair; two copies of it are the defect this task exists to avoid.
- Which work a contradiction side belongs to is a citation lookup: the citation at
  `citations[n]`, matched to a column by its title, because a column is headed by the work's
  name and the payload carries no document id per section. `report.Contradiction` does not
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
| S5 | Say what a comparison looks like in the web app. | `c0a5eca` |
| S6 | Record close-out for the comparison view. | — |

## Learnings

**The identity was already computed and thrown away one line before sending.** `assemble` had
set `report.Section.ID` to the work or period since T73, for its own shape check. The payload
builder copied `Title` and `Blocks` and dropped it, so the client could not tell a per-work
section from a per-sub-question one and every method rendered the same way. The fix is a field
copy in three places, and the interesting part is how many places copy it: the write path, the
compile path, and `shiftReportFootnotes`, which rebuilds every section for any report whose
thread already holds a citation. A field added to one and not the others works in the first
thread a developer opens and silently disappears in the second.

**One helper decides what a section stands for, and it returns the kind with it.** `sectionKind`
reads the same three fields in the same order as `sectionIdentity`, so the two cannot disagree.
The alternative — deriving the kind in the client by pattern-matching the heading — is a parse
of prose, and it fails on the first section whose title is not its work.

**A view keys off the method, never off the data.** A `literature-review` report whose writer
happened to declare works is still a survey, and a compiled thread merges several jobs so one
work can appear twice. Keying on "does this payload have work identities" would have drawn
columns for a survey and drawn the same work twice in a compile.

**Attribution by citation is a title match, and the mismatch is the honest case.** A column is
headed by the work's name; a contradiction side carries a footnote number. Matching them goes
through `citations[n].title`. When a side matches no column, filing it under the first one
would print a claim against a work that may never make it, so the pair is printed below the
comparison instead. The test for that case is what makes the placement a decision rather than
a fallback.

**A component test that asserts on rendered prose reads an empty container.** `MessageResponse`
parses markdown on a promise, so a `mount` plus synchronous assertions runs before the prose
exists; a chip counter returned `[]` against prose that plainly rendered. Two of this task's
tests failed that way before the `flushPromises` plus `waitFor` pattern from
`MessageResponse.test.ts` was applied. It is now a line in `vue.mdc`, because a second view
built the same way will hit it.

**A shaped view must not also draw the composed body.** The report turn carries `sections` and a
`content` string composed from those same sections, because the chat body is what a reload and
the copy action read. Rendering both prints every section twice, which the comparison tests pin.

Dialectic: one class captured, into `vue.mdc` — a test asserting on rendered markdown must wait
for the parse. The double-render trap is a comment beside the code that would cause it, not a
spoke entry, because the shape of the payload is visible in the component that reads it.

## Manual test

1. Start the local stack with authentication; every research route needs a bearer token.

   ```bash
   make dev-up
   ```

   Success: `/readyz` reports ok.

2. Open the **Research setup** panel, choose **Compare Sources**, name two works from this
   library, and ask a question whose answer differs between them. Approve the plan.

   Success: the finished report draws **Compared side by side** with one column per work, each
   headed by the work's name and holding only that work's own prose. A citation number inside a
   column opens the same popover its prose counterpart does.

3. Where the two works disagree, read the bottom of the column.

   Success: the disagreement says "Where <A> and <B> part", states each side's claim with its
   own citation chip, and appears once — under the first of the two works, never in both.

4. Choose **Literature Review** on a new question and approve the plan.

   Success: the report renders exactly as before this change — one column of prose, then **Where
   the sources disagree** as its own block.

5. Narrow the window to a phone width with a comparison on screen.

   Success: the columns stack and swipe one work at a time, and no work is half-visible between
   two.

6. Export the comparison as Markdown.

   Success: the file has `## <title>` per section as it always did. The column identity is not
   in it, so the export matches what the same report produced before this change.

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
