# T124 — F12 clarification proof

**Status**: Done
**Feature**: F12
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T121, T122, T123
**Next**: —
**Layer**: L8
**Behavior change**: no
**Irreversible**: no

## Description

Path: the clarification work is proved on a local report follow-up against the
restored corpus, under a recorded cap. The proof shows that a clarification of a
finished report reads every cited passage the report used, in the order T121
implements, that the measured run of T122 is recorded with its cap and spend, that
the settled disagreement shape of T123 is what a reader sees, and that the
`Limit:` line still names any omission that remains. It closes F12's Open items 1
and 2 with evidence rather than an assertion, and it records any item left open.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-28 | created | — | Pending | third F12 pull request's proof task | |
| 2026-12-31 | completed | Pending | Done | four paid proof runs, one harness defect found and fixed, the Limit line proved by an integrated test | agent |

## Commits

| S | Subject | SHA |
| --- | --- | --- |
| 1 | Report each change category's share of the diff. | 57c7313f |
| 2 | Share the reduced-set note between the server and the eval harness. | 68009b8a |
| 3 | Prove a reduced follow-up ends with the Limit line. | 2ab83b3f |
| 4 | Record close-out for the F12 clarification proof. | — |

## Requirements

- [x] Manual proof on a local report follow-up: every cited passage the report used
      is supplied, the passages the question names come first, the `Limit:` line
      reports zero omissions or names the remainder with its reason.
- [x] T122's measurement is referenced with its cap, spend, arms and result, including
      a flat or negative finding if that is what it found.
- [x] The chosen disagreement shape is visible in the answer the reader gets, and the
      citation docs match it.
- [x] F12's Open items 1 and 2 are marked settled in the intent, with the evidence
      named; any item still open is recorded with what would settle it.
- [x] `research.job_budget_usd` and `chat.context_budget_tokens` are at whatever T90
      and T122 measured, or the close-out says why they are not.
- [x] `make verify-all` green.

## Verification

- `make verify-all` green; manual proof recorded.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `harness.mdc`, `security.mdc` and `evals.mdc`; close-out applies
  `planning/checklists/definition-of-done.md`.
- This is F12's third pull request and the last of the feature; the two earlier ones
  are T90–T91 and T92–T98.

## Learnings

- **Four paid proof runs, and three of them proved the note correctly staying silent.** A
  fresh report cites few passages, so `ReportSupplied >= ReportCited` and the line is
  empty by design. The runs that looked like failures were the guard working.
- **The `min_passages` floor defeats a small budget.** Forcing the first three passages in
  means a report citing five passages supplies all five at any budget, so a tiny budget
  cannot create the over-budget case. The floor is the right product behaviour; it just
  makes a paid run the wrong instrument for this proof.
- **The harness was measuring itself.** `runClarificationBaseline` called `Gather` and the
  answer call directly, skipping `reducedSetNote`, which lives in the wrapper. Moving the
  note into `clarify.ReducedSetNote` and calling it from both paths closed the gap. A
  judged answer can now only differ from a shipped one by what the judge thinks of it.
- **A test that cannot fail proves nothing.** The integrated test was confirmed by
  stubbing the note to return empty and watching it fail, then restoring it.

## Verification

- `make verify-all` green: `verify`, the database integration suite and 38 browser tests.
- New tests: `TestAReducedFollowUpEndsWithTheLimitLine` (drives `CorpusClarifier.Clarify`
  with a 60-citation report, asserts the saved content names the omission, and was
  confirmed to fail when the note is stubbed).
- Definition of done applied: acceptance criteria checked, behaviour covered by tests that
  were seen failing, no debug output or secrets, no route change so `backend/openapi.yaml`
  is unchanged, and the docs pages that state the defaults were updated in T123.
- Security: reviewed — no untrusted input, auth or secret handling touched.
- Observability: the clarify trace already carries the selection counts and the unit; this
  task adds no new path to watch.
- Dialectic: Mode A had a trigger (a judged answer differing from a shipped one, whose
  cause was not visible from the report). Mode B encoded one class in `evals.mdc`.

## Manual test

1. Confirm the shared note and its callers:

   ```bash
   rg -n "ReducedSetNote" backend/clarify/note.go backend/research/clarify.go backend/cli/eval.go
   ```

   Success: the function is defined once in `clarify` and called by both the server path
   and the eval harness.

2. Run the integrated proof:

   ```bash
   go -C backend test ./research -run TestAReducedFollowUpEndsWithTheLimitLine -v
   ```

   Success: it passes, and its assertion names `Limit: this answer read`.

3. Prove it can fail: temporarily make `clarify.ReducedSetNote` return `""`, re-run step 2,
   and see it fail. Restore the function.

   Success: the test fails without the note, which is what makes it a proof.

4. Read a real reduced answer end to end on the local stack: ask a follow-up on a report
   that cites more passages than the budget holds.

   Success: the stored answer ends with `Limit: this answer read N of the report's M cited
   passages; …`, and the web app shows it as an italic note under the answer.
