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
material describes a later stage supplanting it).

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-25 | created | — | Pending | stub from the confirmed F12 intent | |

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
- [ ] Tests: prompt test for the tension instruction; a fake reviewer returning a
      tension routes to rewrite and/or harvest according to the above; a tension
      that satisfies writer contradiction rules can appear in the report; empty
      tensions changes nothing and existing review tests pass.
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
