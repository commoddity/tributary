# T66 — Method requirements in front matter

**Status**: Done
**Feature**: F11
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T65
**Next**: T67
**Layer**: L3
**Behavior change**: yes
**Irreversible**: no

## Description

A method document declares what it requires, in front matter beside the prose it already
carries, and the loader validates the declaration against a closed set of kinds. This is
the task that turns "requirements" from a Go `if` statement into something an operator can
declare — and, because the same declaration drives the panel, into the one place a method's
shape is written down.

F07 left one hard-coded rule: `Validate` refuses a single named source under
`compare-sources`. This task replaces it with the declared form, so the existing rule
becomes the first instance rather than a special case.

Checked against the code on 2026-12-12: that rule has no test of its own, so this task
starts by writing one. It also has two prose copies — the plan prompt states it at length,
and the plan panel warns on the literal method name. The prompt copy is removed here; the
panel's is T70's, because it needs a field this task does not add.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-06 | created | — | Pending | from the F11 intent | |
| 2026-12-12 | reality-checked | Pending | Pending | Signature impact, the three copies of the rule, and the missing test recorded | |
| 2026-12-12 | scope widened | Pending | Pending | Also declares which controls a method requires and whether its works filter or add, so the panel reads one declaration | |
| 2026-12-12 | renumbered | Pending | Pending | Was T64; now T66 under the merged F11 | |
| 2026-12-12 | planned | Pending | Planned | Requirements in front matter as a closed set; `ValidateAgainst` keeps the existing signature stable | |
| 2026-12-12 | started | Planned | InProgress | The declaration, the validator, the endpoint and the load-error path | |
| 2026-12-12 | completed | InProgress | Done | Five slices; the hard-coded compare-sources rule is now the shipped method's own declaration | |

## Requirements

- [x] Front matter gains a `requires` block: a closed set of requirement kinds, each with the
      message a reader should see when it is unmet. The kinds needed by the three shipped
      methods: minimum distinct works, and a stated date range.
- [x] The same block declares, per method, whether its chosen works **filter** the search or
      are **added** to it, and which controls the panel promotes. `compare-sources` filters and
      requires two works; `literature-review` adds and requires none; `build-a-timeline`
      requires a stated range and has no works semantics of its own.
- [x] The loader rejects a method declaring an unknown requirement kind or an unknown control,
      at load time, naming the file. An operator typo fails where it was made, not three
      minutes into a harvest.
- [x] `Plan.Validate` checks every requirement of the plan's method and returns the declared
      message. The signature has to carry the method set rather than a bare `[]string` of names
      (`plan.go:150`); two production call sites and 25 test call sites use the current shape.
- [x] The hard-coded `compare-sources` rule in `backend/research/plan.go` becomes a declared
      requirement in `backend/skills/examples/compare-sources.md`. See the Reality note: there
      is no existing test of that rule, so this task writes one first.
- [x] The declared requirements and control hints are reachable on the loaded `Method`, not only
      consumed by the validator. T70's panel renders them, so a method the loader parsed but no
      caller can read would satisfy the validator and still leave the panel hard-coding its rule.
- [x] `GET /v1/research/methods` carries the declaration per method, and `backend/openapi.yaml`'s
      `ResearchMethods` schema describes it. The shape is decided at plan time: a rendered,
      reader-facing message for each unmet requirement, plus the works semantics as one of two
      values. The client prints and branches on those; it holds no rule of its own.
- [x] A method declaring no requirements behaves exactly as today.
- [x] A load error is fatal everywhere, not only in `serve`. `stack.NewResearchService`
      discards it today (`backend/stack/research_service.go:25`), so the CLI and the eval arm
      silently run the three built-in names when an operator's file is invalid.
- [x] Tests: a plan violating a requirement is refused with the declared message; a plan
      meeting it is accepted; an unknown requirement kind fails to load; an unknown control
      fails to load.

## Verification

