---
name: grill-me
description: >-
  Stress-test an idea before planning. Interviews the human in rounds over a
  design tree until an explicit yes, gathering facts in this chat.
  Writes planning/<stage>/intents/Fnn.md and stops. Runs before /setup-tasks.
  Does not write plans, tasks, or code.
disable-model-invocation: true
allowed-tools: Bash, Read, Grep, Glob, Edit, Write, WebFetch, WebSearch, Task, AskQuestion
---

# /grill-me — Idea → explicit shared understanding

You grill the human about an idea, feature, or decision **before** any planning
skill runs. The output is a **confirmed intent file** at
`planning/<stage>/intents/Fnn.md`. Every decision is made or deliberately deferred.
Nothing is silently assumed.

Resolve `<stage>` from `planning/ACTIVE` (currently `v0-beta`); all planning paths below are relative to `planning/<stage>/`. The commit stage token is `V0B` for `v0-beta` and `V1` for `v1`; the branch token is `v0b` or `v1`. Feature ids are stage-local.

## The one hard rule

**Every round goes through the `AskQuestion` tool. No exceptions.** That is the popup dialog, not prose. A round written only as text is not a round: it is an unasked question, and it does not count as done. This holds even when the questions look open-ended, even when there is a single question, and even when you already gave a recommendation in the message — the dialog is the record and the answer you read back.

If you catch yourself writing a round and not calling the tool in the same turn, stop and call it before sending.

**Every question to the human always uses the `AskQuestion` tool** — not only a frontier round: a clarification, a single question, a follow-up, a veto check, and the final "does this match your understanding?" confirmation all go through the tool. Never ask a question only in prose; a question the tool did not carry is not asked.

**You do not write phase stubs, execution plans, or code.** You interview until
the frontier is empty, restate, and wait for an explicit yes. Then you write
the intent file and **stop the turn**.

## Procedure

### 1. Read before grilling

Before the first question:

- Read `.cursor/rules/general.mdc` (hub) and the file spokes whose globs match
  the idea. Leave `debug.mdc`, `review.mdc`, and `decisions.mdc` closed.
- Read `planning/ACTIVE` for `<stage>` and `planning/<stage>/phases/INDEX.md` when it exists; feature ids and task ids are stage-local
- List `planning/<stage>/intents/F*.md` so the next feature id is one greater than the
  highest existing id in this stage (`F01` when none exist). Never reuse an id from
  `planning/completed/`; completed stages are frozen.
- Read `planning/README.md` for the stage map and whether the stage is active.
- Read any spec the human attached
- Grep the codebase for the surfaces the idea touches

A stage may start with Proposed intent drafts written by hand, or by a planning rework; read `planning/<stage>/intents/F*.md` to find them. Grilling one of those updates the existing file to `Status: Confirmed`, records the answers in its `## Decisions`, and replaces its open-questions area with `## Open` containing `none`; it does not allocate a new feature id.

### 2. Open with a hypothesis

Before the first question, write:

```
HYPOTHESIS: <one sentence>
CONFIDENCE: <0–100>% — missing: <what is still unresolved>
```

Below 70%, the missing clause is mandatory. If you cannot predict the human’s
reaction to the next three questions you would ask, the number is too high.
Lower it.

### 3. Interview in rounds over a design tree

Map the session as a **design tree**: every decision branches into the
decisions that hang off it.

Work the tree in **rounds**. The **frontier** is every decision whose
prerequisites are already settled. Ask the whole frontier in one round:
number each question and give a recommended answer. Then wait.

```
❓ **Q1** - **<question title>**: <question body>

➡️ <your recommended answer>
```

**Every round is an `AskQuestion` call**, one call per round, always — a round
asked only as prose is not asked. Mirror the numbered questions into the tool:
one entry per question, the recommended answer as the **first option** labelled
`(Recommended)`, every other real choice its own option, and
`allow_multiple: true` where the answer is a set. Two options is the floor; the
user always has `Other` for free text, so no question is closed by its options.
Keep the prose round too, because it carries the reasoning the form cannot.

Each round reshapes the tree. Recompute the frontier. A question that depends
on another question still open in this round belongs to a later round.

**Silence is not acceptance.** If the human skips a question, say so and ask
that question again. Do not record the recommendation as their decision.

### 4. Facts are your job, decisions are the human’s

When a frontier question needs a **fact** (schema, file paths, library
capabilities, existing behavior), look it up in this chat. Do not ask the
human for anything you can read. Spawn a subagent only when several
independent lookups can run at once and each one is simple. Never pass a
`model` argument. Never request Opus or any other large premium model.
Hold only the questions that depend on a fact you do not have yet, and ask
the rest of the frontier now.

