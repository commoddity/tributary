---
title: Evaluation method
description: Question sets, metrics, judging, baselines, and the eval command.
sidebar:
  order: 25
---

## Context

Retrieval and answers need a repeatable measurement that CI does not pay for.

## Decision

A question set is YAML with id, question, kind, content types, gold documents, notes, difficulty, flags, and mode. A neutral public set over the sample corpus is committed under `backend/evals/sample/`. Private sets stay outside the tracked tree, and their outputs go to `backend/evals/out/`. Metrics are recall at 5, 10, and 20, nDCG at 10, and MRR, with breakdowns by kind and content type. An LLM judge scores faithfulness, citation precision, completeness, attribution, and abstention, and adds research-mode dimensions. A human-labelled subset of at least 30 answers reports judge agreement. Baselines are a plain model with no retrieval, a configurable external search adapter, Tributary's clarification answerer over corpus-wide retrieval, and Tributary research mode on a subset. The runner can sweep models and rerankers and rank them by quality per cost. `tributary eval run` takes a set path, optional baselines and models, a max cost, and a dry run, and writes `report.md` and `report.json`. The evaluation page explains the method and shows the latest public results.

## Consequences

Eval tasks fill the [evaluation](/tributary/evaluation/) page from the public set only. A run is manual and stops at its cost cap. CI does not start one.

Intent: [F08](https://github.com/commoddity/tributary/blob/main/planning/completed/mvp/intents/F08.md) decisions 1 through 9.
