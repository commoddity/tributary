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
