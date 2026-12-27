# T85 — Persistent export rail and combined report format

**Status**: Done
**Feature**: F07
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T84
**Next**: T86
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the "Take the report with you" block under a chat is replaced by a persistent
tall floating export rail just left of the right panel, offering Print/PDF, EPUB and
Markdown icons for the thread's combined all-turns document, while report typography is
raised across chat and every exporter and the combined document gains a title block,
per-turn chapters and one shared numbered source list.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-24 | created | — | Pending | stub from the confirmed F07 intent | |
| 2026-12-26 | planned | Pending | Planned | execution plan for chapters, typography and the rail | |
| 2026-12-26 | started | Planned | InProgress | executing the plan | |
| 2026-12-26 | completed | InProgress | Done | verify green; chapters, raised typography, export rail replacing the compile button | |

## Requirements

- [x] Remove the in-chat "Take the report with you" export block and the composer-footer
      "Compile all N reports" button; add a persistent tall floating export rail docked
      immediately left of the right panel on desktop (`lg+`), shifting when the right
      panel opens, and hidden on narrow viewports.
- [x] The rail appears once a report in the thread completes and stays visible for the
      thread; it shows three icon-only buttons (Print/PDF, EPUB, Markdown) with
      tooltips and calls the existing combined `compile.html`/`compile.epub`/`compile.md`
      endpoints, exporting the combined all-turns document only.
- [x] Raise report typography in chat (`ResearchReportMessage`/report prose) and in
      Print/PDF, EPUB and Markdown exporters so all formats share a comfortably
      readable body size and heading scale.
- [x] The combined all-turns document renders with a title block, per-turn chapter
      headings and one shared numbered source/endnote list across Print/PDF, EPUB and
      Markdown via the shared report renderer.
- [x] Vitest tests cover the export rail visibility, icon buttons/tooltips and export
      calls; Go report tests cover the typography and combined format; `make verify-all`
      green.

## Verification

- `make verify-all` green; component and report tests cover every requirement, plus a
  manual export check in Print preview and EPUB/Markdown output.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `vue.mdc`, `harness.mdc` and `security.mdc`; no model-written synthesis or new
  paid API calls (owned by F11 T77–T78).
- Existing machinery: `backend/research/compile.go`, `backend/report/{report,html,epub,synthesis}.go`,
  `frontend/src/components/ResearchReportMessage.vue`, `frontend/src/lib/export.ts`.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-26
**Codebase snapshot:** `e573e956` (T84 close-out)
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F07
**Task:** T85
**Behavior change:** yes
**Irreversible:** no

### Context for executor

The combined document already exists: `report.Combine(turns)` merges every report in a
thread, `research.Service.Compile` reads a job's thread into it, and
`GET /v1/research/{id}/compile.{md,html,epub}` renders it with the same
`report.Report` renderers a single report uses (`Markdown`, `PrintHTML`, `EPUB`). What
is wrong today:

1. The only way to reach those routes is the composer-footer "Compile all N reports"
   button (`compileThread` → `POST …/compile`), which writes a *new report turn* into
   the thread. The intent removes the button and the in-chat "Take the report with you"
   block, and puts a persistent export rail in their place.
2. `Combine` titles each turn's sections "Turn N · <title>" and its summary says what
   the document is, but there is no title block and no per-turn chapter heading of its
   own; the sources list is shared (already true) but the export reads as a flat list of
   prefixed sections.
3. Print typography is 12pt Georgia with a 1.8rem h1; chat prose is `text-sm`.

Invariants:
- The combined document stays **export-only**: no chat turn is inserted by an export.
- No model-written synthesis (F11 owns it) and no paid call.
- `epub.mdc`: no EPUB library, `mimetype` first and stored, endnotes two-way, no remote
  resources, escape corpus text.
- `security.mdc`: the compile routes are already authenticated `auth.ResearchRun`;
  the rail calls the existing GET routes, so no route or OpenAPI change.

