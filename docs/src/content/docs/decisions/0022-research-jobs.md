---
title: Research jobs and method documents
description: The research state machine, budgets, and method files.
sidebar:
  order: 22
---

## Context

A long report is a job that a person can stop, and it needs a method for the kind of question.

## Decision

`research_jobs` and `research_events` move through planning, awaiting review, harvesting, writing, reviewing, and done, plus failed and cancelled. Reviewing may return to harvesting at most twice. Workers claim jobs with `SELECT … FOR UPDATE SKIP LOCKED`, and each step is idempotent so a restart resumes. Each job has a token and cost budget, reserved against the person's limits. Exceeding the budget moves the job to writing with what it has, or to failed when nothing usable exists. Method documents are Markdown with `name`, `description`, and `when_to_use`. The repository ships neutral examples. Private methods stay outside tracked files. The planner proposes one method and the person can change it.

## Consequences

Task T45 starts the [research](/tributary/concepts/research/) page. Task T44 fills the [method documents](/tributary/reference/method-documents/) page. Private method files are never committed.

Intent: [F07](https://github.com/commoddity/tributary/blob/main/planning/intents/F07.md) decisions 1, 2, and 3.
