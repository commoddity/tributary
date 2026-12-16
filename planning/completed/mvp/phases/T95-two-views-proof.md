# T95 — The two views, proved against a survey that did not change

**Status**: Done
**Feature**: F18
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T94
**Next**: T96
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Path: one question, three methods, three renderings — works side by side, periods on an axis,
and a survey that looks exactly as it did before the feature.

This is the feature's holistic proof. It runs the walk F12's T74 already built, and asserts on
what a reader sees rather than on what the payload holds: the columns, the axis, the stated
dates, the unchanged survey, and the exports byte-identical for all three.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-14 | created | — | Pending | Holistic proof of F18 | |
| 2026-12-14 | planned | Pending | Planned | The browser spec stubs a thread holding all three shapes; the export proof is a Go test that a kind cannot change a rendering | |
| 2026-12-14 | started | Planned | InProgress | The proof is the two things T93 and T94 could not show: a browser drawing, and an export that cannot see a kind | |
| 2026-12-14 | completed | InProgress | Done | Five slices; the first payload assertion was vacuous and was moved where it could fail, and every proof was broken once to watch its test fail | |

## Requirements

- [x] One question under each of the three methods renders its own view, proved on the real
      search layer with scripted models.
- [x] `compare-sources` shows a column per work with each disagreement naming its pair.
- [x] `build-a-timeline` shows the periods in the plan's order with the dates their evidence
      states, and names the period that states none.
- [x] `literature-review` renders as it did before this feature, proved by comparing against a
      fixture captured from the current `main`.
- [x] Every citation in every view opens the same popover its prose counterpart does.
- [x] Markdown, the print page and the EPUB are byte-identical to `main` for all three methods.
- [x] A browser spec walks the two views end to end with the auth gate stubbed, per `vue.mdc`.

## Verification

- `make verify-all` green.
- The three-method walk passes; disabling a view makes its assertion fail, which is what makes
  the proof non-vacuous.
- The exports are compared to a fixture, not merely checked for a 200.

**Result.** `make verify-all` green on this branch, run in this chat: `verify`, the whole
`test-integration` tree, and `test-e2e` at 15 specs, three of them new.

**What each proof rests on.**

