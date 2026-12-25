# T88 — Blue plan header and optional glossary

**Status**: Pending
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

## Requirements

- [ ] `ResearchPlanCard.vue` renders a blue callout header directly under
  `PLAN_INTRO` (not replacing it) and above the section divider when `!spent &&
  !failed`, leading with a draft-framing sentence, mapping the sections (`What I will
  investigate`, `Key terms` when present, `The ideas in play`, `How the ideas
  connect`, `Focus Works`) and inviting the reader to modify it or redirect inquiry.
- [ ] `Plan` gains `Glossary []GlossaryEntry \`json:"glossary,omitempty"\``; `plan.go`
  normalization trims term/definition, drops entries missing either, dedupes
  case-insensitively, clips definitions to ~240 runes and caps at 8 entries without
  rejecting the plan.
- [ ] `research_plan.prompt` asks for optional `glossary: [{term, definition}]` only
  for unfamiliar terms; `research_revise_plan.prompt` preserves it unless explicitly
  asked to change a named term; `research_write.prompt` gains optional report-only
  glossary additions and `skeletonBlock` passes the plan glossary.
- [ ] `ResearchPlanCard` accepts optional `glossary` prop; `ChatView.vue` and
  `ResearchFlowStack.vue` pass it through; `ResearchPlanCard` renders read-only Key
  terms (hidden when empty) between the blue header and the questions on active and
  spent plans; `useChatView.ts` `applyDiff` carries `glossary` through.
- [ ] Migration `00037_research_report_glossary.sql` adds
  `research_reports.glossary jsonb NOT NULL DEFAULT '[]'::jsonb`; queries + sqlc and
  store `SaveReport`/`LatestReport` read/write it.
- [ ] `report.GlossaryEntry`, `report.Report.Glossary`, `report.Turn.Glossary`,
  `Combine` first-seen merge, Markdown/PrintHTML/EPUB `Glossary` before Sources;
  `reportPayload`/`ReportView`/`shiftReportFootnotes`/`turnOf`/`reportTurn`/
  `compiledPayload` carry it; OpenAPI schema updated.
- [ ] `ResearchReportMessage.vue` renders a collapsible closed-by-default `Terms (N)`
  block directly under the heading before the summary; `ResearchTurnPayload` gains
  `glossary`.
- [ ] Tests for plan card blue header and key terms visibility, plan normalization,
  writer merge/prompt, report combine/export glossary ordering, report payload shift,
  and `applyDiff` preservation; `make verify-all` green.

## Verification

- `make verify-all` green; component, backend and report tests cover each requirement.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Notes

- Follow `vue.mdc`, `harness.mdc` and `security.mdc`; glossary is never forced into
  answers — it renders only when entries exist.
