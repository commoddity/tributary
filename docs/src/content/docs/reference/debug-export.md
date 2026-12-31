---
title: Debug export
description: Export one conversation's whole research run as a JSON file. Administrators only.
---

A research run keeps the evidence it used and the report it wrote. A method
that plans and harvests also keeps the queries that found the evidence, the
candidate window each query returned, and the answers the shortlist gave.
`simple-retrieval` records the queries it ran on the report's search trail and
writes no harvest trace. When a run goes wrong those are the records that say
why, so this page describes the route that exports them.

This is an operations tool for an administrator. A beta tester does not
download a JSON dump: the instance records the run in the database against
the tester's user id.

## Who can export

A planning, harvest, write or review step writes its prompts, queries and
answers to the `research_trace` table. A `simple-retrieval` job writes no
trace rows; its queries, hit counts and kept counts live on
`jobs[].reports[].report.search_trail`. `GET /v1/conversations/{id}/debug.json`
is served only to a caller holding `admin:manage`. Any other token answers 403.

An administrator opens the admin modal from the blue shield on the left of
the left capsule. The **DEBUG** button sits at the bottom right of that modal
and downloads the bundle for the open conversation.

## The bundle

```bash
curl -sS -H "Authorization: Bearer $TOKEN" \
  "http://127.0.0.1:8080/v1/conversations/$CONVERSATION_ID/debug.json" \
  -o debug-$CONVERSATION_ID.json
```

Or press **DEBUG** in the admin modal on the thread. The file is saved to
your device; nothing is uploaded.

One JSON document, with the run in the order it happened:

| Field | Contents |
| --- | --- |
| `meta` | the binary version stamped at build time (`dev` when nothing stamped it), the generation time, the conversation, and the knobs that shaped the run: job budget, lease, harvest window, tool calls, rerank, temperature, method names, and the `chat` object a clarification answers under — `context_budget_tokens`, `min_passages`, and `search_keep`, which is the `search.keep` setting the clarify engine borrows. `policies` records the per-call reasoning policy (`query_rewrite`, `shortlist`, `read`, `plan`, `simple_judge`, `simple_write`, `writer`, `reviewer`) with `reasoning_effort`, `no_thinking`, and `temperature`, including the resolved writer/reviewer thinking toggles. |
| `conversation` | every turn with its kind, payload, model, provider, prompt version, token counts and citation count. |
| `jobs[]` | each research job in the thread, oldest first, with `follow_up_of` so the chain is visible. |
| `jobs[].plan` | the accepted plan. |
| `jobs[].evidence[]` | every kept row, with the quote, the provenance and the full chunk text. |
| `jobs[].reports[]` | every stored revision, with its markdown, versions and the structured report, including `search_trail` on a simple-retrieval answer. |
| `jobs[].events[]` | the state machine's transitions, in sequence order. |
| `jobs[].trace[]` | the recorded steps, in arrival order. Empty on a `simple-retrieval` job. |
| `jobs[].prompt_versions` | the prompt versions **this job recorded as it ran**, keyed by file name. |
| `prompts[]` | the prompt files **the running binary carries now**, verbatim, with their versions: the plan, harvest, write, review, simple-retrieval judge and write, and revise prompts plus the clarification answer prompt. |

A trace row is one of:

| Stage | Kind | Holds |
| --- | --- | --- |
| `planning` | `plan` | the prompt and the raw answer. |
| `planning` | `plan_rejected`, `plan_accepted` | the rejection reason, or the accepted plan. |
| `harvesting` | `plan` | the sub-questions, scope, extra works, window size and concurrency. |
| `harvesting` | `query` | the query, its limit and the document ids it was confined to. A second row, when the reader selected works, names those `extra_document_ids`, how many passages they returned, and shows them. |
| `harvesting` | `candidates` | the exact window the model was shown: chunk id, document, title, section, score and passage. |
| `harvesting` | `shortlist` | the stage-one prompt, the raw answer, and the chunks chosen. `expanded_chars` and `expanded_tokens` record the total size of the expanded parent passages offered at shortlist time. |
| `harvesting` | `read` | the stage-two prompt, the raw answer, and whether it parsed. Its `chosen[]` entries carry `chunk_id` and `chunks`: the prompt labels every constituent of a hit that covers several adjacent chunks, and `chunks` lists them, so a quote can be traced to the one that actually holds it. `expanded_chars` and `expanded_tokens` record the total size of the expanded parent passages the read stage received. |
| `writing` | `write` | the writer prompt and the raw draft. |
| `reviewing` | `review` | the reviewer prompt and its answer. |
| `reviewing` | `review_verdict` | the gaps and unsupported claims the review found, and the round it was asked in. `gaps` are what another search could find; `draft_notes` are the findings a rewrite must fix instead, so a round that searched for a drafting fault is visible as `gaps` that should have been notes. |
| `reviewing` | `review_skipped` | why the review could not be read. The report still ships; the state alone cannot tell a skipped review from a clean one, so this row can. |
| `clarify` | `clarify` | a follow-up answered from this job's report: the question, the prompt version that answered it, `report_cited` (how many passages the report cited) and `report_supplied` (how many of those reached the answer), plus `supplied`, `omitted`, `candidates`, the tokens spent against the budget, the search keep, the `unit` each passage was supplied as (`chunk` body or expanded `section`), and the chunk ids that were supplied. A bundle without this row cannot tell a follow-up that read four passages from one that read fifty-seven. The row is written under the report's job, so a clarification appears in `jobs[].trace[]` and not in the conversation's own fields. |

Trace ids are the order of arrival across the whole job, not per sub-question.
A harvest runs several sub-questions concurrently, so the ids show which
sub-question raced which. Cite an id when you report a finding.

**A prompt version is not the prompt text.** `jobs[].prompt_versions` is what the
run recorded; `prompts[]` is what the binary holds now. When they disagree the run
predates a prompt change, and the text in `prompts[]` is not the text that
produced the report — read `prompts[]` as context, and report the version from
`prompt_versions` as the fact.

## What is deliberately absent

- **No credentials.** API keys, bearer tokens and the session cookie are never
  written to the trace or the bundle.
- **No passages that were never shown to a model.** The bundle carries the
  evidence a job kept and, when the method records them, the candidate windows
  it saw, not the corpus. A `simple-retrieval` trail names each query and how
  many hits and kept passages it returned; it does not carry the rejected
  candidate window.
- **No private material from another thread.** The bundle is one conversation,
  and it is served only to the subject that owns it; another subject's
  conversation answers 404, the same answer an unknown id gives.

The file is downloaded locally and is never uploaded anywhere. Keep it out of
the repository if it is going to sit in a working tree: it holds corpus text.

## Reading it

`/debug-research` is the skill that turns a bundle into a diagnosis. It takes
the symptom in your words and the file's path, reads the plan, the harvest and
the writer in the order the run took them, cites trace ids, and returns a root
cause and the smallest fix. On a `simple-retrieval` job it reads the search
trail, the kept evidence and the report, because that method writes no trace.
It edits nothing.

The failure classes it looks for are described there: deictic follow-up drift,
an empty shortlist, an off-topic plan, a budget-cut section, a duplicate
preamble, ranking loss, a gap follow-up that dropped the parent subject, and a
report that claimed nothing citeable while kept passages remained.
