# T94 — Reviewer tension pass for missed contradictions

**Status**: Done
**Feature**: F12
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T93
**Next**: T95
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the reviewer checks the evidence for contradictions or tensions the draft
missed, not only claims already made and gaps. Today `research_review.prompt`
returns `unsupported` and `gaps`; a review of a real report found 1 reported
contradiction where the evidence held several further tensions (e.g. a source
claiming a mechanism was the only possible one while another passage in the same
material describes a later stage supplanting it). A later literature-review run
kept a false contradiction: a commentary that only reported another author's view
was stored as the opposing claim, and the two claims could both be true. The same
commentary chunk held a real intra-passage tension — the reported view, then a
quoted objection — which same-work contradiction rules correctly refuse as a
report contradiction. T94 therefore has to reject false pairs as well as add
missed ones. The mechanical reported-speech drop is a T90 precondition; this
task covers pairs that check cannot see.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-25 | created | — | Pending | stub from the confirmed F12 intent | |
| 2026-12-27 | amended | Pending | Pending | later run: reject false contradictions and name intra-passage reported tensions without turning them into same-work pairs | |
| 2026-12-31 | planned | Pending | Planned | execution plan recorded | |
| 2026-12-31 | completed | Planned | Done | tension pass, reject path and routing landed | |

## Requirements

- [x] `research_review.prompt` asks for a tension pass: return `tensions`, each
      naming the two passages (chunk ids), their works/periods and the conflicting
      claims, where the evidence shows a tension the draft did not report; empty
      list is normal, and the existing contradiction rules (different works, same
      scope, compatible dates) still govern what may become a contradiction.
- [x] `ReviewerDraft` gains `tensions` (additive JSON); the review verdict trace
      payload records it.
- [x] Service acts on tensions: a tension the draft can fix from present evidence
      becomes a rewrite note; a tension requiring new evidence becomes a gap
      (harvestable when gap rounds are allowed); neither is dropped silently.
- [x] Writer guidance: when a rewrite note names a tension, the writer may add a
      contradiction entry with evidence on both sides or explain in the
      contradiction's `note` why the scope differs; it must not invent a
      contradiction the evidence does not carry.
- [x] Reviewer reject path: `research_review.prompt` names a stored contradiction
      in `unsupported` when a side only reports another author's view, when a
      passage merely rejects or describes the claimed view, or when the two
      claims can both be true in the scopes the passages state. A date mismatch
      that leaves the claims able to stand together is the same defect. The
      rewrite drops or rewrites that pair; the reviewer does not emit a
      replacement contradiction.
- [x] Intra-passage tension: when one expanded passage reports a view and then
      quotes an objection, the reviewer returns that as a `tensions` entry or as
      a rewrite note that asks the writer to keep both voices in prose. Assembly
      still drops a same-work report contradiction. Decision 7 stays: tensions
      are reviewer output, and writer contradiction rules still govern what
      becomes a report contradiction.
- [x] A rewrite that receives better opposing evidence from different works may
      store a genuine asserted pair. It must not reuse a reported-speech side
      after that evidence is present.
- [x] Tests: prompt test for the tension instruction; a fake reviewer returning a
      tension routes to rewrite and/or harvest according to the above; a tension
      that satisfies writer contradiction rules can appear in the report; empty
      tensions changes nothing and existing review tests pass. A fake reviewer
      that marks a reported-speech or both-can-be-true pair as `unsupported`
      causes a rewrite that drops the pair. A same-work intra-passage tension
      does not appear in `report.Contradictions`.
- [x] Review evidence block still shows expanded passages (T90) so the reviewer
      can see the tension, not just a clipped fragment.

## Verification

- `make verify` green; fake model tests cover the review prompt, service routing
  and report contradiction path.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `harness.mdc`. Hooks: `Review` in `backend/research/write.go`,
  `reviewStep` in `backend/research/service.go`,
  `backend/prompts/research_review.prompt`.
- Tensions must respect the existing anti-fabrication rules in the write prompt:
  different works only, same scope, date compatibility.

## Execution plan (filled by /task-1-plan)

**Date:** 2026-12-31
**Codebase snapshot:** `bb43f766` on branch `v0b-F12-T94-reviewer-tension-pass`
**Stage:** v0-beta (`planning/ACTIVE`)
**Feature:** F12 (stage-local id)
**Task:** T94
**Behavior change:** yes
**Irreversible:** no

### Context for executor
- Goal: the reviewer does a tension pass over the evidence, returns `tensions`
  (additive JSON), names false stored contradictions in `unsupported`, and the
  service routes a fixable tension to rewrite and a tension needing new evidence
  to harvest. A same-work intra-passage tension stays prose, never a stored
  contradiction.
- Key files:
  - `backend/research/write.go` — `ReviewerDraft` gains `Tensions []string`
    (additive JSON, tolerant of absent). `Review` passes the plan's relations
    and evidence (expanded passages already via `evidenceBlock`).
  - `backend/research/service.go` — `reviewStep`: put `draft.Tensions` into the
    verdict payload; route tensions: a tension is a rewrite note unless it names
    a passage/topic the current evidence lacks; when the gap rounds and rewrite
    rounds allow, a tension that needs new evidence becomes a gap queued for
    harvest. Never silently drop a tension.
  - `backend/prompts/research_review.prompt` — add the tension pass instruction,
    the reject path wording (reported view / merely rejects or describes / both
    can be true / date mismatch), and the `tensions` field in the JSON shape.
    Bump `metadata.version` `v7` → `v8`.
  - `backend/prompts/prompts_test.go` — pin review prompt `v7` → `v8`.
  - `backend/prompts/research_write.prompt` — add writer guidance: a rewrite
    note naming a tension may add a contradiction entry with evidence on both
    sides or explain in `note` why the scope differs; must not invent a
    contradiction the evidence does not carry.