| Criterion | Proof |
| --- | --- |
| Three methods, three shapes | `TestOneQuestionThreeShapes` (T74's walk), now also asserting `Section.Kind` per method through `assertKinds` |
| A comparison's columns and pairs | `ComparisonView.test.ts` (9 cases) and `e2e/views.spec.ts`'s comparison test |
| A timeline's order, ranges and undated period | `TimelineView.test.ts` (9), `report-view.test.ts`'s `periodRanges`/`axisOutOfOrder`/`rangeOver` (11), and the spec's timeline test |
| The survey is unchanged | `git diff 5867c24..HEAD` on `ResearchReportMessage.vue` shows the survey's two conditions (`view === 'prose'`, `view !== 'comparison'`) evaluate exactly as `content` and `true` did; `ResearchReportMessage.test.ts` and the spec's survey test assert it draws neither view |
| A view's chip opens what the prose's does | `ComparisonView.test.ts` and `TimelineView.test.ts` assert the `aria-haspopup` trigger and that no anchor is drawn |
| Exports byte-identical | `backend/report/kind_test.go`: three exporters plus `Combine`, each comparing a report with kinds to the same report with them cleared, for all three kinds |

**Non-vacuity, each proved by breaking it and watching the right test fail.**

- An exporter that reads `Kind` (`b.WriteString(section.Kind)` in `Markdown`): all three
  subtests of `TestASectionKindChangesNoExport` and the `Combine` case failed.
- Dropping `Identity`/`Kind` in `reportTurn`: `TestTheReportTurnNamesWhatEachSectionIs` failed on
  identity.
- Setting the comparison's branch to `false`: the spec's comparison test failed on visibility.
- Setting the timeline's branch to `false`: the spec's timeline test failed on visibility.
- Making `reportView` return `'timeline'` unconditionally: the spec's survey test failed on
  count.
- Removing the field copy in `shiftReportFootnotes`: `TestTheSectionPayloadKeepsItsIdentity`
  failed (T93).

**Definition of done.**

- Correctness: every acceptance criterion traced to a named test above. This feature changed
  product code in three places — the section identity on the payload (T93), the view rule and
  its two components (T93, T94) — and each has a test that failed before it.
- Security: no new input, no new route, no new dependency. The views render model-written prose
  through the same `escapeModelHtml` path as the rest of the report, and no `v-html` was added.
- Observability: Nothing to observe — rendering on an existing path.
- Public interface: additive only, per T93; this task adds no field, route or OpenAPI entry.
- Docs: covered by T93 and T94's `concepts/research.md` paragraphs, which match what the
  components draw. No README sentence changed, and `planning/FUTURE.md` was narrowed in T94.

## Files Modified

- `backend/report/kind_test.go` — an exporter cannot see a section's kind
- `backend/research/conversation_test.go` — the report turn names each section
- `backend/research/shape_proof_integration_test.go` — the walk asserts each method's kind
- `frontend/e2e/views.spec.ts` — one stubbed thread, three shapes
- `frontend/src/components/{ComparisonView,TimelineView}.test.ts` — the chip's popover trigger

## Notes

- Reuse T74's fixture (`backend/research/shape_proof_integration_test.go`) rather than seeding a
  second corpus: ingest dedupes on the content hash, and a second walk proves the same sentence
  twice.
- The survey's "unchanged" claim needs a fixture captured before the view work lands, or it
  proves only that today's code agrees with today's code. **Reality note after T93:** capture that
  fixture from `5867c24`, the commit before the comparison view, so the claim is about the survey
  and not about itself.
- **Reality note after T94:** both views ship. `reportView` returns `'comparison'`,
  `'timeline'` or `'prose'`, and `ResearchReportMessage.vue` renders `ComparisonView` for the
  first and `TimelineView` for the second. This task proves the three shapes end to end; it does
  not build a fourth or re-test the columns and the spine, which their own component suites
  cover.
- **Reality note after T93:** the comparison's assertions exist as component tests
  (`ComparisonView.test.ts`, `ResearchReportMessage.test.ts`). This task's job is the walk and the
  browser spec, not a second unit test of the columns.
- Disabling a view to prove the walk is non-vacuous means removing its call in
  `ResearchReportMessage.vue`, as T93's own check did.

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Record the two-view proof plan. | `0aa4ffe` |
| S2 | Prove a section's kind changes no export. | `3c7ebb5` |
| S3 | Prove each method's payload names what its sections are. | `6f67b06` |
| S4 | Prove a browser draws three shapes from one thread. | `14a666d` |
| S5 | Prove a view's chip opens what the prose's chip opens. | `552ed82` |
| S6 | Record close-out for the two views. | `12a4557` |
| S7 | Record the F18 study note. | `0540626` |
| S8 | Test the claim that a compile keeps each section's identity. | `2cfddad` |
| S9 | Read a split period's date range over all its sections. | `9088965` |
| S10 | Point the notes at the function the split-period fix introduced. | — |

## Learnings

**A proof that returns early is not a proof.** The first version of this task's payload assertion
asked the store for the job's conversation and `return`ed when there was none. The walk's job has
none — `StartScoped` writes to the thread only when one is attached — so the assertion was never
reached and the test passed with `Identity` and `Kind` deleted from the payload. It was found by
running the deletion and watching nothing fail, which is the only way that class of defect shows
up: a test that skips itself looks exactly like a test that passes. The assertion now lives in a
unit test over `reportTurn`, where the conversation is a fake and cannot be absent, and that one
fails on the deletion as it should.

**An integration walk proves the search layer, not the payload.** T74's walk asserts on the
`report.Report` its `Export` returns. The browser reads the turn's payload instead, and the two
are written by different functions — `assemble` sets `Kind` on the model, `reportTurn` copies it
onto the payload. Asserting the model and calling it done would have left the exact seam this
feature sits on untested. That seam is now covered by `TestTheReportTurnNamesWhatEachSectionIs`.

**A test file that cannot fail is worse than no test.** Three of this task's exports checks
passed on the first run, which by `/task-1-plan`'s rule means they were not yet a proof. Making
an exporter read `Kind` turned all four red, so they are load-bearing; the check that produced
that evidence is the same one that found the vacuous assertion above.

**A stubbed spec's assertions must be scoped to the report they are about.** The thread in
`views.spec.ts` holds all three reports, so `page.locator('[data-testid="timeline-view"]')`
finding one was correct and my assertion that a comparison draws none was wrong. Scoping to the
report under test — `reports.nth(0).locator(...)` — is what makes each test about one shape.

Dialectic: one class captured, into `vue.mdc` at T93 — a component test asserting on rendered
markdown must wait for the parse. This task's own class, a proof that returns early on absent
fixture data, is the same shape as a check that silently skips; `enforcement.mdc` already refuses
a script that runs and refuses nothing, and a test that skips itself is not yet a check anything
can refuse.

## Manual test

1. Start the local stack with authentication; every research route needs a bearer token.

   ```bash
   make dev-up
   ```

   Success: `/readyz` reports ok.

2. Ask one question in a thread under **Compare Sources**, approve the plan, and let it finish.

   Success: the report draws **Compared side by side** with one column per work, each work's
   disagreement beside the pair it names and nowhere else.

3. Ask a second question in the **same thread** under **Build a Timeline** and approve it.

   Success: below the comparison, the new report draws **In the order you set** as a vertical
   spine with one marker per period, the dates its own evidence states, and **No date stated in
   its evidence** for a period whose cited works record none.

4. Ask a third question in the same thread under **Literature Review**.

   Success: that report renders as plain prose with **Where the sources disagree** under it —
   no columns and no spine — while the two earlier reports in the same thread keep their own
   shapes.

5. Click a citation number inside a comparison column and inside a timeline period.

   Success: both open the same popover its prose counterpart does, showing the passage and the
   work it came from.

6. Export the comparison and the timeline as Markdown, then as EPUB.

   Success: each file's per-section headings are what they were before the views existed. No
   column, spine, date line or marker appears in any export.

7. Run the browser suite, which includes the new stubbed three-shape spec.

   ```bash
   make test-e2e
   ```

   Success: `views.spec.ts` passes its three tests alongside the existing specs.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-14
**Codebase snapshot:** `f612750` (T94 closed)
**Feature:** F18
**Behavior change:** no (a proof; the one product fix it lands is described in S4)
**Irreversible:** no

### Size note

The criteria list seven bullets and most are already proved by T93 and T94's own suites. This
task's work is the two proofs neither of those could make: a browser run asserting on what a
reader sees, and a Go test asserting that a section's kind cannot change an export.

### Context for executor

The two views and the survey are each unit-tested. What is unproved is that a *browser* draws
them from a real stored turn, and that no exporter was quietly affected by `Section.Kind`.

Key files:

- `frontend/e2e/setup-panel.spec.ts` — the stub pattern to copy exactly: one `fulfill(route)`
  switch answering `/v1/auth/config`, `/v1/auth/session`, `/v1/runtime`, `/v1/facets`,
  `/v1/research/methods`, `/v1/research/suggestions` and `/v1/conversations`, then
  `page.route('**/v1/**', fulfil)` before `page.goto('/')`. Do not invent a second stub style.
- `frontend/e2e/threads.ts` — `signIn`/`open` for the *live* specs, which need an auth server and
  real jobs. This task's spec is stubbed and must not use them.
- `backend/api/conversations.go:~151` — the detail response: each message carries `kind`,
  `payload` and `citations`, which is the shape the stub must produce for a `research_report`
  turn to render.
- `backend/report/report.go` — `Markdown`, `PrintHTML`, `EPUB`; none reads `Section.Kind`, which
  is the claim this task proves rather than assumes.
- `backend/report/synthesis.go` — `Combine`, which now carries `ID` and `Kind`; the compile path
  is the one place an exporter meets a kind it did not produce.
- `backend/research/shape_proof_integration_test.go` — T74's three-shape walk. Read it; do not
  write a second one.
- `frontend/playwright.config.ts` — `testIgnore` unless `TRIBUTARY_E2E_LIVE=1`; a new stubbed
  spec belongs outside that list, so it runs in CI.

Invariants that apply:

- A stubbed spec must stub the boundary the app actually reads (`vue.mdc`: an e2e stub that
  answers a flow the app no longer runs passes while proving nothing).
- A shared spec helper waits on a structural anchor (`textarea[name="message"]`), never on copy.
- Element screenshots of a node inside a scrolling panel hang the run; take a viewport shot.
- No test calls a paid API. The integration walk uses `//go:build integration` and scripted
  models.

### Binding decisions

1. **The browser proof is one stubbed spec with a thread holding all three report turns.** Three
   specs would sign in and stub three times to prove one sentence, and a thread genuinely holds
   three reports when a reader asks three questions in it.
2. **The export proof is a Go test, not a browser assertion.** An export is bytes; comparing
   `Markdown()`, `PrintHTML()` and `EPUB()` for a report with kinds against the same report with
   kinds stripped is exact, where a browser check would be a sample.
3. **The survey fixture is captured before the feature.** The survey case asserts against text
   the tests already pin rather than a fresh golden file, so the claim is "a survey still renders
   its prose and no columns", which is what the risk actually is.
4. **The integration walk is T74's, extended only where it does not already assert.** T93 and T94
   changed the payload, not the writer, so the walk needs its section-identity assertion added
   if it lacks one and nothing else.
5. **No product code changes unless a proof fails.** This task is a proof; a failure is a defect
   found, fixed, and recorded.

### Steps

1. **S1 — record this plan.** Fill this section, set Status `Planned`, add the Status History
   row, update the INDEX row. → verify: this file's header reads `**Status**: Planned`.

2. **S2 — an exporter cannot see a section's kind.** Write the test first in
   `backend/report/kind_test.go`: build one report whose sections carry `ID` and `Kind`, and the
   same report with both cleared; assert `Markdown()`, `PrintHTML()` and the EPUB bytes are
   identical. → verify: it fails only if an exporter reads `Kind`; if it passes first, delete it
   and say the claim was already true, because a test that cannot fail is not a proof.

3. **S2, continued — the compile path.** Add a case to the same file for `Combine` of two turns
   whose sections carry kinds: assert the merged report exports identically to the same merge
   with kinds cleared. → verify: both cases green.

4. **S3 — the identity survives the walk.** Read
   `backend/research/shape_proof_integration_test.go`; add one assertion per method's subtest
   that the payload's sections carry the identity and kind the method implies (a work per
   section under `compare-sources`, a period per section under `build-a-timeline`, a sub-question
   id under `literature-review`). → verify: `go -C backend test -tags integration ./research/
   -run TestOneQuestionThreeShapes` green for all three subtests.

