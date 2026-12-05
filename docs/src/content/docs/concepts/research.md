---
title: Research mode
description: How a question becomes a reviewed, cited report.
---

A research job is a row in Postgres. It outlives the process that started it. The steps in this page are the machine. Later steps fill in the plan, the evidence, and the report.

## States

```text
planning → awaiting_review → harvesting → writing → reviewing → done
```

`failed` and `cancelled` can be reached from any state that is not already finished. `done`, `failed`, and `cancelled` do not move again.

A worker claims `planning`, `harvesting`, `writing`, and `reviewing`. It does not claim `awaiting_review`. That state waits for a person to approve the plan or cancel the job. Approving moves the job to `harvesting`.

`reviewing` may return to `harvesting` twice. A third return is refused. The other way out of `reviewing` is `done`.

## One step at a time

A worker claims a job by setting a lease (`research.lease_ttl`, default 30 seconds). The claim is one short update. The step then runs. Its output, the transition, and a usage row are committed together. If the worker is stopped during the step, the lease is released and nothing is written. Another worker can run the same step. A crash that does not release the lease waits until the lease expires, then the job can be claimed again.

Two workers cannot commit the same step. The finish update matches the state and the worker that holds the lease.

## Budget

Creating a job reserves `research.job_budget_usd` (default 0.25) against the instance monthly cap and counts as one research request for that person today. The daily count is not returned if the job is cancelled. The reservation is.

Spend is recorded on the job and as a usage event tagged with the job id. When spend passes the job budget, the job goes to `writing` if it already has evidence, and to `failed` if it does not. The transition records `budget_exhausted`.

The question text is stored on the job. It is not written to the info log. A transition log carries the job id, the two states, the actor, and the outcome.

## Planning

`POST /v1/research` with `{"question","method"}` creates a job and drafts a plan. `method` may be omitted; the default is `literature-review`. The draft uses the utility model and the names of topics and sources already in the corpus. It does not retrieve passages. A valid plan moves the job to `awaiting_review`. An invalid draft is retried once and, if it is still invalid, the job stays in `planning` and the request answers 422.

The plan has three to seven sub-questions, a concept skeleton, and relations drawn only from `contradicts`, `mediates`, `reproduces`, `determines`, `transforms_into`, `presupposes`, and `expresses`. The same term may appear twice when the senses differ.

`GET /v1/research/{id}` returns that job to its owner. Another caller gets 404. Both routes require `research:run`. Creating a job counts against the daily research limit and reserves `research.job_budget_usd` on the monthly cap.

## Checkpoint

`GET /v1/research` lists the caller's jobs, newest first. `GET /v1/research/methods` lists the loaded method names.

A job in `awaiting_review` can be edited with `PATCH /v1/research/{id}/plan`, sending `{"version", "plan"}`. The version is the one on the stored plan; a different value is 409 `stale_plan`, so two editors cannot both win. The edited plan goes through the same validator the planner used, so an edit that breaks a rule is a 400 with the reason. An edit in any other state is 409 `wrong_state`.

`POST /v1/research/{id}/approve` moves `awaiting_review` to `harvesting`, and it is the only way a job starts reading. `POST /v1/research/{id}/cancel` moves any active job to `cancelled`. Both write an event with the caller as actor and both refuse a job that has already left the state they expect.

The research page at `/research` asks the question, waits for the plan, and shows it for editing. Sub-questions are reordered with Move up and Move down, which are ordinary buttons, so the order is changeable from the keyboard.

## Harvest

After approval the worker runs one bounded loop per sub-question. Each turn searches once, and the model answers with the passages it keeps as `{"chunk_id", "quote", "note"}`. A chunk id the loop did not see is dropped, and so is a quote that is not a substring of the passage after whitespace, case and line-break hyphen normalization. A formulation that is contested is kept on both sides rather than resolved.

Each sub-question that finishes is recorded, so a restarted harvest runs only what did not finish. The tool-call cap is 8 per sub-question. A harvest that keeps nothing fails the job with `no_evidence` rather than writing a report from nothing.

## Report

`GET /v1/research/{id}/report` returns the stored report: a summary, one section per sub-question, a synthesis, contradictions with a citation on each side, open questions, and the sources.

The model cites evidence ids. Footnote numbers are assigned in code by first use, and each definition is rendered from the stored evidence row — author, title, date, section path, deep link and the quoted span. A paragraph whose citations do not resolve to this job's evidence is dropped, and so is a contradiction that lacks a valid citation on one side. A footnote whose section was supplied in part says so.

After writing, a reviewer lists unsupported claims and gaps. Gaps send the job back to `harvesting` with that list, which runs a targeted search for them; a job makes at most two such rounds, and stops early when the budget is gone. A report written after the budget ran out is marked partial.

## Exports

A report leaves in three formats, all rendered from the stored report so the footnote numbers agree:

- `GET /v1/research/{id}/export.md` is Markdown with `[^n]` markers and one definition per footnote.
- `GET /v1/research/{id}/export.html` is a standalone print page. Use the browser's print dialog to save it as PDF.
- `GET /v1/research/{id}/export.epub` is an EPUB 3 package with two-way endnotes.

All three require `research:run` and return 404 when the job has no report. The print page escapes every model-produced string and ships no scripts. The EPUB is written with `archive/zip`: `mimetype` is the first entry and uncompressed, and every content document is well-formed XHTML.

## Progress

`GET /v1/research/{id}/events` streams progress. The first event carries the current state; later events report each finished sub-question with its kept and dropped counts, and each written report with its section count. The stream is live only, so a client that reconnects reads the job row for what it missed. A heartbeat keeps the connection open.
