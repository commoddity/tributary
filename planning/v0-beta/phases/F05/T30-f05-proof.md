# T30 — F05 proof

**Status**: Done
**Feature**: F05
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T29
**Next**: T31
**Layer**: L8
**Behavior change**: no
**Irreversible**: no
## Description

Path: a full research-quality pass runs the methods (including `simple-retrieval`
once F04 lands) on the production-sized home corpus under a confirmed cost cap,
produces a review report from the example-question pool, and one approved finding is
fixed with a test through the skill. This also closes the MVP F18 caveat: the three live
runs were never recorded.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-16 | created | — | Pending | stub from the confirmed F05 intent | |
| 2026-12-19 | planned | Pending | Planned | execution plan filled on v0b-F05-T30-f05-proof | |
| 2026-12-20 | completed | Planned | Done | Phase 3 report, tuning evidence and F05 learnings recorded; INDEX ✅ | |

## Requirements

- [ ] One full pass covers `literature-review`, `compare-sources`, `build-a-timeline`,
      and `simple-retrieval` (once F04 lands) with questions from the example-question
      pool under an explicit cost cap confirmed by a human yes.
- [ ] The report records each question's exact text, pool id and method and supports
      re-running the same question to compare before/after improvement.
- [ ] The review report lists failing checks, unsupported or uncited claims,
      inconsistencies, shape/coverage errors, and unanswered sub-questions or works;
      it lives under the gitignored output path.
- [ ] One approved finding is fixed with a test through the skill, with human approval
      as the only middle step; no fix is applied automatically.
- [ ] A beta-tester feedback report maps into the same finding list shape.
- [ ] No test, lint or CI step calls a paid API; the private-term scan is clean; gaps
      found while walking the path are fixed here.
- [ ] `make verify-all` green.

## Learnings

Captured in `planning/v0-beta/learnings/F05.md`. The 16 Phase 1–2 passes fixed
F1–F26 and reached 100%; Phase 3 on a fresh four-question set scored 48/48 in
rounds 1–3 and 45/48 in round 4, surfacing actor-only `compare-sources` plan
rejection, writer reasoning-token starvation at the 32k cap, and an orphaned
after-422 job. Phase 3 Go/Postgres evidence is carried into F07 T63; the per-call
reasoning/temperature policy is carried into T64.

## Verification

- `make verify-all` green.
- The paid pass runs only with an explicit human yes and a confirmed cap; its result is
  recorded in completion notes without private material.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Absorbed from `FUTURE.md`: the F18 close-out caveat (three live runs never recorded)
  is exercised here rather than waiting for a separate debug pass.
- 2026-12-19: Human selected the per-question method option for the eval gap and
  confirmed a $5.00 USD cap for the live pass (Pause point at execution).

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-19
**Codebase snapshot:** T29 closed on `v0b-F05-T29-beta-feedback-intake` at `527065e5`;
local home stack is up (api/web/db/auth healthy) with migrations applied and 100
`research_suggestions` rows for `simple-retrieval`, 100 `literature-review`, 99
`compare-sources`, 100 `build-a-timeline`. `evals.Question` (`backend/evals/set.go:115`)
has `Kind`, `Class`, `Mode`, `ContentTypes`, `Difficulty`, `Gold`, `Notes`,
`MustCite`, `Targets`, `Flags`, `FollowUpOf` — **no method field**.
`researchServiceDriver.Start` (`backend/cli/eval.go:540`) hardcodes
`"literature-review"`, so `eval run --baselines research` cannot run
`compare-sources`, `build-a-timeline` or `simple-retrieval` for now. The skill
`.cursor/skills/research-quality/SKILL.md` already specifies drawing questions per
method from `GET /v1/research/suggestions` or `research_suggestions` and running
`tributary-cli eval run --baselines research`.
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F05 (stage-local id)
**Task:** T30
**Behavior change:** yes (eval question method support is product code; the proof
itself is manual/live)
**Irreversible:** yes (Pause: live paid model calls against the production home corpus
and a home-stack rebuild to pick up the eval method change)

### Context for executor
- Goal: close F05 by (a) making the research eval arm honor a question's method so
  one full pass can cover all four methods, (b) running one full manual research-quality
  pass over the production corpus under the confirmed $5.00 cap, (c) writing the
  review report under gitignored `backend/evals/out/research-quality/<run-id>/review.md`,
  (d) obtaining human approval of one finding and fixing it with a test through the
  skill, and (e) proving a beta-tester feedback report still maps into the same finding
  list. Then close out, write `planning/v0-beta/learnings/F05.md`, run the claim check
  and `/audit-rules`, see `make verify-all` green, push the proof branch and open the PR.