Binding choices:
1. The rail is `frontend/src/components/ExportRail.vue`: a tall thin column
   (`hidden lg:flex`) docked immediately left of the right panel by rendering it inside
   the chat column's flex row (the same row `TurnsNavigator` uses) at its right edge,
   so it shifts when the right panel opens. It renders only when the thread has at least
   one completed report (`reportCount > 0`), with three icon buttons and tooltips:
   Print/PDF → `compile.html`, EPUB → `compile.epub`, Markdown → `compile.md`, all for
   the newest report's job id, through `downloadExport`.
2. `downloadExport` gains no new format; the rail reuses `ExportKind` and `exportURL`
   with a `compile` base path via a new `compileExportURL(jobId, kind)` helper beside
   `exportURL`.
3. The in-chat "Take the report with you" block in `ResearchReportMessage.vue` and the
   composer-footer compile button are deleted, along with `compileThread`,
   `compiling` and `compileState` **only if** nothing else uses them; `reportCount`
   stays because the rail needs it.
4. `Combine` gives each turn a real chapter: `out.Title` is set by the caller
   (`Compile` sets `"Every report in this thread"` as today via `out.Question`), the
   turn heading becomes a level-2 chapter `Turn N — <question>` and its sections become
   level-3 under it. In Markdown that is `## Turn N — …` then `### <title>`; in
   `PrintHTML` an `<h2 class="turn">` then `<h3>`; in EPUB the same structure through
   the shared HTML renderer. A `Turn` field `Chapter int` is not added; the level is
   carried by the section's existing `Chapter` flag if present, otherwise by a new
   `Section.Level int` defaulting to 0 for a single report and 1 for a combined one.
5. Typography is raised once, in the shared renderers: `PrintHTML` body 13pt/1.65, h1
   2rem, h2 1.35rem, h3 1.12rem; chat report prose moves from `text-sm` to
   `text-[0.95rem] leading-relaxed` in `ResearchReportMessage.vue`. The EPUB stylesheet
   gets the same scale.

### Reality check

- `report.Combine` sets `Section.Title = "Turn N · <title>"`; there is no level field.
  `report.Section` has `ID, Kind, Title, Lens, Blocks` (confirmed in `report.go`).
- `Markdown()` writes `## <section.Title>` for every section and a single `# <Heading>`;
  `PrintHTML()` writes `<h1>` then `<h2>` per section; `EPUB()` shares `PrintHTML`'s
  body renderer.
- The rail's "shifts when the right panel opens" is automatic if it is the last child of
  the chat row: the right panel is a sibling slot outside that row. Verify by reading
  `ChatChrome.vue`'s structure: `sidebar-slot`, `<slot />` (the chat), `source-slot`.
- `compileThread` is only called from the composer button; `useResearchActions.test.ts`
  mocks `compileResearch`, so deleting the function removes that test's subject and the
  test must change with it.

### Steps

1. Add failing Go tests in `backend/report/`:
   - `synthesis_test.go`: a two-turn combine produces a `Turn 1 — …` chapter section
     with its own sections one level deeper, and the Markdown/PrintHTML output carries
     `##`/`###` (and `<h2>`/`<h3>`) respectively; the sources list stays shared and
     numbered once.
   - `export_test.go`: `PrintHTML` body font-size and heading sizes are the raised
     values; `Markdown` keeps one `#` title and `##` chapters.
   → verify: those assertions fail.

2. Add failing Vitest tests `frontend/src/components/ExportRail.test.ts`: hidden below
   `lg`, nothing without a report, three icon buttons with tooltips, each calls
   `downloadExport` with the compile URL, and the rail sits after the chat column.
   → verify: the test file fails to resolve the component.

3. Implement the report changes (`Section.Level`, `Combine` chapters, Markdown/HTML/EPUB
   level-aware headings, raised typography).
   → verify: the Go tests pass; `go -C backend test ./report/` green.

4. Implement `ExportRail.vue`, `compileExportURL`, mount it in `ChatView.vue`, delete
   the in-chat export block and the compile button with its now-unused machinery.
   → verify: `ExportRail.test.ts` passes; `make verify` green.

### Tests to add
- `backend/report/synthesis_test.go`: chapter levels and shared sources.
- `backend/report/export_test.go`: raised typography and heading levels in all three.
- `frontend/src/components/ExportRail.test.ts` (new).
- `frontend/src/lib/export.test.ts`: `compileExportURL` shape.
- `useResearchActions.test.ts`: the removed compile path.

