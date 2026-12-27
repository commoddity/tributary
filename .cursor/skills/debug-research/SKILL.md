---
name: debug-research
description: >
  Diagnose a research run from its exported debug bundle: read the plan, the
  harvest and the writer in the order the run took them, cite trace ids as
  evidence, and return a root cause and a minimal fix. Manual only —
  /debug-research <what went wrong> <path to debug-<id>.json>
disable-model-invocation: true
allowed-tools: Read, Grep, Glob, Bash
---

# /debug-research — find why one run produced that report

The bundle is the run as it happened: every prompt, every query, the candidate
window each query returned, which passages the shortlist kept, the full text
the reader saw, every report revision, and the prompt files that were in the
binary at the time. It is evidence, so a diagnosis quotes it.

This skill **edits nothing**. It returns a root cause, the trace ids that prove
it, and the smallest change that would have prevented it. Fixing is a separate,
planned task.

## Arguments

```text
/debug-research <symptom> <bundle.json>
/debug-research "follow-up drifted into sanctions" ~/Downloads/debug-<id>.json
```

The symptom is the human's description, in their words. Two reports of the same
run can be different defects, so start from the symptom and let the bundle say
which stage produced it.

## The bundle

One JSON document. Read it with `jq`; do not read the whole file into the
conversation, because the passages are long.

| Field | What it holds | What it answers |
| --- | --- | --- |
| `meta.knobs` | budget, lease, harvest window, tool calls, rerank, temperature, methods | was the run shaped by a setting rather than by the model? |
| `conversation.messages` | each turn with kind, payload, usage | what did the reader see, in order? |
| `jobs[]` | each job in the thread, oldest first, with `follow_up_of` | which job is the one that went wrong? |
| `jobs[].plan` | the accepted plan | what did the run decide to investigate? |
| `jobs[].trace` | every recorded step, `id` ascending | what did each step send and receive? |
| `jobs[].evidence` | each kept row plus `full_text` | what was actually quotable? |
| `jobs[].reports[]` | every revision, with its markdown | did the writer or the planner change the subject? |
| `jobs[].events[]` | the state machine's transitions | where did it loop, fail or stop? |
| `jobs[].prompt_versions` | the prompt versions the job recorded | which prompt **actually** produced this report? |
| `prompts[]` | the prompt text the binary carries **now** | what does that version say? |

`prompt_versions` is the fact and `prompts[]` is context. A run made before a
prompt changed records the old version while `prompts[]` shows the new text, so
never quote `prompts[]` as what the model was told without checking the two agree.

Trace kinds, by stage:

- `planning`: `plan` (the prompt and raw answer), `plan_rejected`, `plan_accepted`.
- `harvesting`: `plan` (the sub-questions, scope and window), `query` (a search
  and its limit), `candidates` (the exact window shown, with score and
  passage), `shortlist` (the prompt, the answer, and the chunks chosen),
  `read` (the full prompt, the answer, and whether it parsed).
- `writing`: `write` (the prompt and raw draft). `reviewing`: `review`.

## Procedure

### 1. Locate the failing job

```bash
jq -r '.jobs[] | [.id, .state, .follow_up_of // "-", (.question|.[0:80])] | @tsv' bundle.json
```

A follow-up carries `follow_up_of`. The parent's `reports[0].markdown` is the
antecedent a deictic question points at; keep it in view.

### 2. Check whether the prompt carried the antecedent

```bash
jq -r '.jobs[] | select(.id=="<job>") | .trace[] | select(.kind=="plan") | .payload.prompt' bundle.json
```

Then search the prompt for the parent's subject. If the follow-up's question
says "these restrictions" and the prompt never names what they were, the defect
is upstream of the model: the planner had nothing to resolve it with. That is a
context defect, not a reasoning one, and it must be reported that way.

### 3. Read the harvest window that decided it

```bash
jq -r '.jobs[] | select(.id=="<job>") | .trace[]
  | select(.kind=="candidates")
  | [.id, .sub_question_id, .turn, .payload.query, (.payload.hits|length)] | @tsv' bundle.json
```

