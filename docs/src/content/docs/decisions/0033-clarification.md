---
title: Clarification
description: How a follow-up question is answered from a finished report.
sidebar:
  order: 33
---

## Context

Every typed question was already a research job, so a reader who had read a report
and wanted one term defined could only ask again: a new plan, a new harvest, minutes
and a job budget. The measured failure was a question about a single word, *"Can you
define the term rupture in this context?"*, answered by drafting a seven-sub-question
research plan. What the reader wanted was one model call over evidence the product
already held.

The old `POST /v1/chat` route was the only cheap answer path, and it was uncited by
construction: it retrieved from the whole corpus and answered whatever the model
wrote. It was kept after chat left the product only until a cited cheap path replaced
it.

## Decision

A finished report is the starting point for two actions, and the reader chooses one
before typing.

**Answer from this report** is a clarification. It reads the report's stored citations,
searches nothing outside the documents those citations came from, and answers with the
same contract a report gets: every marker is verified against stored passage text
before it is printed, and an answer with no surviving citation becomes the abstention
rather than an uncited claim. The answer streams into the thread as a `chat` turn and
is numbered from the conversation's highest citation, so `[4]` keeps meaning one
passage for the life of the thread.

**Research further** is a new job in the same thread with no plan review, inheriting
the previous turn's method and focus works. It is the deliberate, expensive choice.

`POST /v1/research/{id}/clarify` streams a clarification with the event vocabulary the
rest of the product uses. It requires `research:run` and a job that is the caller's. It
is metered against the daily answer limit and the monthly cap, and it creates no
research job, no plan and no checkpoint.

`POST /v1/chat` and `backend/chat` are deleted. The verifier machinery they carried —
passage assembly, quote checking, citation repair, the ungrounded-specifics check —
moved to `backend/clarify` unchanged, because a research report and an evaluation check
were already reading it.

## Consequences

- An old client that calls `POST /v1/chat` gets 404. The route is gone from the OpenAPI
  contract and from the SSE reference.
- A clarification is confined to a report's cited works even when there is exactly one,
  which is the opposite of the harvest's scope rule. That is deliberate: the narrow
  search is the cheap action's whole point.
- The grounded evaluation baseline keeps its name and key and now runs through the
  clarification answerer with corpus-wide retrieval, so a judged score still describes
  the product's cheap path rather than a deleted one.
- A clarification has no memory beyond the report's evidence. A reader who wants a
  conversation about the report is asking for a different feature.

Intent: [F10](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F10.md)
decisions 2, 3 and 4.
