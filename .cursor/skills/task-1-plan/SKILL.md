---
name: task-1-plan
description: >
  Plan or re-plan a single phase task from planning/<stage>/phases/. Produce a
  handoff-ready plan, including V0B Fnn Tnn Sn commit subjects, so the next phase
  can run /task-2-execute. Manual only — /task-1-plan TXX.
disable-model-invocation: true
allowed-tools: Bash, Read, Grep, Glob, Edit, Write, WebFetch, WebSearch, Task
---

# /task-1-plan — Plan one atomic phase task

You refine **one** task file under `planning/<stage>/phases/` so the next phase can
run `/task-2-execute` without rediscovering the design. Stay on the model
the human selected. You do **not** implement product code.

**Subagents.** Do the plan in this chat. Spawn a subagent only when several
independent lookups can run at once and each one is simple (one directory,
one doc). Never pass a `model` argument. Never request Opus or any other
large premium model. A single-file read stays inline.

**Autonomous mode** (launched by `/build-entire-feature`): do not ask the human.
Resolve ambiguity from the intent; record a binding choice in this task's execution plan. A later task copies only the lines it must obey. Do not append to `decisions.mdc`. A
size-check failure becomes more slices inside this task, not a split. Return
`NEEDS_HUMAN` (see that skill) only when the intent cannot settle a choice that
changes scope, cost or security.

Resolve `<stage>` from `planning/ACTIVE` (currently `v0-beta`); all planning paths below are relative to `planning/<stage>/`. The commit stage token is `V0B` for `v0-beta` and `V1` for `v1`; the branch token is `v0b` or `v1`.

## Arguments

- Task id: `T01` … `Tnn` (or a path like `planning/<stage>/phases/Fnn/T03-….md`)
- If omitted: read `planning/<stage>/phases/INDEX.md` and pick the first `Pending` task
  whose Depends-on is `✅` or `—` (or a `Planned` task with no open execution plan)

## Hard constraints

Tributary specifics:

- `planning/<stage>/intents/Fnn.md` is the decision record. Where the stub or a spoke
  disagrees with it, the intent wins; note the fix for the stub.
- Plans never call paid APIs from tests: name the fake or recorded fixture.
- DB-backed steps use `//go:build integration` and `make test-integration`.
- Examples, fixtures and names stay neutral (`private-material.mdc`).
- A new external library gets a dependency spoke step (Docs URL opened).

1. Follow `.cursor/rules/general.mdc` — Karpathy Behavioral Guidelines and the
   domain spokes.
2. Stay inside this task’s acceptance criteria.
3. Execution plan steps use `→ verify:` pairs.
4. **Handoff fidelity.** The next phase must be able to implement the plan
   without guessing paths or inventing design. Vague plans stay unplanned.
5. Prefer the hub’s verify command. Plans include lint + test, and tests for
   new behavior.
6. Study references in the stub. Reimplement. Do not vendor forbidden trees.
7. Use the stack stated in the hub. Do not switch languages or toolchains.
8. If the task is ambiguous, stop and ask.
9. Commit subjects follow **Commit messages** in the hub:
    `V0B F01 T01 S1 Add the tunnel URL parser.`
    Machine check: `^(V0B|V1) F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$`
10. Behavior changes plan a failing test before the production edit. Renames
    and scaffolding do not.
11. Any irreversible step (auth, destructive migration, deletion, payments,
    secrets, or anything `git revert` cannot undo) is marked **Pause** in the
    plan.

## Procedure

### 0. Branch off the current branch

Do this before editing the plan. The branch name is the staged branch stem:
`<stage>-Fnn-Tnn-<slug>` (for example `v0b-F01-T01-skeleton`, `v1-F01-T01-evidence-provenance`),
where `<stage>` is `v0b` for `v0-beta` and `v1` for `v1` (lower-case, no hyphen).

When this is the first task of its feature (no earlier INDEX row has the same
feature id) and a lower feature id exists, run the merge check from
`/build-entire-feature` first. If that feature is not merged into `main`,
stop. Do not create a branch.

When the check passes, or when this is the first task and there is no lower
feature:

- If `origin/main` exists, `git checkout main` and `git pull --ff-only origin main`.
  A pull that is not fast-forward stops the run.
- If `main` has no commits yet, stay on it.

Then open this task's branch from the branch you are on:

```bash
git checkout -b <branch-stem>
```

If that branch already exists, `git checkout <branch-stem>` and stay there. Do
not recreate it and do not retarget it. This skill does not commit or push.
Later tasks of the same feature branch off the task branch you are already on.

### 1. Load context

- Spokes are terse: they list constraints, not procedures. Missing guidance
  is normal; derive it from the intent and the library docs.
- Read `planning/<stage>/phases/INDEX.md` and the target task file
- Read the feature’s `planning/<stage>/intents/Fnn.md` (the Feature field on the task
  and the INDEX row). If that file is missing, stop and tell the human to run
  `/grill-me`.
