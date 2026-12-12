# T66 — Method requirements in front matter

**Status**: Pending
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

## Requirements

- [ ] Front matter gains a `requires` block: a closed set of requirement kinds, each with the
      message a reader should see when it is unmet. The kinds needed by the three shipped
      methods: minimum distinct works, and a stated date range.
- [ ] The same block declares, per method, whether its chosen works **filter** the search or
      are **added** to it, and which controls the panel promotes. `compare-sources` filters and
      requires two works; `literature-review` adds and requires none; `build-a-timeline`
      requires a stated range and has no works semantics of its own.
- [ ] The loader rejects a method declaring an unknown requirement kind or an unknown control,
      at load time, naming the file. An operator typo fails where it was made, not three
      minutes into a harvest.
- [ ] `Plan.Validate` checks every requirement of the plan's method and returns the declared
      message. The signature has to carry the method set rather than a bare `[]string` of names
      (`plan.go:150`); two production call sites and 25 test call sites use the current shape.
- [ ] The hard-coded `compare-sources` rule in `backend/research/plan.go` becomes a declared
      requirement in `backend/skills/examples/compare-sources.md`. See the Reality note: there
      is no existing test of that rule, so this task writes one first.
- [ ] The declared requirements and control hints are reachable on the loaded `Method`, not only
      consumed by the validator. T70's panel renders them, so a method the loader parsed but no
      caller can read would satisfy the validator and still leave the panel hard-coding its rule.
- [ ] `GET /v1/research/methods` carries the declaration per method, and `backend/openapi.yaml`'s
      `ResearchMethods` schema describes it. The shape is decided at plan time: a rendered,
      reader-facing message for each unmet requirement, plus the works semantics as one of two
      values. The client prints and branches on those; it holds no rule of its own.
- [ ] A method declaring no requirements behaves exactly as today.
- [ ] A load error is fatal everywhere, not only in `serve`. `stack.NewResearchService`
      discards it today (`backend/stack/research_service.go:25`), so the CLI and the eval arm
      silently run the three built-in names when an operator's file is invalid.
- [ ] Tests: a plan violating a requirement is refused with the declared message; a plan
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
- `MethodSummaries` (`service.go:841`) already builds a `map[string]string` per method; the
  declaration has to be flattened into that shape or the map replaced, and either way
  `backend/api/research_test.go`'s fake needs the same field.
