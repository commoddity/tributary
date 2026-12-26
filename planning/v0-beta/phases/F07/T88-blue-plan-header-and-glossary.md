# T88 — Blue plan header and optional glossary

**Status**: Done
**Feature**: F07
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T86
**Next**: T89
**Layer**: L7
**Behavior change**: yes
**Irreversible**: no

## Description

Path: the active research plan card shows a blue callout header under the plan intro
explaining its sections and inviting edits or redirection before retrieval; an optional
glossary is drafted by the planner for unfamiliar acronyms, actors, places or jargon,
normalized in the backend, rendered read-only as Key terms above the questions only
when non-empty, carried through plan edits, merged into reports, persisted in a new
`research_reports.glossary` column, exported before Sources, and shown as a collapsible
`Terms (N)` block before the report summary.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-25 | created | — | Pending | stub from the amended F07 intent | |
| 2026-12-26 | verified | Pending | Done | landed on main in 77658902 before this run; each requirement checked against its tests on this branch, verify green | |

## Requirements

- [x] `ResearchPlanCard.vue` renders a blue callout header directly under
  `PLAN_INTRO` (not replacing it) and above the section divider when `!spent &&
  !failed`, leading with a draft-framing sentence, mapping the sections (`What I will
  investigate`, `Key terms` when present, `The ideas in play`, `How the ideas
  connect`, `Focus Works`) and inviting the reader to modify it or redirect inquiry.
- [x] `Plan` gains `Glossary []GlossaryEntry \`json:"glossary,omitempty"\``; `plan.go`
  normalization trims term/definition, drops entries missing either, dedupes
  case-insensitively, clips definitions to ~240 runes and caps at 8 entries without
  rejecting the plan.
- [x] `research_plan.prompt` asks for optional `glossary: [{term, definition}]` only
  for unfamiliar terms; `research_revise_plan.prompt` preserves it unless explicitly
  asked to change a named term; `research_write.prompt` gains optional report-only
  glossary additions and `skeletonBlock` passes the plan glossary.
- [x] `ResearchPlanCard` accepts optional `glossary` prop; `ChatView.vue` and
  `ResearchFlowStack.vue` pass it through; `ResearchPlanCard` renders read-only Key
  terms (hidden when empty) between the blue header and the questions on active and
  spent plans; `useChatView.ts` `applyDiff` carries `glossary` through.
- [x] Migration `00037_research_report_glossary.sql` adds
  `research_reports.glossary jsonb NOT NULL DEFAULT '[]'::jsonb`; queries + sqlc and
  store `SaveReport`/`LatestReport` read/write it.
- [x] `report.GlossaryEntry`, `report.Report.Glossary`, `report.Turn.Glossary`,
  `Combine` first-seen merge, Markdown/PrintHTML/EPUB `Glossary` before Sources;
  `reportPayload`/`ReportView`/`shiftReportFootnotes`/`turnOf`/`reportTurn`/
  `compiledPayload` carry it; OpenAPI schema updated.
- [x] `ResearchReportMessage.vue` renders a collapsible closed-by-default `Terms (N)`
  block directly under the heading before the summary; `ResearchTurnPayload` gains
  `glossary`.
- [x] Tests for plan card blue header and key terms visibility, plan normalization,
  writer merge/prompt, report combine/export glossary ordering, report payload shift,
  and `applyDiff` preservation; `make verify-all` green.

## Verification

- `make verify-all` green; component, backend and report tests cover each requirement.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `vue.mdc`, `harness.mdc` and `security.mdc`; glossary is never forced into
  answers — it renders only when entries exist.

## Commits

| S | Subject | SHA |
| --- | ------- | --- |
| — | Landed on `main` in `77658902` before the F07 task loop began. | 77658902 |

## Learnings

- T88 shipped ahead of the F07 loop on `main`, so this task's work was verification
  rather than implementation: the blue callout (`research-plan-guide-callout`), the
  `Key terms` section, plan normalization (`maxGlossaryEntries = 8`,
  `maxGlossaryDefinitionRunes = 240`), migration
  `00037_research_report_glossary.sql`, `Combine`'s first-seen glossary merge, the
  `Terms (N)` block and the three prompt edits were all already present and tested.
- Rebuilding a landed task would have duplicated a migration and re-edited prompts the
  floor measurement already covered, so the honest close-out is a verification record.

## Manual test

1. `cd frontend && corepack yarn dev`, sign in, start a research question whose plan uses an unfamiliar acronym.
2. Success: under the plan intro, a blue callout explains the plan as a draft, names its sections and invites edits or redirection.
3. Success: when the plan drafted key terms, a read-only `Key terms` section sits between the callout and the questions; with no terms it is absent.
4. Let the research finish. Success: a collapsed `Terms (N)` block sits under the report heading, above the summary; opening it lists the terms.
5. Export Markdown and Print/PDF. Success: a `Glossary` section appears before `Sources` in both.