5. **S4 — the browser sees three shapes.** Write `frontend/e2e/views.spec.ts` from
   `setup-panel.spec.ts`'s stub: one thread whose messages hold a plan and three report turns —
   comparison, timeline and survey — each with the payload T93 and T94 made renderable. Assert
   the comparison draws columns and no axis, the timeline draws the axis with one undated period
   named as such, and the survey draws neither. → verify: `make test-e2e` green with the new spec
   included in the stubbed run.

6. **S5 — the non-vacuity record.** Remove `ComparisonView`'s call, confirm the spec fails, restore
   it; remove `TimelineView`'s call, confirm, restore. Record both in Verification. Then run
   `make verify-all`. → verify: green, and the two failures are recorded.

### Tests to add

- `backend/report/kind_test.go` — a section's kind cannot change any exporter's bytes, including
  after `Combine`.
- `frontend/e2e/views.spec.ts` — the stubbed three-shape walk.
- `backend/research/shape_proof_integration_test.go` — one identity assertion per subtest.

### Commit subjects

1. `F18 T95 S1 Record the two-view proof plan.`
2. `F18 T95 S2 Prove a section's kind changes no export.`
3. `F18 T95 S3 Prove each method's payload names what its sections are.`
4. `F18 T95 S4 Prove a browser draws three shapes from one thread.`
5. `F18 T95 S5 Record close-out for the two views.`

### Verify commands

- `go -C backend test ./report/ -run 'TestASectionKind|TestACombinedReport'`
- `go -C backend test -tags integration ./research/ -run TestOneQuestionThreeShapes`
- `make verify-all`

### Risks / pitfalls

- **A spec whose stub answers a payload shape the app no longer reads** passes while proving
  nothing. The stub must produce exactly what `/v1/conversations/{id}` returns: `kind`,
  `payload`, `citations` per message.
- **A stubbed report turn needs its `content`** or the prose path draws nothing, and the survey
  case would pass for the wrong reason.
- The e2e run starts Vite on 4173 and takes a minute to come up; a spec that navigates before
  the app is ready fails on the first widget.
- Adding a spec to `testIgnore` would hide it from CI; it belongs in the stubbed list.
- T74's walk asserts structure; an identity assertion added there must not depend on which work
  the writer names first.

### Pause points

- none. No auth, no migration, no deletion, no paid call.

### Out of scope

- A fourth view, or a change to any prompt, planner, writer, reviewer or method document.
- Re-proving the columns or the spine at unit level; their own suites cover them.
- A live spec that spends model calls. That stays `TRIBUTARY_E2E_LIVE=1` only.