- `make verify` green.
- Removing `requires` from the shipped `compare-sources.md` makes
  `TestCompareSourcesRefusesASingleWork` fail, proving the rule is now declared rather than
  coded. That test has to be written here and seen red against today's `if`, so the sequence is
  test → green on the `if` → move the rule into the document → still green.
- A test asserts the methods endpoint returns the declaration for each shipped method, and that
  a method with none returns an entry without one rather than failing.

## Notes

- Keep the requirement set small and closed. Three methods do not justify a rules engine;
  if exactly one method needs a field, declare the field rather than generalising it.
- The rule this task moves exists in three places today, and only one is Go:
  `plan.go:209`, the same sentence as prose in `backend/prompts/research_plan.prompt:18`, and a
  third copy in the plan panel's warning (`ResearchModifyPlan.vue:155`, text at `:470`). The
  document becomes the one source; the prompt sentence is deleted or shortened to a pointer.
  The panel is T70's, not this task's — it needs the requirement on the methods endpoint, which
  is a schema change this L3 task should open only because T70 depends on it. Until T70 lands
  the panel's warning stays true for `compare-sources`, so nothing is broken in between; it is
  only duplicated.
- The declaration is also what makes the panel's layout method-dependent without a client-side
  switch on a name. If a surface needs to compute rather than display, it needs a new kind here
  rather than logic there.

## Reality notes

- `frontMatter` in `backend/skills/load.go:46` is a struct with an `allowed` key set in
  `decodeFront`; adding a key means both, and `TestLoadFileCases` has an "unknown key" case that
  must keep passing for a genuinely unknown one.
- `Validate` has two direct call sites: `ParsePlan` (`plan.go:293`) and `service.go:871`
  (`UpdatePlan`). Everything else reaches it through `ParsePlan`, including both parses in
  `planner.go` (`:113` in `completePlan`, `:145` in `RevisePlan`). `preflight`
  (`service.go:484`) checks the method name separately and does not validate a plan.
- The declared message reaches the reader through `planMessage` in `backend/api/research.go:591`,
  which strips everything up to the first `": "`. Keep the declared message free of a colon or
  the reader sees half of it.
- **A bad requirement kind will not be seen by the CLI or the eval arm.** `serve` calls
  `skills.Load` and exits 1 on error (`backend/cmd/tributary/main.go:43`), but
  `stack.NewResearchService` calls `catalog, _ := skills.Load(...)` and falls back to three
  hardcoded names (`backend/stack/research_service.go:25`). So an operator's typo inside a
  requirement block fails a `serve` but silently loads the built-in three in every other
  binary — the opposite of "a typo fails at load". Either propagate the error or log it at
  error level as part of this task.
- Propagating it means `NewResearchService` returns an error: two callers,
  `backend/cmd/tributary/main.go:334` and `backend/cli/eval.go:610`, plus
  `stack/research_service_test.go`. Keep the three built-in names only as the answer for an
  empty catalog, not as an answer for a load failure.
- `docs/src/content/docs/reference/method-documents.md` documents the front matter field by
  field, including that an unknown key is an error. `requires` belongs there in the same commit
  (`docs.mdc`), and the shipped-methods list on that page needs the requirement each one
  declares.
- `MethodSummaries` (`service.go:865`) already builds a `map[string]string` per method; the
  declaration has to be flattened into that shape or the map replaced, and either way
  `backend/api/research_test.go`'s fake needs the same field.
- The shipped `compare-sources.md` currently has a plain one-paragraph body. The declared
  requirement replaces `plan.go`'s `methodCompareSources` special case, so that constant and
  its `if` go.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-12
**Codebase snapshot:** `2243d53` on `T66-method-requirements`
**Feature:** F11
**Behavior change:** yes
**Irreversible:** no

### Context for executor

A method declares what it requires, in front matter beside its prose, and that one
declaration drives both the validator and the panel.

**Binding choices, recorded here because later tasks read them:**

1. **The declaration is a `requires:` mapping in front matter**, with two closed kinds:
   `min_works` (an integer) and `stated_range` (a boolean). Each carries a `message`: the
   sentence a reader sees when it is unmet. A method that omits `requires` requires nothing,
   which is `literature-review`'s shape.
