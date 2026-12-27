# T94 — Reviewer tension pass for missed contradictions

**Status**: Pending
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

## Requirements

- [ ] `research_review.prompt` asks for a tension pass: return `tensions`, each
      naming the two passages (chunk ids), their works/periods and the conflicting
      claims, where the evidence shows a tension the draft did not report; empty
      list is normal, and the existing contradiction rules (different works, same
      scope, compatible dates) still govern what may become a contradiction.
- [ ] `ReviewerDraft` gains `tensions` (additive JSON); the review verdict trace
      payload records it.
- [ ] Service acts on tensions: a tension the draft can fix from present evidence
      becomes a rewrite note; a tension requiring new evidence becomes a gap
      (harvestable when gap rounds are allowed); neither is dropped silently.
- [ ] Writer guidance: when a rewrite note names a tension, the writer may add a
      contradiction entry with evidence on both sides or explain in the
      contradiction's `note` why the scope differs; it must not invent a
      contradiction the evidence does not carry.
- [ ] Reviewer reject path: `research_review.prompt` names a stored contradiction
      in `unsupported` when a side only reports another author's view, when a
      passage merely rejects or describes the claimed view, or when the two
      claims can both be true in the scopes the passages state. A date mismatch
      that leaves the claims able to stand together is the same defect. The
      rewrite drops or rewrites that pair; the reviewer does not emit a
      replacement contradiction.
- [ ] Intra-passage tension: when one expanded passage reports a view and then
      quotes an objection, the reviewer returns that as a `tensions` entry or as
      a rewrite note that asks the writer to keep both voices in prose. Assembly
      still drops a same-work report contradiction. Decision 7 stays: tensions
      are reviewer output, and writer contradiction rules still govern what
      becomes a report contradiction.
- [ ] A rewrite that receives better opposing evidence from different works may
      store a genuine asserted pair. It must not reuse a reported-speech side
      after that evidence is present.
- [ ] Tests: prompt test for the tension instruction; a fake reviewer returning a
      tension routes to rewrite and/or harvest according to the above; a tension
      that satisfies writer contradiction rules can appear in the report; empty
      tensions changes nothing and existing review tests pass. A fake reviewer
      that marks a reported-speech or both-can-be-true pair as `unsupported`
      causes a rewrite that drops the pair. A same-work intra-passage tension
      does not appear in `report.Contradictions`.
- [ ] Review evidence block still shows expanded passages (T90) so the reviewer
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
