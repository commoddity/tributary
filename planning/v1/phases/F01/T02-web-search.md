# T02 — Web search

**Status**: Pending
**Feature**: F01
**Origin**: moved from the MVP tree (old F14) on 2026-12-16
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T01
**Next**: T03
**Layer**: L5
**Behavior change**: yes
**Irreversible**: no

## Description

Path: report with web sources. With web search enabled on a job, the harvest
searches the web through DeepSeek's Search API and the report prints those findings
in their own section.

The server never dials a search engine or a result page: it POSTs to one
operator-configured endpoint, as `backend/embed` and `backend/rerank` already do.
That distinction needs a recorded decision in this task, because it is the first
time the server's egress targets a search service.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-06 | created | — | Pending | stub from the F10 intent | |
| 2026-12-11 | moved | Pending | Pending | F10's web task, now F14 | |

## Requirements

- [ ] Record the no-fetch decision: a fixed search endpoint is a different risk class from
      fetching a user-supplied URL, and the egress implications are accepted here.
- [ ] Config block following the `rerank` pattern: provider constant in the feature package,
      base URL, timeout, and a key of its own (there is no single model API key to reuse).
      Off by default.
- [ ] A job records whether the web leg runs, in `research_jobs.web_search`
      (`NOT NULL DEFAULT false`), so a reloaded job can say what it did; the request field
      and the column are added together. This task also adds the one control that writes it:
      a **Search the web** switch in the MVP's research-setup dock (F11 T71), rendered only when a
      search provider is configured, with the copy the intent settled. Until now the dock
      shipped without that control on purpose, so no reader met a switch nothing answered.
- [ ] Client for `POST /v1/tools/search` with `need_content: true`, returning title, url,
      snippet, summary, content, site name, date and the two scores.
- [ ] A minimum `rerank_score` (and optionally `authority`) gates what may be cited, so a
      content farm cannot enter a report by ranking.
- [ ] The harvest runs a web search per sub-question only when the job enables it, recording
      the results as web evidence through T01's shape.
- [ ] Perspective-balancing query plan: each contested sub-question's web searches cover at
      least two angles (official/mainstream, critical/independent, non-Western/Global South,
      local-language via `lang:`), enforced by a structured angle tag on the planned query
      validated before search (not prompt-only), with the planner instructed to seek
      non-Western and non-mainstream sources and not default to one narrative.
- [ ] Structured coverage/perspectives field on `report.Report` (rendered in the web section and
      exports, assertable in tests) naming which perspectives the evidence includes and which
      it lacks; partial coverage is never presented as a complete answer.
- [ ] Reviewer pass over the web section flags unsupported or overreaching claims before save,
      alongside the existing no-fabricated-specifics rule and per-source provenance/kind record.
- [ ] Carry the dialectical constraints into the web prompts: hold contradictions open, read
      passages in context rather than isolated snippets, keep senses/periodization distinct,
      distinguish primary sources from commentary, ground interpretation in established
      scholarship; a corpus-vs-web (or cross-perspective) contradiction is preserved and
      labelled, not flattened.
- [ ] Bounded refinement before giving up: when the web leg returns nothing useful, run at
      least one reformulation/refinement attempt (broader/narrower query, language switch,
      site-restricted academic search) then report honestly.
- [ ] The web queries and results append to the search trail v0-beta F07 T89 records (query,
      hits, kept, source kind); a web leg that returns nothing writes the trail and an explicit
      honest statement of what it could and could not establish, and open questions may say a
      web search was attempted and what would still settle it.
- [ ] The page content is stored, and a quote that does not appear in it is dropped rather than
      printed. The writer prompt has a measured output cap, so page bodies are bounded rather
      than pasted whole.
- [ ] The writer gives web findings a separate section with their own identity; a web claim
      is never blended into corpus prose.
- [ ] Web source explanations follow T89's citation and sentence contract: sentence count
      varies with relevance and evidence (not a fixed two-sentence template), and no source
      repeats the same citation marker on consecutive sentences; one verified passage is cited
      once, or distinct verified passages are cited per sentence.
- [ ] The report states when the web leg was unavailable, instead of silently printing
      corpus-only findings.
- [ ] Web spend is recorded against the job budget. The Search API bills per call
      ($0.75 per 1,000 successful requests), so the job's cost path learns to count calls:
      `Usage.WithCost` prices tokens only and `StepResult.SpendDelta` is the job's route.
- [ ] Client tests use a fake HTTP server: request shape, result mapping, a provider error,
      an empty result set, and a page whose content is empty despite `need_content`.
- [ ] Tests for the perspective query plan (angle tags and validation), the coverage field,
      the reviewer pass catching an unsupported/overreaching web claim, and the refined-retry
      then honest-statement path; no test calls the real endpoint or a paid model.

## Verification

- `make verify` green. No test calls the real endpoint.
- A test asserts a web citation whose quote is absent from the stored page content is
  dropped rather than printed.
- A test asserts a per-call charge reaches the job's spend, and a provider failure does not fail
  the job but marks the web leg unavailable.

## Notes

- Use the Search API, not the `deepseek_web_search` server tool. The provider's docs direct
  agents to the API; the server tools exist for conversations where the model chooses to
  browse. Genkit also strips builtin tools and discards response annotations, so the
  model-tool path is unreachable anyway.
- `site:`, `-site:`, `lang:`, `after:` and `before:` are query operators, so the recency,
  language and publication filters in `planning/FUTURE.md` need no new schema. F11's dock passes
  a job's date bounds through `after:`/`before:`; this task must accept them and must not
  add a UI control of its own.
- Every production research step currently returns a `StepResult` with no `SpendDelta`; only
  tests set it. Counting web calls is the first real use of that field.
- v0-beta F07 T89 defines the corpus search trail and honest no-answer wording; this task
  extends that record with web queries rather than inventing a second trail.
- The perspective quota and coverage field are the answer to the source-monoculture failure
  observed in the debug session; the refined-retry + honest statement is the answer to its
  dead-end follow-up.