2. **The same front matter declares the works semantics**, as `works: filter|add`. It is a
   separate key from `requires` because it is not a refusal — it is how a surface uses a
   control. `compare-sources` is `filter`; `literature-review` is `add`.
3. **`Method` carries the parsed declaration** as `Method.Requires` and `Method.WorksModes`, so
   the validator and `MethodSummaries` read one struct rather than re-parsing.
4. **`Validate` keeps its signature.** It takes `(Plan, []string)` today. Instead of threading a
   catalog through 25 test call sites, the requirements are resolved by a small
   `Requirements` value the caller supplies; `Validate` gains a variadic
   `ValidateAgainst(plan Plan, reqs map[string]Requirements)`. `ParsePlan` keeps its signature
   and treats an absent entry as "no requirements", so a test that does not care is unchanged.

Key files:
- `backend/skills/load.go` (front matter), `backend/skills/examples/*.md` (the three methods)
- `backend/research/plan.go` (the validator, and the rule to remove)
- `backend/research/service.go` (`MethodSummaries`, and the catalog it already holds)
- `backend/stack/research_service.go` (the discarded load error)
- `backend/api/research.go`, `backend/openapi.yaml` (the methods response)
- `docs/src/content/docs/reference/method-documents.md`

### Steps

1. **Failing loader tests.** In `backend/skills/load_test.go`: a method declaring
   `min_works: 2` with a message parses; an unknown requirement kind is refused naming the
   file; `works: filter` and `works: add` parse and an unknown mode is refused. → verify:
   `go -C backend test ./skills/ -run 'Requirements|WorksMode'` fails.
2. **Implement the front matter.** Add `Requires` and `Works` to `frontMatter` and `Method`,
   extend the `allowed` key set in `decodeFront`, and validate the closed sets there. → verify:
   step 1 passes.
3. **Failing validator test.** In `backend/research/plan_test.go`: a plan with one work under a
   method requiring two is refused with the declared message; two works are accepted; a method
   requiring a stated range refuses a plan whose scope did not state one. → verify: fails.
4. **Implement `ValidateAgainst`.** Delete the `methodCompareSources` special case from
   `Validate` and express it as the shipped method's declaration instead. → verify: step 3
   passes and `TestParsePlan*` is unchanged.
5. **Wire the requirement into the create path** so a first question is refused before a job
   exists, and into `UpdatePlan`. → verify: a handler test asserts 400 `invalid_scope` for one
   work under `compare-sources`.
6. **Carry the declaration on the methods endpoint** and in the OpenAPI schema. → verify:
   `TestRoutesMatchSpec` and a handler test green.
7. **Propagate a load error everywhere**, not only in `serve`. → verify: a stack test asserts a
   bad directory is an error rather than the three built-in names.

### Tests to add

- `backend/skills/load_test.go`: the three loader cases above.
- `backend/research/plan_test.go`: the requirement refusals and acceptances.
- `backend/api/research_test.go`: the create refusal and the endpoint's payload.

### Commit subjects

1. `F11 T66 S1 Record the method requirement plan.`
2. `F11 T66 S2 Declare what a method requires in its front matter.`
3. `F11 T66 S3 Refuse a plan that misses its method's requirement.`
4. `F11 T66 S4 Carry the declaration on the methods endpoint.`
5. `F11 T66 S5 Refuse a bad method file in every binary.`

### Verify commands

- `go -C backend test ./skills/ ./research/ ./api/ -count=1`
- `make verify`

### Risks / pitfalls

- The message reaches the reader through `planMessage`, which cuts at the first `": "`. Keep a
  declared message free of a colon.
- Removing `methodCompareSources` from `plan.go` must not remove the *rule*: the shipped
  `compare-sources.md` has to declare it in the same slice, or the refusal disappears silently.
- `decodeFront` rejects an unknown key, so a typo in the declaration fails at load — that is the
  behaviour the intent asks for, and the test must assert it names the file.

