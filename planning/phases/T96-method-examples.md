# T96 — The examples name the method they are for

**Status**: Done
**Feature**: F18
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T95
**Next**: T97
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-14 | created | — | Pending | Requested as F12C, kept on F18's task list | |
| 2026-12-14 | planned | Pending | Planned | Twelve slices; five binding decisions recorded from six grilling rounds | |
| 2026-12-14 | started | Planned | InProgress | The pool gains a method, the client gains a control over it, and a click stages instead of asking | |
| 2026-12-14 | completed | InProgress | Done | Fourteen slices; `make verify-all` green, and both the works round trip and the panel's draft-derived order were proved by breaking them | |

## Description

Path: a reader opens a new chat → picks a method beside the examples → sees three questions
written for that method → clicks one → the question is staged with that method, not sent.

Today every example is a survey question, so a reader who wants a comparison or a chronology is
offered neither. This task gives the pool a method, generates two more pools of a hundred, and
puts a three-way control over the empty state. A click stages the question: it sets the method,
fills the composer and points at the two next actions.

## Requirements

- [x] `research_suggestions` carries a `method` (text plus a named CHECK, defaulting to the
      survey so the existing rows backfill without a rewrite) and the `works` a comparison names.
- [x] `GET /v1/research/suggestions` answers every method's pool in one response, replacing
      `questions` with a per-method map, and `backend/openapi.yaml` matches.
- [x] Each method has its own prompt file; the survey's prompt and its naming caps are untouched.
- [x] The compare prompt asks for questions that set two real corpus works against each other, and
      generation drops any example whose works the corpus does not hold.
- [x] The timeline prompt asks for questions whose period is stated in the question's own words,
      because the plan derives its periods from them.
- [x] The empty state draws one control for the three methods, and each method keeps its own
      three for the session.
- [x] A click sets the method, prefills the composer, pulses Start research and explains the two
      next actions; it starts no job.
- [x] The research setup puts the method's required input directly under the method picker, and
      follows the method being chosen rather than the one last saved.

## Verification

- `make verify-all` green: `verify`, the whole `test-integration` tree, and `test-e2e` at 15
  specs.
- The staged click starts no job: `ChatView.test.ts` asserts no `POST /v1/research` leaves the
  page, that the composer holds the question, and that the tip is on screen.
- Switching methods and back shows the same three questions.

**What each requirement rests on.**

| Requirement | Proof |
| --- | --- |
| A method and its works on each example | `TestSuggestionsKeepTheWorksAComparisonNames` and `TestReplacingOneMethodLeavesTheOthers` (integration), the first proved by writing an empty `works` and watching it fail |
| One response, every pool | `TestSuggestionsAnswersOnePoolPerMethod`, `TestSuggestionsOmitsAMethodWithNoExamples`, `TestSuggestionsSurvivesAnUnwiredReader`, and `TestRoutesMatchSpec` against the updated spec |
| Its own prompt per method | `TestGenerateSuggestionsAsksThePromptWrittenForTheMethod`, one case per method, each asserting a sentence only that file carries |
| Two real works, and no invented title | `TestGenerateSuggestionsDropsAComparisonNamingAnUnknownWork`, `…NamingOneWork`, `…KeepsTheCorpusSpellingOfEachWork`, `…DropsATitleThatDoesNotReadAsAName` (subtitle, question, one word) |
| A stated period in the question | The timeline prompt's own text, pinned by `TestGenerateSuggestionsAsksThePromptWrittenForTheMethod`; the pool is read by hand at close-out because the suggestion writer has no eval baseline |
| The control, and each method's three | `NewResearchSession.test.ts`: segment order, a disabled segment for an unwritten pool, per-method memory across a round trip, and a fixed bubble height that keeps a longer question from moving the composer |
| A click stages | `NewResearchSession.test.ts` for the event's three parts, `ChatView.test.ts` for the composer, the tip and the absent request |
| The required input under its method | `ResearchScopePanel.test.ts`: the works card and the period card each directly after the picker, the accent card's classes and caption, and the draft-derived order proved by reverting `methodName` to `props.method` and watching it fail |

