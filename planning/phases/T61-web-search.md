# T61 — Web search client and report section

**Status**: Pending
**Feature**: F10
**Parent INDEX**: [INDEX.md](./INDEX.md)
**Depends-on**: T60
**Next**: T62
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

## Requirements

- [ ] Record the no-fetch decision: a fixed search endpoint is a different risk class from
      fetching a user-supplied URL, and the egress implications are accepted here.
- [ ] Config block following the `rerank` pattern: provider constant in the feature package,
      base URL, timeout, and the existing model API key. Off by default.
- [ ] Client for `POST /v1/tools/search` with `need_content: true`, returning title, url,
      snippet, summary, content, site name, date and the two scores.
- [ ] A minimum `rerank_score` (and optionally `authority`) gates what may be cited, so a
      content farm cannot enter a report by ranking.
- [ ] The harvest runs a web search per sub-question only when the job enables it, recording
      the results as web evidence through T60's shape.
- [ ] The writer gives web findings a separate section with their own numbering; a web claim
      is never blended into corpus prose.
- [ ] The report states when the web leg was unavailable, instead of silently printing
      corpus-only findings.
- [ ] Web spend is recorded against the job budget. The Search API bills per call
      ($0.75 per 1,000 successful requests), so `Usage.WithCost` and the budget guard learn
      to count calls.
- [ ] Client tests use a fake HTTP server: request shape, result mapping, a provider error,
      an empty result set, and a page whose content is empty despite `need_content`.

## Verification

- `make verify` green. No test calls the real endpoint.
- A test asserts a web citation whose quote is absent from the stored page content is
  dropped rather than printed.

## Notes

- Use the Search API, not the `deepseek_web_search` server tool. The provider's docs direct
  agents to the API; the server tools exist for conversations where the model chooses to
  browse. Genkit also strips builtin tools and discards response annotations, so the
  model-tool path is unreachable anyway.
- `site:`, `-site:`, `lang:`, `after:` and `before:` are query operators, so the recency,
  language and publication filters in `planning/FUTURE.md` need no new schema.