For the turn that produced the off-topic evidence, list what the model was
shown:

```bash
jq -r '.jobs[] | select(.id=="<job>") | .trace[]
  | select(.kind=="candidates" and .id==<trace id>)
  | .payload.shown[] | [.score, .chunk_id, .title, (.section|join(" > "))] | @tsv' bundle.json
```

If the on-subject works are absent from this window, ranking lost them and the
writer was blameless. If they were present but not chosen, the shortlist is at
fault; compare `shortlist.payload.answer` with `shortlist.payload.chosen`.

### 4. Confirm the writer was honest

```bash
jq -r '.jobs[] | select(.id=="<job>") | .reports[] | "--- revision \(.revision)\n\(.markdown)"' bundle.json
```

A report that states plainly it continues an earlier one, while arguing a
different subject, is the signature of a harvest window that fed it the wrong
passages. Blaming the writer here sends the fix to the wrong package.

### 5. Name the defect class

Each has a tell in the bundle and a different fix:

- **Deictic follow-up drift.** The follow-up's plan prompt lacks the parent
  question and works, and the plan names a different field. Fix: pass the
  parent report into the planner, and refuse a plan that shares nothing with it.
- **Empty shortlist.** `shortlist.payload.chosen` is empty or the answer is not
  an array. Fix: the stage-one prompt or its output budget, not the ranking.
- **Off-topic plan.** `plan_accepted` names a subject the question did not. Fix:
  the plan prompt or the guard that checks it against the parent.
- **Budget-cut section.** `reports[].partial` is true, or a section is missing
  while `meta.knobs.job_budget_usd` was reached. Fix: budget or section count,
  not the prompt.
- **Duplicate preamble.** A continuation sentence appears in both the payload
  and the stored turn content. Fix: render it once, in the card.
- **Ranking loss.** The right works were never in any `candidates` window. Fix:
  the query the harvest used, or the window size.

### 6. Report

Return, in this order:

1. The symptom the human described, in one line.
2. The stage the bundle blames, with the trace `id`s that show it.
3. Which prompt version was in force (`jobs[].prompt_versions`), and whether the
   text in `prompts[]` matches it — if not, say the text is not the one that ran.
4. The smallest change that prevents a recurrence, named as a file and a
   behaviour, not as a sketch of code.
5. What the bundle does **not** show, when the answer is not in it.

## Do not

- Edit code, prompts or tests. This skill diagnoses.
- Blame the model when the prompt lacked the antecedent, or the harvest window
  lacked the evidence.
- Quote a passage as evidence without its trace id.
- Read the whole bundle into the conversation. Query it with `jq`.
- Treat a missing trace as proof of a defect: a run from before traces were
  always recorded has no trace, and the bundle's `meta.version` then describes
  a different binary than the run.

## Common rationalizations

| Excuse | Required action |
| ------ | --------------- |
| “The report reads badly, so the writer prompt is wrong.” | Name the stage the trace blames. A short harvest produces the same bad report from a correct writer. |
| “The bundle is large; I'll read it end to end.” | Query it with `jq` and quote the rows that matter. |
| “This is obviously the same bug as before, so the fix is the same.” | This skill reports what this run shows. A prior diagnosis is not evidence for this bundle. |
| “The prompt text in `prompts[]` is what the model saw.” | Check `jobs[].prompt_versions` first. A mismatch means that text did not run. |

## Red flags

- A root cause with no trace id beside it
- A fix that names a package rather than a file and a behaviour
- A quote that is not in the passage it cites
- A stage blamed for a choice an earlier stage made

## Under pressure

- “Just tell me what to change so this stops happening.” → Return the smallest
  change that prevents a recurrence, and say what it does not fix.
- “We have no time to export a bundle.” → With no bundle there is no diagnosis;
  say so rather than guessing from the report alone.

## Verification

- [ ] Every claim in the report quotes the bundle and carries a trace id
- [ ] The prompt version was checked against `prompts[]`
- [ ] The fix names a file and a behaviour
- [ ] No file was edited