## Files Modified

- `backend/database/migrations/00022_suggestion_method.sql` — the method and works columns
- `backend/database/queries/{suggestions,facets}.sql` and the regenerated `backend/database/sqlc/`
- `backend/database/store/{suggestions,facets}.go` and their integration tests
- `backend/search/{facets,search}.go` — `Work` and the `WorkSource` interface
- `backend/research/{suggestions,suggester}.go`, `suggestions_test.go`, `suggestions_method_test.go`
- `backend/prompts/research_suggestions_compare.prompt`, `…timeline.prompt`
- `backend/api/suggestions.go` and its test; `backend/stack/suggestions.go`; `backend/openapi.yaml`
- `frontend/src/lib/research.ts` — `Suggestion`, `SuggestionPools`
- `frontend/src/components/{NewResearchSession,ResearchScopePanel,MethodBadge}.vue` and tests
- `frontend/src/views/ChatView.vue` and test; `frontend/src/style.css`; the three e2e stubs

## Notes

Requested as F12C, and kept on F18's intent and task list rather than given its own feature id,
because it extends the two methods F18 gave a view: a reader can now reach those views from the
empty state.

- **S6 was folded into S5.** The handler's return type and the store's signature cannot land in
  separate commits without a commit that does not build, so the prompt, generation and API work
  is one slice.
- **S7 and S8 are each unbuildable alone.** The client's return type and the component's prop
  cross a file boundary, so a typecheck of either snapshot in isolation fails. The tip is green;
  the intermediate snapshots are not, and this is recorded rather than rewritten.
- The two new pools are written by the startup refresher on the first deploy after merge: it
  fills only what is missing, so the survey's hundred are untouched.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-14