- Invariants: no comment inside a function body; additive JSON so an old
  reviewer reply without `tensions` still parses; writer contradiction rules in
  `buildContradiction` still govern what becomes a stored contradiction (a
  same-work pair is still dropped there); no paid API in tests.

### Steps
1. Write failing unit tests in `backend/research/tension_test.go` and a prompt
   test: a fake reviewer returning a tension routes to rewrite; a tension that
   needs evidence routes to harvest when `gap_round_cap > 0`; empty tensions
   changes nothing; a reported-speech or both-can-be-true pair named in
   `unsupported` causes a rewrite and the pair is dropped; a same-work
   intra-passage tension never appears in `report.Contradictions`; review prompt
   mentions `tensions` and the reject rules. → verify: tests fail first.
2. Add `Tensions` to `ReviewerDraft`; parse tolerantly; thread through
   `reviewStep` into `payload["tensions"]` and `draftNotes`/`gaps` routing.
   → verify: routing tests pass.
3. Update `research_review.prompt` (version v8) and `prompts_test.go`; update
   `research_write.prompt` writer guidance (version bump if changed) and its
   pin. → verify: prompt tests pass.
4. Run `make verify`; fix failures. → verify: green.

### Tests to add
- `backend/research/tension_test.go`: fake reviewer returns `{"tensions":[...]}`;
  one fixable tension → rewrite note; one requiring new evidence → gap when
  `GapRounds > 0`, rewrite note otherwise; empty tensions → unchanged next.
- `TestReviewerPromptRequestsTensionPass` in `backend/research/`: checks prompt
  contains `tensions`, reported-view reject rule, both-can-be-true reject rule.
- `TestAReportedSpeechPairNamedUnsupportedIsRewrittenAway`: fake reviewer marks
  a pair `unsupported`; `reviewStep` routes to writing and the draft note names
  it.
- `TestASameWorkIntraPassageTensionNeverBecomesAContradiction`: `assemble`/`buildContradiction`
  with a same-work pair drops it from `report.Contradictions`.
- Existing tests pass unchanged except the prompt version pin.

### Commit subjects
1. `V0B F12 T94 S1 Record the T94 execution plan.`
2. `V0B F12 T94 S2 Add the reviewer tension pass and route tensions to rewrite or harvest.`
3. `V0B F12 T94 S3 Teach the reviewer rejection rules and the writer tension guidance.`
4. `V0B F12 T94 S4 Record close-out for the reviewer tension pass.`

### Verify commands
- `make verify`

### Risks / pitfalls
- Changing `research_review.prompt` requires bumping `prompts_test.go` pin and
  the front-matter version together.
- `Tensions` must be additive; old replies without it must parse to nil and
  change nothing.
- Tension routing must not turn draft-fixable findings into harvest gaps; use
  the same distinction as `Gaps` (searchable) vs `Unsupported` (rewrite).

### Pause points
- none

### Out of scope
- Post-harvest checkpoint (T95), evidence clip (T96).


## Verification

- `make verify` green on 2026-12-31.
- New tests in `backend/research/tension_test.go`: fixable tension → rewrite note;
  tension needing evidence → gap when gap rounds allow; empty tensions unchanged;
  verdict payload records tensions; reported-speech pair named `unsupported`
  routes to rewrite; same-work intra-passage tension never stored; prompt tests.
- Prompt versions bumped: `research_review.prompt` v7→v8, `research_write.prompt`
  v28→v29; pins in `prompts_test.go` and `review_evidence_test.go` updated.

## Learnings

A reviewer's tension has two destinations: a drafting defect fixed from present
evidence (rewrite note) and a question needing a passage not yet held (gap). The
`needs_evidence` flag on the additive tension object is what separates them,
and a same-work intra-passage tension stays prose because `buildContradiction`
already drops same-work pairs. The review prompt's reject path is a model
instruction — the mechanical reported-speech drop from T90 is the code backstop.

## Manual test

1. Run a literature-review research job whose evidence contains two works that
   disagree or a commentary reporting another author's view.
2. Check the `review_verdict` trace payload carries `tensions` when the reviewer
   found an unreported tension.
3. Confirm a fixable tension appears in the next writer's draft notes (a
   rewrite), and a tension marked `needs_evidence` is queued as a harvest gap
   when `research.gap_round_cap` > 0.
4. Confirm a same-work reported objection never appears in `report.Contradictions`.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | `V0B F12 T94 S1 Record the T94 execution plan.` | c57ac7d7 |
| S2 | `V0B F12 T94 S2 Add the reviewer tension pass and route tensions to rewrite or harvest.` | b90bb0c2 |
| S3 | `V0B F12 T94 S3 Record close-out for the reviewer tension pass.` | — |