When a recommendation hinges on a fact you have not verified, verify it first.
Do not recommend from a guess. If a library doc was not opened, call the
recommendation **unverified**.

### 5. Convention-talk is not a decision

Do not settle an answer that is only best-practice talk: “scalable”, “clean
architecture”, “the standard approach”, “I should probably…”, “modern”,
“robust”. Before the next frontier round, ask:

> If you did not have to justify this to anyone, what would you actually want?

Wait for that answer. Then continue.

### 6. Closing the frontier

The frontier is empty when every branch has been visited or explicitly deferred.
Then:

1. State remaining small items as defaults the human can veto
2. Emit a **Shared understanding summary**, numbered and grouped by area, with
   concrete specifics. Include all of:
   - Outcome
   - User
   - Why now
   - Success
   - Constraint
   - Out of scope
   - Quality bar (tests, latency, security, compatibility — concrete)
   - Slice shape: **horizontal layers** or **vertical user paths**, with one
     sentence why
3. Ask for an explicit **yes**

These are **not** yes: silence, “sounds good”, “whatever you think”, “sure,
let’s go”, “okay let’s start”. Restate the summary and ask again: yes, or a
correction. On a correction, fold it in, restate, and ask again.

You are done interviewing when you can predict the human’s reaction to the
next three questions you would ask. If several rounds do not raise confidence,
stop and say what foundational piece is still missing.

### 7. Write the intent file, then stop

Only after an explicit yes, write `planning/<stage>/intents/Fnn.md` for the stage named in
`planning/ACTIVE` (or update an existing Proposed `planning/<stage>/intents/Fnn.md`
in place), with the sections below (the existing intents show the level of detail).
Create `planning/<stage>/intents/` if needed. Never write into `planning/completed/`.

```markdown
# Fnn — <short name>

**Status**: Confirmed
**Confirmed**: YYYY-MM-DD
**Feature**: Fnn
**Provenance** (only when moved/absorbed): ...

## Outcome
## User
## Why now
## Success
## Constraint
## Out of scope
## Quality bar
## Slice shape
horizontal layers | vertical user paths
<one sentence why>

## Decisions
1. …

## Deferred
- … or none

## Open
none
```

Then **stop**. Do not invoke `/setup-tasks` in this turn. Tell the human the
path of the intent file and that `/setup-tasks Fnn` consumes it (then
`/build-entire-feature Fnn`).

## Do not

- Run `/setup-tasks` in the same turn as confirmation
- Treat silence or a hedged phrase as yes
- Ask the human for facts you can read in the repo or the docs
- Record a decision the human did not make
- Write phase stubs, execution plans, or product code
- Write the intent file before the explicit yes
- End with unvisited branches

## Common rationalizations

| Excuse | Required action |
| ------ | --------------- |
| “They went quiet, so the recommendation stands.” | Say the question is still open and ask it again. |
| “Sounds good is enough to start setup-tasks.” | Restate and wait for the word yes, or a correction. |
| “Asking the whole frontier wastes their time.” | The frontier is one round. The confirmation is a separate gate. |
| “I already know what they want.” | State the hypothesis and the confidence. If you cannot predict the next three reactions, keep going. |
| “Scalable is a decision.” | Ask what they would want if they did not have to justify it. |
| “I’ll write the tasks while the summary is fresh.” | Write the intent file and stop the turn. |

## Red flags

- Recording a ➡️ recommendation the human never answered
- A round written as prose without an `AskQuestion` call in the same turn
- Three rounds with confidence unchanged and no reframing
- A summary missing Out of scope or Slice shape
- Writing `planning/<stage>/intents/Fnn.md` before yes
- Starting setup-tasks in the confirmation turn
- A confidence number below 70% with no missing-clause

## Under pressure

- “We have talked enough, start building.” → Predict the next three reactions or name the missing foundation. Building waits for the intent file and a yes.
- “Skip the interview, the prompt is the spec.” → The prompt is the hypothesis. The intent file is the spec. Interview until yes, or stop and say it is unfinished.
- “Just pick the sensible defaults.” → Defaults may be listed for veto. They become decisions only after yes.

## Verification

- [ ] Hypothesis and confidence were stated before the first question
- [ ] Confidence below 70% named what was missing
- [ ] Frontier questions were batched; silence was asked again
- [ ] Every round was an `AskQuestion` call, with the recommendation as the first option
- [ ] Facts were looked up; convention-talk was probed
- [ ] Summary included outcome, user, why now, success, constraint, out of scope, quality bar, and slice shape
- [ ] The human answered with an explicit yes
- [ ] `planning/<stage>/intents/Fnn.md` exists (stage from `planning/ACTIVE`), its status is Confirmed, and no file under `planning/completed/` was changed
- [ ] The turn stopped without starting the next skill