**Codebase snapshot:** `c14c30e` (T95 closed, PR #45 open)
**Feature:** F18
**Behavior change:** yes
**Irreversible:** no

### Size note

Eight acceptance criteria, which is past the five that normally ask for a split. It stays one task
because the criterion that matters — a click stages a question with its method — cannot be
satisfied by half of it: a control with no pools behind it, or pools with no control, are both
dead. The plan therefore carries twelve slices rather than widening into a second task.

### Binding decisions

1. **This lands on `T95-two-views-proof`, not a new `T96-…` branch.** The human asked for the
   change to join the open pull request (#45). `/task-1-plan` would open its own branch; the
   instruction overrides it. Commits are `F18 T96 Sn` on the current branch.
2. **`method` is `text` with a named CHECK, not a Postgres `ENUM`.** An enum pins the pool to the
   three shipped methods and needs `ALTER TYPE … ADD VALUE` for any later one, which cannot run in
   the transaction that inserts it. The three methods are hardcoded in the client for the MVP
   regardless, so the column stays open at no cost.
3. **`GET /v1/research/suggestions` answers every method's pool and drops `questions`.** This is a
   breaking change to a published schema, recorded here as the decision; docs and e2e stubs move
   with it.
4. **Each pool travels whole; the client chooses.** Three-at-a-time and reshuffling become client
   operations, which is what makes per-method memory and "the same three on return" possible
   without a request. `PickSuggestions` and `SuggestionPick` lose their caller and are deleted.
5. **No dates in the payload; the picker adopts the years the question states.** The pool carries
   no `from`/`to` — the period lives in the question's own words, and `yearsIn` reads it in the
   client on selection. **Reversed during close-out:** the first version left the picker on All
   time, and the operator reported a timeline example that says "between 1960 and 1991" showing
   All time, which contradicts the question in the box. The picker now adopts those two years as
   whole-day bounds. The original worry stands and is accepted: `filter_published_at` compares a
   work's *own* publication date, so a stated 1960–1991 period does not search works written later
   about that era. The reader sees the period, can change it, and the sentence in the box says the
   same thing the control does.
6. **Generation is per method and fills only what is missing**, on the existing corpus
   fingerprint. The survey's hundred are never rewritten by this task.
7. **The compare prompt asks for four shapes**: shared claim with opposite conclusions; a reply;
   the same question sixty years apart; a mechanism in dispute. Each names exactly two works.
8. **Two works are named by title, or by surname when the title exceeds six words.**
9. **A title is unnameable when it exceeds 60 characters, contains `:` or `?`, or is one word.**
   Enforced in Go against the catalogue the prompt was given, not by instruction alone.
10. **A timeline question states its years in its own text.** A named era may appear beside them,
    never instead of them: the plan derives its periods from the question's words.

### Context for executor

The empty state draws from one stored pool of a hundred survey questions. This task makes the pool
per method, generates two more, and puts a three-way control over the empty state. A click stages
a question: it sets the method, prefills the composer, pulses Start research, and opens one
tooltip. It starts no job.

Key files:

- `backend/database/migrations/00022_suggestion_method.sql` — new; `00021` is the highest today.
- `backend/database/queries/suggestions.sql` — insert, list, delete. All three change.
- `backend/database/store/suggestions.go` — `ReplaceSuggestions`, `Suggestions`.
- `backend/database/store/suggestions_integration_test.go` — the round-trip proof to extend.
- `backend/database/queries/facets.sql` + `backend/database/store/facets.go` +
  `backend/search/facets.go` — the wider work catalogue (`suggestionFacets` interface at
  `facets.go:89`).
- `backend/research/suggestions.go` — `SuggestionStore`, `GenerateSuggestions`, `limitNaming`,
  `cleanQuestions`, `suggestionFacetLines`, `EnsurePool`, `PickSuggestions`.
- `backend/research/suggester.go` — the read path.
- `backend/prompts/research_suggestions.prompt` — v2 today; the survey's file, untouched.
- `backend/api/suggestions.go` — the handler and its `SuggestionReader`.
- `backend/openapi.yaml` — `ResearchSuggestions` at line 135, the path at 1347.
- `frontend/src/lib/research.ts` — `listSuggestions` at line 293.
- `frontend/src/components/NewResearchSession.vue` — the empty state.
- `frontend/src/views/ChatView.vue` — `askResearch` at 440, `scopeMethod` at 162, the empty-state
  `@ask="askResearch"` at line 1705.
- `frontend/src/components/ResearchScopePanel.vue` — `worksMode`/`worksFirst` at 145–152,
  `needsRange` at 172, the panel body at 456–610.
- `frontend/e2e/setup-panel.spec.ts:57`, `status-band.spec.ts:75`, `views.spec.ts:180` — the three
  suggestion stubs.

Invariants that apply:

- Generated code is never hand-edited: edit queries or the migration, then `make sqlc`, which also
  regenerates the ERD into `docs/src/content/docs/reference/schema.md`.
- A new column needs its field set on every read path, and only an integration test proves it
  (`database.mdc`). `works` is exactly that column.
- The suggestion writer has no eval baseline; its output is judged by reading the pool.
- No test calls a paid API. The two new pools are generated by the close-out run, never by a test.
- A block that appears after first paint belongs in the layout from the start (`vue.mdc`): the
  control renders only once its pools have arrived, as `startReady` already gates the screen.
- No `git add -A`; stage named paths. No push until the feature finish sequence.

### Steps

1. **S1 — the grilling skills ask their rounds in the selector.** The two files edited earlier this
   session: `~/.cursor/skills/grilling/SKILL.md` and `.cursor/skills/grill-me/SKILL.md` (the latter
   also gains `AskQuestion` in `allowed-tools` and a verification line). → verify: `grep -c
   AskQuestion .cursor/skills/grill-me/SKILL.md` is at least 3, and the working tree's other change
   is only the planning files from S2.

2. **S2 — record this plan.** Fill this section's Status History, set Status `Planned`, keep the
   INDEX row and the T95 `Next` pointer that the stub already set. → verify: this file's header
   reads `**Status**: Planned` and `planning/phases/INDEX.md` lists `T96`.

3. **S3 — the pool knows which method it is for.** Write the failing test first in
   `backend/database/store/suggestions_integration_test.go`: store a compare pool whose first
   example names two works, read it back, assert the method and the works survive. → verify: it
   fails to compile or fails on the missing `works`. Then `00022_suggestion_method.sql`:

   ```sql
   -- +goose Up
   ALTER TABLE research_suggestions
     ADD COLUMN method text NOT NULL DEFAULT 'literature-review',
     ADD COLUMN works text[] NOT NULL DEFAULT '{}',
     ADD CONSTRAINT research_suggestions_method
       CHECK (method IN ('literature-review', 'compare-sources', 'build-a-timeline'));
   -- +goose Down
   ALTER TABLE research_suggestions DROP CONSTRAINT research_suggestions_method,
     DROP COLUMN works, DROP COLUMN method;
   ```

   Then the queries: `InsertResearchSuggestion` carries `method` and `works`,
   `ListResearchSuggestions` returns `id, method, question, works` for a fingerprint, and
   `DeleteResearchSuggestions` gains a method so one method can be replaced without touching the
   others. `store/suggestions.go` grows a `Suggestion{Question string; Works []string}` type and
   `ReplaceSuggestions(ctx, fingerprint, method, []Suggestion)`. Run `make sqlc`. → verify:
   `go -C backend test -tags integration ./database/store/ -run TestSuggestions` green, including
   the new round trip, and `make erd-check` clean.

4. **S4 — the prompt can name real works to compare.** Add `FacetWorks` to
   `backend/database/queries/facets.sql`: up to 120 works of any kind with title, authors, year
   and kind, ordered by title so the prompt is stable. Thread it through `store/facets.go`,
   the `suggestionFacets` interface and `search.Facets.Works`. → verify: an integration test
   asserting the query returns a title the sample corpus holds and never more than 120.

5. **S5 — a failing test per generation rule, then the rules.** In
   `backend/research/suggestions_test.go` write cases first, each failing:

   - a compare answer naming a work the corpus lacks has that example dropped;
   - a compare answer naming one work is dropped;
   - a title over 60 characters, containing `:` or `?`, or one word, is dropped;
   - fewer than the ceiling is accepted rather than topped up;
   - the survey's answer is still filtered by `limitNaming` and a compare answer is not.

   Then the three prompts: `research_suggestions_compare.prompt`,
   `research_suggestions_timeline.prompt` (each `metadata.version: v1`), beside the survey's own
   file, which does not change. `GenerateSuggestions` becomes
   `GenerateSuggestions(ctx, deps, method, facets)`, choosing a prompt per method, appending the
   wider catalogue only for the two new methods, and returning `[]Suggestion`. `EnsurePool` loops
   the three methods and generates only those with no rows. → verify: `go -C backend test
   ./research/ -run TestGenerateSuggestions|TestEnsurePool` green, and
   `go -C backend test ./prompts/` green for the new files' versions.

6. **S6 — the endpoint answers every method.** `api/suggestions.go` returns
   `{"pools": {method: [{"question": …, "works": […]}]}}`; `SuggestionReader` returns
   `map[string][]research.Suggestion`; `suggester.go` returns all pools for the fingerprint and
   `PickSuggestions`/`SuggestionPick` are deleted with their tests. `openapi.yaml`:
   `ResearchSuggestions` becomes `{pools: object with additionalProperties: array of items}`, no
   `questions` property. → verify: `go -C backend test ./api/ -run TestSuggestions` and
   `TestRoutesMatchSpec` green.

7. **S7 — the client reads a pool per method.** `lib/research.ts`: `listSuggestions` returns
   `Record<string, Suggestion[]>` and drops methods with no examples. Re-point the three e2e
   stubs at the new body. → verify: `yarn -C frontend vitest run src/lib` green and
   `yarn -C frontend typecheck` reports no error (it must be run with `-p tsconfig.app.json`).

8. **S8 — the empty state picks a method.** `NewResearchSession.vue` gains the conjoined
   three-part control from a `methods` prop (hardcoded three, `METHOD_ORDER`) under the Example
   questions subheader. It owns the per-method three (`Record<string, string[]>`), and draws from
   a method's pool only when that method has no three yet. A method with an empty pool shows its segment
   disabled with a tooltip; all three empty renders no examples section at all. Tests: switching
   and returning keeps the three; an empty pool disables its segment.
   → verify: `yarn -C frontend vitest run src/components/NewResearchSession.test.ts` green.

9. **S9 — a chosen example is staged, not sent.** `ChatView.vue` replaces the empty state's
   `@ask="askResearch"` with a `stageExample(question, method)`: it sets `scopeMethod`, clears
   `scopeWorks`/`scopeFocusOnly` when the method declares no works control (from
   `researchMethods`), fills the composer through `composerDraft` (silently when empty, otherwise
   behind a confirm), sets a `stagedPulse` flag and opens a `stagedTip` tooltip anchored to the
   Start research button. Both clear on any of: a keystroke in the composer, opening the setup
   strip, submit, Escape, or another example. The pulse is a keyframe in `style.css`
   gated on `prefers-reduced-motion`. A test asserts no `POST /v1/research` leaves the page on a
   click, and that the composer holds the question. → verify: `yarn -C frontend vitest run
   src/views/ChatView.test.ts` green.

10. **S10 — the setup follows the method being chosen.** `ResearchScopePanel.vue` derives
    `worksMode`, `worksFirst` and `needsRange` from the **draft** method while staging, so
    choosing Compare Sources in the open panel moves the works card up and relabels it. The date
    block gains the same placement rule and moves directly under the picker. Both render as an
    accent card — a muted surface, an accent left rule, and the method's own `requirement`
    sentence as its caption — with a destructive edge while the requirement is unmet. Tests: the
    order in staging follows the draft, not the saved method (today's bug); the accent classes
    and the caption are present; the destructive edge appears only when unmet.
    → verify: `yarn -C frontend vitest run src/components/ResearchScopePanel.test.ts` green,
    including the two ordering cases that exist today.

11. **S11 — a question its method cannot run is refused at the composer.** The composer refuses a
    submit whose method declares a requirement the current setup does not meet (a comparison with
    fewer than two works), showing that requirement's sentence as the hint rather than raising a
    toast after the request. Test: a compare method with no works leaves `POST /v1/research`
    unrequested and the sentence on screen. → verify: `yarn -C frontend vitest run
    src/views/ChatView.test.ts` green.

12. **S12 — describe the examples and the staging click.** `docs/src/content/docs/concepts/web-app.md`
    (the empty state) and `concepts/research.md` (the panel's order and the accent card) state
    what ships. → verify: `go -C backend test ./api/ -run TestDocs` green.

13. **S13 — close out.** `make verify-all` green, then the capped generation run: start the local
    stack with the model configured, let the startup refresher write the two pools, and read them
    by hand. → verify: `curl` of `/v1/research/suggestions` returns three non-empty pools, and 40
    example questions read as genuine two-work comparisons and dated periods.

### Tests to add

- `backend/database/store/suggestions_integration_test.go` — a compare pool's works survive a
  round trip; replacing one method leaves the others.
- `backend/database/store/facets_integration_test.go` (or the existing facet test) — the work
  catalogue is capped and real.
- `backend/research/suggestions_test.go` — works resolved, one-work and unknown-work dropped, the
  three title rules, a short pool accepted, naming capped for the survey only.
- `backend/api/suggestions_test.go` — the per-method body, empty pools included.
- `frontend/src/components/NewResearchSession.test.ts` — per-method memory, empty pool, reserved heights.
- `frontend/src/views/ChatView.test.ts` — a staged click sends nothing, sets the method, keeps
  works only under a method that offers them, and the composer refuses an unmet requirement.
- `frontend/src/components/ResearchScopePanel.test.ts` — draft-derived order, accent card, edge.

### Commit subjects

1. `F18 T96 S1 Ask every grilling round through the question selector.`
2. `F18 T96 S2 Record the method-example plan.`
3. `F18 T96 S3 Carry a method and its works on each example.`
4. `F18 T96 S4 Name the works a comparison may draw on.`
5. `F18 T96 S5 Ask each method for its own examples and serve every pool.`
6. `F18 T96 S7 Read the examples a method at a time.`
7. `F18 T96 S8 Let the empty state pick a method.`
8. `F18 T96 S9 Stage a chosen example instead of asking it.`
9. `F18 T96 S10 Put each method's required input under its name.`
10. `F18 T96 S11 Wear each method's own hue on its badge.`
11. `F18 T96 S12 Refuse a question its method cannot run.`
12. `F18 T96 S13 Describe the method examples in the docs.`
13. `F18 T96 S14 Read the overlay's effect in the document's own coordinates.`

S6 is absent because the handler's return type cannot land apart from the store's signature
without a commit that does not build; it is folded into S5. S14 carries the examples panel's trim
and the overlay proof that trim forced, neither of which this plan foresaw.

### Verify commands

- `go -C backend test ./research/ ./api/ ./prompts/`
- `go -C backend test -tags integration ./database/store/`
- `yarn -C frontend vitest run`
- `yarn -C frontend typecheck`
- `make verify-all`

### Risks / pitfalls

- **A migration the ERD parser misreads.** `backend/erd` types a column from raw regex text; a
  `CHECK` naming a list is fine, but keep it one `ADD CONSTRAINT` clause so the diagram and the
  migration agree. `make erd-check` is the gate.
- **A `works` array written as NULL.** A nil `[]string` is SQL NULL and the column is `NOT NULL`;
  convert at the boundary (`nonNilStrings` already exists in the store package).
- **A breaking payload that leaves a stub behind.** All three e2e stubs answer
  `/v1/research/suggestions`; a missed one fails only in the browser suite, which `make verify`
  does not run.
- **Reusing `startReady` for the new control.** The screen renders only once its data has settled;
  a control added outside that gate reintroduces the layout shift `vue.mdc` records.
- **A tooltip anchored to a disabled button.** The Start research button is disabled while a
  stream runs, and a disabled element swallows hover and focus; anchor the tooltip to a wrapper,
  as the follow-up action tips already do.
- The e2e run starts Vite on 4173 and takes a minute to come up.

### Pause points

- **The generation run in S13 calls a paid model twice (~10k output tokens each).** It waits for an
  explicit human yes and a stated cost cap before it runs. Nothing else in this task spends money:
  every test uses a scripted fake.

### Out of scope

- A fourth method, and any example pool for an operator-defined method.
- Storing a period in the example payload: the years are read from the question in the client.
- Regenerating the survey's existing hundred examples.
- Any change to the survey prompt, `limitNaming`'s caps, or the planner, writer or reviewer.

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Ask every grilling round through the question selector. | `522f544` |
| S2 | Record the method-example plan. | `bbf08d0` |
| S3 | Carry a method and its works on each example. | `5d7f8d7` |
| S4 | Name the works a comparison may draw on. | `edca01d` |
| S5 | Ask each method for its own examples and serve every pool. | `0e653a3` |
| S7 | Read the examples a method at a time. | `01edb2c` |
| S8 | Let the empty state pick a method. | `8cfca14` |
| S9 | Stage a chosen example instead of asking it. | `7a3f612` |
| S10 | Put each method's required input under its name. | `f545785` |
| S11 | Wear each method's own hue on its badge. | `67d7bb1` |
| S12 | Refuse a question its method cannot run. | `3ad32e4` |
| S13 | Describe the method examples in the docs. | `3a9d520` |
| S14 | Read the overlay's effect in the document's own coordinates. | `62e1b37` |
| S15 | Record close-out for the method examples. | `4567b18` |
| S16 | Record the F18 study note's method-example flow. | `9a01156` |
| S17 | Prove the method column refuses a method it does not name. | `de26e68` |
| S18 | Prove a timeline example inherits no comparison works. | `9427b22` |
| S19 | Name every slice in the task's own record. | `4dca1a1` |
| S20 | Offer a month and year beside the calendar's grid. | `424230a` |

## Learnings

**A click that scrolls reads as a click that moves the page.** The panel-overlay proof compared
screen coordinates before and after opening the setup, and failed by 306px once the examples grew
a bordered area. The page had not reflowed: the click scrolled the start screen by exactly the
difference, because the strip now sat below the fold and focusing it brought it into view. Two
coordinates, `0` and `306`, reconciled the whole discrepancy. The fix measures in the scroll
container's own coordinates, and it was made load-bearing by making the dock's body participate in
layout — 476px of real reflow then failed it.

**A prop change and its caller are one commit.** S8 changed `NewResearchSession`'s prop from
`string[]` to a per-method map, while `ChatView` still passed the old type. `make verify-fast` runs
`web-typecheck` against the working tree, so the commit passed the gate while `git show` of that
commit does not typecheck alone. Worth knowing before splitting a change across a component
boundary: the gate is about the tree, not about the commit's own snapshot.

**A guard with no reachable path is not yet a guard.** The first version of the composer's
requirement refusal could never fire: `scopeMethod` was only ever set by choosing an example,
which already satisfies the requirement, or by saving the panel, which blocks while it is unmet.
The test for it was unwritable until the method list itself made the filter method the default,
which is the one path where a reader can be holding a comparison with no works.

Dialectic: one class captured, into `vue.mdc` at S14 — a browser proof of "nothing moved" must
measure in the scroll container's coordinates, because a click can scroll the page it opens over.

## Manual test

1. Start the local stack with authentication; every research route needs a bearer token.

   ```bash
   make dev-up
   ```

   Success: `/readyz` reports ok.

2. Open a new chat and read the examples panel.

   Success: a bordered area on a muted surface, open by default, with a chevron that folds it
   away; a three-part control naming Literature Review, Compare Sources and Build A Timeline; and
   three questions.

3. Choose **Compare Sources**, then **Literature Review**, then **Compare Sources** again.

   Success: the second visit shows the same three comparison questions as the first, and the
   composer has not moved.

4. Click a comparison question.

   Success: the question fills the box, **Start research** pulses, a tip names the two next
   actions, the **RESEARCH SETUP** badge reads COMPARE SOURCES in its indigo tint, and no research
   starts until Start is pressed.

5. Open **Research setup**.

   Success: **Works to compare** sits directly under the Method picker as a tinted card carrying
   the method's own requirement sentence, edged in red while fewer than two works are chosen, and
   the chosen works are already the two the question named.

6. Choose **Build A Timeline** in the panel's picker.

   Success: the works card is replaced, without closing the panel, by the period card in the same
   position, and the badge turns cyan.

7. Press **Start research** with a comparison selected and no works.

   Success: nothing is sent, the setup opens, and the requirement sentence appears beside the
   Start button.

8. Read the three pools directly, which is how a prompt change is judged without an eval baseline.

   ```bash
   curl -s -H "Authorization: Bearer $TOKEN" http://127.0.0.1:8080/v1/research/suggestions \
     | python3 -c 'import json,sys; p=json.load(sys.stdin)["pools"]; [print(k, len(v), v[0]) for k,v in p.items()]'
   ```

   Success: three keys, each with examples; a comparison's first entry names two works the corpus
   holds; a timeline's carries a period in its own words.

9. Run the browser suite, which includes the overlay proof this task repaired.

   ```bash
   make test-e2e
   ```

   Success: 15 specs pass, including `setup-panel.spec.ts`'s "opening the setup panel moves
   nothing behind it".
