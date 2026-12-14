# T95 — The two views, proved against a survey that did not change

**Status**: InProgress
**Feature**: F18
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T94
**Next**: —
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

## Requirements

- [ ] One question under each of the three methods renders its own view, proved on the real
      search layer with scripted models.
- [ ] `compare-sources` shows a column per work with each disagreement naming its pair.
- [ ] `build-a-timeline` shows the periods in the plan's order with the dates their evidence
      states, and names the period that states none.
- [ ] `literature-review` renders as it did before this feature, proved by comparing against a
      fixture captured from the current `main`.
- [ ] Every citation in every view opens the same popover its prose counterpart does.
- [ ] Markdown, the print page and the EPUB are byte-identical to `main` for all three methods.
- [ ] A browser spec walks the two views end to end with the auth gate stubbed, per `vue.mdc`.

## Verification

- `make verify-all` green.
- The three-method walk passes; disabling a view makes its assertion fail, which is what makes
  the proof non-vacuous.
- The exports are compared to a fixture, not merely checked for a 200.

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
| S4 | Prove a browser draws three shapes from one thread. | — |
| S5 | Record close-out for the two views. | — |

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
