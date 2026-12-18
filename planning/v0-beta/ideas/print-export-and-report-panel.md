# Printable report export and a right-aligned configuration panel

**Status**: Idea sketch (not scheduled, not numbered)

## What

Two linked changes to research report export:
1. Improve the print/PDF export styling and font size so a printed report is
   comfortably readable.
2. Replace the "combine research turns" control at the bottom of a thread with a
   right-aligned side panel (floating-module style) that configures a combined
   report from a finalized research: one coherent, contiguous, printable result
   containing the full findings, not the turns mashed together.

## Why

Printed reports currently use a small serif body and tight layout; the Current
`Print / PDF` export is hard to read on paper. And the combine action is a one-click
"compile all N reports" button in the composer footer, which just concatenates
turns with one shared source list rather than producing a coherent single report.

## What exists today

- Print HTML: `backend/report/html.go` (`PrintHTML`, `printCSS`), main body
  `font-size` unset (browser default 16px scaled down by print), `line-height:
  1.5`, endnotes `0.9rem`; routes `GET /v1/research/{id}/export.html` (single
  report) and `GET /v1/research/{id}/compile.html` (all reports in thread).
  Markdown and EPUB exports use `backend/report/report.go` and `epub.go`.
- Combined report: `POST /v1/research/{id}/compile` (plus `compile.md`,
  `compile.html`, `compile.epub`) — `backend/research/compile.go`,
  `report.Combine(...)`. It merges existing reports in order with no model call
  (`backend/openapi.yaml` documents this).
- Frontend: `frontend/src/components/ResearchReportMessage.vue` renders export
  links (`Markdown`, `Print / PDF`, `EPUB`); `ChatView.vue` holds `compileThread`
  and the "Compile all N reports" button in the composer footer, priced/limited
  by `compileState > 1`.
- Existing right-side panel machinery: `usePanelLayout` / `useSourcePane`,
  `ReaderPanel`, resizer (`PanelResizer`), and the right rail toggle in
  `ChatView.vue`.

## Sketch

### Print styling

- Raise body size for print (e.g. 11.5-12pt), increase line height, heading
  sizes, margins; ensure page breaks before/within sections don't orphan
  headings or split citations awkwardly.
- Style endnotes and citation markers for print; consider running headers/page
  numbers if CSS supports via `@page` margin boxes.
- Check the same stylesheet serves both single-report and combined export.

### Side panel for combined report configuration

- Replace the composer-footer compile button with a right-aligned panel opened
  from the floating right cluster on a finalized research turn.
- Panel configures the combined report before generating:
  - which reports/turns to include (all, or a selection),
  - ordering and section structure/normalization,
  - whether to synthesize a coherent narrative across turns (prose that flows
    from one finding to the next, deduplicated findings, one shared source
    list) versus a strict per-turn layout,
  - optional title, source style, and print options.
- **Confirmed**: a model-written synthesis replaces the coherent report, while
  the current no-model-call compile stays as a separate cheap option.
  **Important**: this needs evaluation (evals) to get right — the synthesis must
  not fully rewrite what the user read in the chat and must remain true to the
  sources and findings.
- Generating the coherent combined report likely needs a model pass (unlike the
  current no-model-call `Combine`), so it carries cost and should say so and
  respect usage limits; the existing compile endpoint semantics change.
- Output preview/read view and print/PDF/Markdown/EPUB export of the new
  combined report.

## Open questions

- Is the model-written coherent combined report replacing `POST
  /v1/research/{id}/compile` or a new endpoint/mode? **Decided: synthesis
  replaces compile; keep the cheap deterministic compile as a separate option.**
- What does "full findings" require — include every section and citation, or a
  synthesized narrative with citations preserved?
- Selection scope: whole conversation/thread or one report plus follow-ups?
- Print improvements ship independently and first, or together?
- Usage/cost: is a separate metered kind needed, and what plan/limit does it
  show against?
- Evaluation plan: how do we prove synthesis stays true to the sources and does
  not rewrite what the user read in the chat? (Needs a set of evals/criteria.)

## Related ideas

- [`styling-improvements.md`](styling-improvements.md) — floating right-side panel style.