### Commit subjects
1. `V0B F07 T85 S1 Give each turn a chapter in the combined report.`
2. `V0B F07 T85 S2 Raise the report typography in every exporter.`
3. `V0B F07 T85 S3 Add the persistent export rail.`
4. `V0B F07 T85 S4 Record close-out for the export rail.`

### Verify commands
- `go -C backend test ./report/ ./research/`
- `yarn --cwd frontend vitest run src/components/ExportRail.test.ts src/lib/export.test.ts`
- `make verify`

### Risks / pitfalls
- `Combine`'s source dedupe keys on `N`; a turn's sources keep the thread's numbers, so
  a chapter must not renumber them.
- EPUB builds XHTML from the HTML renderer; a new heading level must stay valid XHTML
  and keep the two-way endnote links (`epub.mdc`).
- Deleting `compileState` removes the composer button's only condition; leaving a
  `compile-thread` test id behind breaks e2e specs, so grep the specs.
- The rail must not overlap the right panel; it is inside the chat row, not fixed.

### Pause points
- none

### Out of scope
- Model-written synthesis and its configuration (F11 T77–T78).
- Inserting the combined report as a chat turn on export.
- Mobile export-rail layout (intent: desktop-only).

## Commits

| S | Subject | SHA |
| --- | ------- | --- |
| 1 | V0B F07 T85 S1 Give each turn a chapter in the combined report. | 39c6811f |
| 2 | V0B F07 T85 S2 Raise the report typography in every exporter. | d793e76f |
| 3 | V0B F07 T85 S3 Add the persistent export rail. | a4e69dea |
| 4 | V0B F07 T85 S4 Record close-out for the export rail. | — |

## Files Modified

- `backend/report/report.go` (`Section.Level`, `headingMarkers`, `writeBlocks` prose removed)
- `backend/report/synthesis.go`, `synthesis_test.go`, `kind_test.go`
- `backend/report/html.go` (`headingTag`, raised print CSS), `epub.go`, `export_test.go`
- `frontend/src/components/ExportRail.vue` (new), `ExportRail.test.ts` (new)
- `frontend/src/lib/export.ts`, `export.test.ts`
- `frontend/src/components/ResearchReportMessage.vue`, `ResearchReportMessage.test.ts`
- `frontend/src/composables/useResearchActions.ts`, `useResearchActions.test.ts`
- `frontend/src/composables/useChatSubmit.ts`, `useChatSubmit.test.ts`
- `frontend/src/views/ChatView.vue`, `ChatViewFollowUp.test.ts`, `useChatView.ts`

## Learnings

- `scripts/lint-comments-debt.txt` records how many refused comments each file already carries; adding one comment to a listed file fails the gate even though the comment itself is allowed, and the only legal fixes are deleting a refused comment in that file or lowering the number. Raising the number is exactly what the message forbids.
- `useChatView` returns a flat object assembled from many composables, so removing a composable member means editing its `return`, `useChatView`'s `return`, and `ChatView.vue`'s destructure; `yarn typecheck` reports only the last hop.
- The combined document was already reachable at `GET /v1/research/{id}/compile.{md,html,epub}`; the removed `POST …/compile` only wrote a new report turn, which the intent forbids.

## Manual test

1. `cd frontend && corepack yarn dev`, sign in, open a conversation with two completed research turns.
2. Success: no "Take the report with you" block under either report and no "Compile all N reports" button in the composer.
3. Success: a small vertical rail of three round icon buttons sits left of the right panel; hover each for "Print or save as PDF", "Download as EPUB", "Download as Markdown".
4. Click Print/PDF. Success: a print view opens with a title, one chapter per turn (`Turn 1 — …`) and its sections as subheadings, then one numbered Sources list shared by both turns.
5. Click Markdown. Success: the downloaded `.md` starts with one `#` title, then `## Turn N — …` chapters and `###` sections.
6. Click EPUB and open it in a reader. Success: the same chapter structure and a working endnotes list.
7. Narrow the window below 1024px. Success: the rail is hidden.
8. Open the right panel. Success: the rail shifts left with it rather than being covered.