- Key files:
  - `backend/evals/set.go` / `set_test.go` (or new test): add `Method string
    \`yaml:"method,omitempty"\`` to `Question`, validate against the four shipped
    methods when set (`literature-review`, `compare-sources`, `build-a-timeline`,
    `simple-retrieval`), and leave empty meaning the default `literature-review`.
  - `backend/cli/eval.go`: extend `researchJobDriver.Start(ctx, owner, question,
    method string)` (and `fakeDriver`/`stubSpendDriver` test doubles) so
    `startResearchJob` passes `q.Method` (defaulting to `"literature-review"` when
    empty) to `researchServiceDriver.Start`.
  - `backend/cli/eval_research_test.go`: pin that a question's method is passed to
    the driver and that an empty method falls back to `literature-review`.
  - `.cursor/skills/research-quality/SKILL.md`: document the set YAML's `method:`
    field in step 3 so the skill writes the method per question.
  - `docs/src/content/docs/evaluation.md` and `docs/src/content/docs/reference/cli.md`:
    state that a research-set question may carry `method` and that the research arm
    uses it (default `literature-review`); no feature/task ids in docs.
  - `planning/v0-beta/learnings/F05.md` (finish sequence), `planning/v0-beta/phases/INDEX.md`,
    `planning/v0-beta/phases/F05/T30-f05-proof.md`.
- Invariants from rules:
  - `evals.mdc`: no paid call in tests/lint/CI; private sets/reports only under
    `backend/evals/out/`; explicit cost cap before paid runs.
  - `private-material.mdc`: tracked fixtures/results neutral; no corpus names or
    private terms in tracked files or commit messages.
  - `openapi.yaml`: no HTTP routes change in this task.
  - `.cursor/rules/security.mdc` / `planning/checklists/security.md`: not touching
    auth, secrets or untrusted input; live pass uses the existing operator config
    without printing secrets.
  - `.cursor/rules/comments.mdc`: test functions and unexported helpers get no doc
    comments.

### Steps
1. **Method support — red test.** Add tests in `backend/evals/set_test.go` pinning
   that a `mode: research` question with `method: compare-sources` parses and keeps
   its method, an unknown method is rejected, and an omitted method parses empty.
   Add a test in `backend/cli/eval_research_test.go` that `startResearchJob` passes
   the question method to the driver and defaults to `literature-review`. → verify:
   `go -C backend test ./evals/ ./cli/ -run 'TestMethod|TestStartResearchJob'` fails
   for the missing field/signature.
2. **Method support — implementation.** Add `Method` to `evals.Question` with
   validation (`validQuestionMethods`), extend `researchJobDriver.Start` to accept a
   method, default empty to `literature-review` in `startResearchJob` and the
   driver, update `fakeDriver`/`stubSpendDriver`. → verify: the new tests pass.
3. **Skill + docs.** Update `.cursor/skills/research-quality/SKILL.md` step 3 to
   record `method:` on each YAML question; update `docs/src/content/docs/evaluation.md`
   and `docs/src/content/docs/reference/cli.md` where they describe the research arm
   and set YAML. → verify: `make verify` green.
4. **Commit S2** (`V0B F05 T30 S2 Honor a question's method in the research eval arm.`).
5. **Pause point — live pass cost cap.** The human already confirmed $5.00 on
   2026-12-19; record it and proceed only if the dry-run estimate is ≤ $5.00. Ask via
   `AskQuestion` again only if the estimate exceeds the confirmed cap. → verify:
   recorded cap in Notes.
6. **Draw the pass set.** Query `research_suggestions` (or authenticated
   `GET /v1/research/suggestions`) for the production corpus and pick questions per
   method; write `backend/evals/out/research-quality/<run-id>/set.yaml` with each
   question's exact text, `method:`, `id` carrying the pool id, `kind`, `class`,
   `mode: research`, `content_types`, `notes` (from the pool if available, else a
   neutral judging note). Run the dry run:
   `tributary-cli eval run --set ... --out ... --baselines research --max-cost 5.00 --dry-run`.
   → verify: dry-run estimate ≤ confirmed cap and set loads clean.
7. **Run the capped live pass.** Same command without `--dry-run` (rebuild the host
   CLI from this tree first and use the merged host config per the local-stack
   runbook). Capture per-question report.json, bundles and spend. → verify: pass
   completes or records skipped-at-cap questions; do not exceed $5.00.
8. **Write the review report.** Fill `.cursor/skills/research-quality/report-template.md`
   into `backend/evals/out/research-quality/<run-id>/review.md` with session metadata,
   confirmed cap, spend, question table (exact text, pool id, method, harness), findings
   across the seven classes, and before/after section scaffold. Present the finding
   table to the human with every finding `pending`. → verify: report exists under the
   gitignored path and is not staged; `git status` clean of it.