- When the Depends-on task is `✅`, read its **Learnings** and **Verification** sections
  and its committed code before writing the plan
- Read the hub, the domain spokes for this task, and the file-craft spokes
  whose globs match the paths you will edit. Leave `debug.mdc` and `review.mdc`
  closed.
- When a choice will bind a later task and `planning/<stage>/intents/Fnn.md` does not
  already record it, write it in this task's execution plan. Do not open
  `.cursor/rules/decisions.mdc` to append a journal entry. Leave that file closed.
- Check the repo yourself. Use a subagent only for several independent
  areas at once, and do not set its model. If a doc was not opened, mark
  that claim unverified.

### 2. Reality check

List what exists against what the task assumes. Update notes when the codebase
diverged. Record **Reality notes** left by an upstream close-out. Honour the
`**Origin**` line on moved stubs (old feature/task ids are historical, not
current stage ids).

### 3. Size check

Stop and ask the human to split the task (via `/setup-tasks` for the active stage) when any of
these are true:

- The title joins two capabilities with “and”
- Behavior acceptance criteria need more than five bullets
- The work touches two independent subsystems

Do not silently widen the task. In autonomous mode, plan extra slices instead
and record the size note in the task file.

### 4. Write the execution plan

Write for a junior executor. No implied context.

```markdown
## Execution plan (filled by /task-1-plan)

**Date:** YYYY-MM-DD
**Codebase snapshot:** …
**Stage:** <stage> (`planning/ACTIVE`)
**Feature:** Fnn (stage-local id)
**Task:** Tnn
**Behavior change:** yes | no
**Irreversible:** yes | no

### Context for executor
- Goal in one paragraph
- Key files (paths)
- Invariants from rules that apply

### Steps
1. … → verify: …
2. For a behavior change, the first product step is a failing test → verify: the new test fails for the intended reason
3. Implementation → verify: the new test passes

If the quality bar names a number (latency, memory, throughput, or size) or
the human reported slowness, step 1 measures the current number and states the
pass condition. Otherwise do not add a measurement step.

### Tests to add
- …

### Commit subjects
1. `<COMMIT-STAGE> Fnn Tnn S1 One imperative sentence.`
2. `<COMMIT-STAGE> Fnn Tnn S2 One imperative sentence.`

### Verify commands
- `make verify`

### Risks / pitfalls
- …

### Pause points
- none | <irreversible step, why git revert is not enough>

### Out of scope
- …
```

Set Status to `Planned` only when the next phase could follow the plan cold,
including the commit subjects. Append a Status History row.

Planned subjects are proposals. Execute may rewrite a sentence when the slice
changes. It may not reuse an `S` id.

### 5. Output to the user

Ready / key steps / acceptance criteria / first commit subject /
next: `/task-2-execute TXX`

## Do not

- Implement the task
- Expand scope into later layers
- Mark INDEX `✅`
- Leave a plan that forces the next phase to redesign
- Invent a commit subject that fails the machine check
- Hide an irreversible step inside an ordinary step

## Common rationalizations

| Excuse | Required action |
| ------ | --------------- |
| “The executor will find the files.” | Name the paths. An unnamed path means the plan is not Planned. |
| “Tests can be added at the end.” | A behavior change’s first product step is a failing test. |
| “One commit for the whole task is simpler.” | Write one subject per slice. Execute commits each slice locally. |
| “Auth is just another step in the plan.” | Mark it Pause. Execute waits for a human. |
| “The title’s ‘and’ is stylistic.” | Two capabilities are two tasks. Stop and ask for a split. |
| “I’ll skip the intent file; the stub is enough.” | Read `planning/<stage>/intents/Fnn.md`. The stub does not replace it. |

## Red flags

- Steps without `→ verify:`
- “Add tests” with no cases
- Commit subjects missing, or more than one sentence
- `git add -A` in the plan
- Irreversible work with **Irreversible:** no
- Status set to Planned while a path is still “somewhere in the repo”

## Under pressure

- “The user wants code now, planning is overhead.” → The plan is the task. Execute without it redesigns.
- “Ship a thin plan and let execute explore.” → Exploration belongs here. Execute follows the plan or sends it back.
- “Mark it Planned so the index looks active.” → Planned means the next phase can implement it cold.

## Verification

- [ ] Staged task branch (`<branch-token>-Fnn-Tnn-<slug>`) exists and was opened off the current branch
- [ ] The previous feature's pull request was merged before this feature's first branch
- [ ] Intent file (`planning/<stage>/intents/Fnn.md`), INDEX, task (with any `Origin`), hub, and spokes were read
- [ ] Reality check recorded
- [ ] Size check passed, or a split was requested
- [ ] Every step has `→ verify:`
- [ ] Behavior changes start with a failing test
- [ ] Every planned subject matches `^(V0B|V1) F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$`
- [ ] Irreversible steps are Pause points
- [ ] Status is Planned only when the handoff bar is met