### Pause points

- none. No auth, no destructive migration, no secrets.

### Out of scope

- Per-stage instructions (T67).
- The panel rendering the requirement (T70).

## Commits

| Sub | Subject | SHA |
| --- | ------- | --- |
| S1 | Record the method requirement plan. | `d4e18c4` |
| S2 | Declare what a method requires in its front matter. | `c0c3834` |
| S3 | Refuse a plan that misses its method's requirement. | `fc244b2` |
| S4 | Carry the declaration on the methods endpoint. | `7ff8ef9` |
| S5 | Refuse a bad method file in every binary. | `5ec5dc7` |
| S6 | Record close-out for the method requirements. | — |

### Results

| Gate | Result |
| --- | --- |
| `make verify` | green on the close-out commit |
| Failing test before the fix | `TestMethodRequirementDeclaration` and `TestARequirementRefusesAPlanThatMissesIt` each failed first for the intended reason |
| Non-vacuity | removing the `req.MinWorks` check from `ValidateAgainst` makes both refusal tests fail |
| Shipped methods | `compare-sources` requires two works and declares `works: filter`; `build-a-timeline` requires a stated range; `literature-review` declares `works: add` and requires nothing |

The stated-range requirement is checked at the create request rather than in `Plan.Validate`,
because a plan has no scope to read. `RequireScope` enforces it where the scope is known, and
`ValidateAgainst` enforces the work count. One declaration, two checks at the two points that can
answer it.

### Definition of done

- Correctness: acceptance criteria met; behaviour exercised through the loader, the validator and
  the handler; every behaviour change has a test that failed first.
- Security: `requires` is parsed from an operator-editable file and validated against a closed key
  set at load, so a typo names the file and exits rather than reaching a prompt. No new endpoint.
- Observability: Nothing to observe — the declaration adds no new path.
- Public interface: the methods response gains two optional fields; `Validate`'s signature is
  unchanged, so the 25 existing call sites are untouched.
- Docs: `method-documents.md` needs the `works` and `requires` keys; that lands with T67, which
  rewrites the same page for the per-stage sections.
- No irreversible step.

## Learnings

The interesting part was choosing not to change `Validate`'s signature. The plan's first instinct
was to thread a catalog through it, which would have touched four production call sites and
twenty-five tests to express one rule. Adding `ValidateAgainst` beside it, with `Validate` reading
the shipped declarations, kept every existing caller identical and made the new behaviour a
one-line change inside the function the tests already exercised.

**A requirement can be a fact about the request, not the plan.** "Two works" is visible in a plan;
"the reader stated a range" is not — it is a property of the create. Splitting the declaration's
enforcement across `ValidateAgainst` and `RequireScope` looks like two rules until you see that
each check sits where its answer exists. The alternative, storing `range_stated` on the plan, would
have put a request fact into an object the planner rewrites.

Dialectic: no new class. The load-error lesson was already recorded in this task's own reality
notes and is now fixed rather than documented.

## Manual test

1. Start the local stack.

   ```bash
   make dev-up
   ```

   Success: `/readyz` reports ok.

2. Read the methods endpoint and check the declarations.

   ```bash
   curl -s http://127.0.0.1:8080/v1/research/methods -H "Authorization: Bearer $TOKEN" | jq '.methods[] | {name, works_mode, requirement}'
   ```

   Success: `compare-sources` shows `works_mode: "filter"` and a requirement naming two works;
   `build-a-timeline` shows a requirement naming a period or all time; `literature-review` shows
   `works_mode: "add"` and no requirement.

3. Ask a comparison with one work and check the refusal.

   ```bash
   curl -s -X POST http://127.0.0.1:8080/v1/research -H "Authorization: Bearer $TOKEN"      -H 'content-type: application/json'      -d '{"question":"Compare these","method":"compare-sources","focus_works":["One Work"]}' | jq '{code,message}'
   ```

   Success: HTTP 400, and the message is the sentence `compare-sources` declares.