9. **Pause point — human approval of one finding.** Ask via `AskQuestion` which
   finding(s) the human marks `approved` (and which are `rejected`). Only after an
   explicit approval: mark it `approved` in the report, draft the smallest fix with a
   failing test first (neutral fixture, no paid API), implement, see the test pass,
   run `make verify`. Re-run only that question under a fresh confirmed cap if the
   human wants a before/after comparison. → verify: approved finding has a failing-then-passing
   test and `make verify` green; no fix applied without approval.
10. **Beta-feedback mapping check.** Run the existing `backend/evals/betafeedback_test.go`
    proof (or add a tiny neutral test if a gap shows) confirming a filled feedback
    template still maps to the same finding list shape with the four methods. →
    verify: `go -C backend test ./evals/ -run TestBetaFeedback` passes.
11. **Commit the fix slice** (`V0B F05 T30 S3 <fix sentence>.`) after `make verify`
    green, staging only the fix paths and the task file.
12. **Close out F05.** Follow `/task-3-complete` and `/build-entire-feature` finish
    sequence: Verification/Learnings/Manual test on T30, T30 `Done` + INDEX `✅`,
    dialectic, feature sweep (`rg -n '\bF05\b' .cursor/rules/`), docs/README/FUTURE
    sync, close-out commit, `planning/v0-beta/learnings/F05.md` (glossary table,
    mermaid diagrams, file:line at HEAD, manual testing), claim check (`CLAIMS OK`),
    `/audit-rules` clean except PENDING_SCAFFOLD, `make verify-all` green, push proof
    branch, open PR into `main` titled
    `V0B F05 North Star research quality: a repeated loop that finds and fixes research flaws.`
    → verify: clean worktree, F05 rows ✅, learnings committed, audit clean,
    verify-all green before push, PR URL reported.

### Tests to add
- `backend/evals/set_test.go`: method field parses, preserves, rejects unknown, and
  defaults empty.
- `backend/cli/eval_research_test.go`: `startResearchJob` forwards the question method
  to the driver and defaults empty to `literature-review`.
- Any approved-finding fix test: neutral fixture, fails first, no paid call.
- Optional: a `betafeedback_test.go` assertion if a mapping gap is found.

### Commit subjects
1. `V0B F05 T30 S1 Record the F05 proof plan and start the task.`
2. `V0B F05 T30 S2 Honor a question's method in the research eval arm.`
3. `V0B F05 T30 S3 <the approved finding's fix>.`
4. `V0B F05 T30 S4 Record close-out for the F05 proof.`
5. `V0B F05 T30 S5 Write the F05 study note.`

### Verify commands
- `go -C backend test ./evals/ ./cli/ -run 'TestMethod|TestStartResearchJob|TestBetaFeedback'`
- `make verify`
- `make verify-all`
- `scripts/check-private-terms.sh --all` / `scripts/check-fixture-terms.sh --all`

### Risks / pitfalls
- The live pass spends real money on the production corpus; never exceed the
  confirmed $5.00 cap and never run it without the human's yes already recorded.
- `tributary-cli` on PATH may be stale after the `method:` change; rebuild it from
  this tree before the dry run and live pass.
- The host CLI needs the merged config (`tributary.yaml,tributary.host.yaml`) and
  sourced stack `.env`; never print secrets or corpus text.
- The skill's report and set live only under gitignored `backend/evals/out/`; never
  stage them or copy corpus text into tracked files.
- `make verify-all` requires Docker and a test DB, never the production DB.
- Human approval is the only gate between findings and the one fix; do not fix
  anything automatically.

### Pause points
- Step 5: explicit cost cap confirmation before any paid model call (confirmed
  $5.00 on 2026-12-19 for the pass; re-ask only if the estimate exceeds it).
- Step 9: human approval of which finding to fix; no fix is applied without an
  explicit approval.
- Step 7/12: rebuilding the local home stack images to pick up the eval method
  change touches the operator's local stack only (allowed; never touch other
  projects' containers or `docker compose down -v`).

### Out of scope
- F08 docs reorg, feedback page and F09 beta-feedback UI/schema/API/JSONL export.
- New research methods, prompt rewrites outside the one approved finding, or
  rebuilding the evaluation harness.
- Merging the pull request (the human merges).

## Commits

| S | Subject | SHA |
| --- | --- | --- |
| 1 | `V0B F05 T30 S1 Record the F05 proof plan and start the task.` | `d284a261` |
| 2 | `V0B F05 T30 S2 Honor a question's method in the research eval arm.` | — |
| 25 | `V0B F05 T30 S25 Wait longer than one slow job in API-mode evaluation polling.` | `fe540905` |

## Manual test

- Dry-run a four-method set: `tributary-cli eval run --set <set.yaml> --out <dir> --baselines research --max-cost <cap> --dry-run`.
- With the API started as `tributary serve --pprof`, capture `curl -sS http://127.0.0.1:6060/debug/pprof/heap` while a research job runs.
