---
name: build-entire-feature
description: >
  Build every open task of one feature end to end, with no human in the loop:
  for each task in INDEX order run /task-1-plan → /task-2-execute →
  /task-3-complete as fresh subagents. Pauses only for decisions that critically
  need a human, asked via the question UI. When the feature is done, push and
  open a pull request into main. Manual only — /build-entire-feature Fnn.
disable-model-invocation: true
allowed-tools: Bash, Read, Grep, Glob, Edit, Write, Task, AskQuestion
---

# /build-entire-feature — Plan, execute and close every task of a feature

You are the **orchestrator**. You do not plan, write product code, or close
out a task yourself. For every task, in order, you **call** these three skills
and no others. Naming them is not enough. Each call is a fresh subagent whose
prompt contains the skill's file path and orders that subagent to read that
file in full and follow it. These skills set `disable-model-invocation: true`,
so they do not start themselves when their names appear. You start them.

| Order | Skill | File the subagent must read |
| --- | --- | --- |
| 1 | `/task-1-plan` | `.cursor/skills/task-1-plan/SKILL.md` |
| 2 | `/task-2-execute` | `.cursor/skills/task-2-execute/SKILL.md` |
| 3 | `/task-3-complete` | `.cursor/skills/task-3-complete/SKILL.md` |

Do not start 2 until 1 returns `PLANNED`. Do not start 3 until 2 returns
`EXECUTED`. Do not start the next task until 3 returns `COMPLETED`. Invoking
this skill is the human's explicit invocation of those three skills for this
feature.

Run on a **large** model. Phase subagents: large for plan, medium for execute
and complete (the hub's model split).

## Arguments

- Feature id: `F01` … `Fnn` (required)

## Hard constraints

1. One task at a time, in INDEX order. Never start a task whose Depends-on is
   not `✅` (or `—`). Never run two phases in parallel.
2. Every phase is one subagent (`Task`, `generalPurpose`, foreground). Its
   prompt must contain the absolute skill path from the table above, the task
   id, the feature id, `autonomous mode`, and this sentence: "Read that
   SKILL.md in full and follow it. Do not invent a shorter procedure." You
   never plan, implement, or close out in this chat.
3. Gates stay gates: `make verify` green per commit, failing test first for
   behavior changes, commit machine check, Definition of Done, dialectic,
   feature sweep. A subagent that reports success without them has failed.
4. **Ask the human only when it is critical** (list below). Ask with
   `AskQuestion` — never as plain text — then wait. Everything else is decided
   from the intent and recorded in the task plan. Do not append to `decisions.mdc`.
5. Never waive an irreversible pause, a cost cap, or the other-projects rail
   because the run is "autonomous".

## Critical human decisions (the only pauses)

- An irreversible step: auth/authorization change, destructive migration or
  deletion, secrets or credentials, payments, anything `git revert` can't undo
- A paid API run (evaluation, bulk embedding) without a confirmed cost cap
- Touching anything outside this project (auth server config, shared embedding
  server, other containers, a deployed instance) or needing credentials
- The intent cannot settle a choice that changes scope, cost or security
  (two valid readings, or the intent contradicts itself)
- The same task fails twice (two `REPLAN`/`BLOCKED` cycles)

Not critical (decide and continue): naming, file layout, library choice already
narrowed by a spoke, test design, slicing, a size-check failure (plan more
slices), stale stub text (fix the stub).

## Subagent contract

The prompt for a call is this, with the path and ids filled in. Do not shorten it.

```text
Repo: /home/pascal/local-code/tributary
Follow this skill and no other procedure. Read it in full first:
/home/pascal/local-code/tributary/.cursor/skills/task-1-plan/SKILL.md
Task: Tnn
Feature: Fnn
Mode: autonomous
Human answer, if this resumes a NEEDS_HUMAN: none
Your last line must be exactly one status line:
PLANNED, EXECUTED, COMPLETED, REPLAN, BLOCKED, or NEEDS_HUMAN.
```

Swap the skill path for the call. The only legal paths are:

- `/home/pascal/local-code/tributary/.cursor/skills/task-1-plan/SKILL.md`
- `/home/pascal/local-code/tributary/.cursor/skills/task-2-execute/SKILL.md`
- `/home/pascal/local-code/tributary/.cursor/skills/task-3-complete/SKILL.md`

A prompt that does not contain one of those three paths is not a call. Require the last line of the reply to be exactly one of:

| Status line | Meaning → your action |
| --- | --- |
| `PLANNED Tnn` | `/task-1-plan` finished → call `/task-2-execute` |
| `EXECUTED Tnn` | `/task-2-execute` finished → call `/task-3-complete` |
| `COMPLETED Tnn` | `/task-3-complete` finished (✅, pushed, still on that branch) → next task starts again at `/task-1-plan` |
| `REPLAN Tnn: <why>` | `/task-2-execute` rejected the plan → call `/task-1-plan` again with the reason |
| `BLOCKED Tnn: <why>` | gate failed → call `/task-1-plan` once more, then ask the human |
| `NEEDS_HUMAN Tnn: <question> \| <option A> \| <option B> …` | ask via `AskQuestion`, then call the **same** skill again with the answer |

An unparseable reply counts as `BLOCKED`.

## Procedure

### 0. Preconditions

Fail fast. Do not plan, branch, or execute until every item below passes.

- `planning/intents/Fnn.md` exists; else stop: run `/grill-me`.
- INDEX has rows for `Fnn`; else stop: run `/setup-tasks Fnn`.
- `git status`: dirty product files from an earlier run → ask the human.
- **Previous feature is merged into `main`.** If a lower feature id exists:
  1. Every INDEX row of that feature is `✅`. If not, stop and say to finish it with `/build-entire-feature` for that id.
  2. `git fetch origin main`.
  3. `gh pr list --base main --state open --json number,title,url` has no pull request whose title starts with that feature id. If one is open, stop and give the URL. Tell the human to merge it, then re-run. Do not start this feature.
  4. `gh pr list --base main --state merged --json number,title` has a pull request whose title starts with that feature id. If none is merged, stop with the same instruction.
  5. `git checkout main` and `git pull --ff-only origin main`.
- The first feature (no lower id) starts on `main`. If `origin/main` exists, fast-forward it. If `main` has no commits yet, stay on it.
- Tell the user, in one line, which tasks will run.

### 1. Loop — call the three skills, in this order, for every open task

For each `Fnn` INDEX row not `✅`, in order. Do not skip a skill because the
task looks small or already obvious.

1. Call `/task-1-plan` (`.cursor/skills/task-1-plan/SKILL.md`) unless that
   task's file already contains an execution plan and its Status is `Planned`.
   Wait for `PLANNED Tnn`.
2. Call `/task-2-execute` (`.cursor/skills/task-2-execute/SKILL.md`). Wait for
   `EXECUTED Tnn`.
3. Call `/task-3-complete` (`.cursor/skills/task-3-complete/SKILL.md`). Wait
   for `COMPLETED Tnn`.
4. Re-read INDEX (the complete skill may have edited later stubs). Confirm
   the task is `✅` and `git log` has its commits. Confirm `docs/`, `README.md`,
   and `FUTURE.md` match the facts that task changed. If a page still states
   the old command, flag, config key, route, status, exit code, or default,
   call `/task-3-complete` again. Tell the user one line:
   `Tnn ✅ — <n> commits — next Tmm`.

`REPLAN` goes back to step 1. `BLOCKED` goes back to step 1 once, then to the
human. `NEEDS_HUMAN` repeats the same step after the answer. Never answer a
`NEEDS_HUMAN` yourself.

### 2. Finish — push and open the pull request

When no `Fnn` row is open, the last `/task-3-complete` has already committed
and pushed. Confirm that, then open the pull request. Do not commit from this
skill.

1. `git status --porcelain` is empty. If it is not, call `/task-3-complete` (`.cursor/skills/task-3-complete/SKILL.md`) for the last task again and stop this step until that returns `COMPLETED`.
2. The feature sweep left only exempt `Fnn` hits: `rg -n '\bFnn\b' .cursor/rules/`.
3. `docs/`, `README.md`, and `FUTURE.md` state the code this feature shipped. The README describes that code. It does not name a feature id, a task, or a file under `planning/`. The Turboplan note is the exception. A page that still states an old command, flag, config key, route, status, exit code, or default means call `/task-3-complete` (`.cursor/skills/task-3-complete/SKILL.md`) again.
4. `git push -u origin HEAD` so the branch matches what will be reviewed.
5. Write `.private/learnings/Fnn.md` from the tip SHA just pushed. `.private/` is gitignored. Do not stage the file, do not commit it, and do not copy it into a tracked file. Do not read other files in `.private/` to write it. The note is how the operator studies this feature: industry names for the RAG concepts this feature's code actually applies, why the code does it that way, and the file and line numbers to read. Cite lines at that SHA. Start the file with the feature id, the feature name, and the SHA. Include a mermaid diagram for each flow this feature built. Skip a concept the code does not implement. A later feature writes its own file and does not rewrite this one.
6. `git status -sb`, `git diff`, and `git log --oneline origin/main..HEAD`. The tip branch contains every task branch of this feature. `git status --porcelain` is still empty, because the study note is ignored.
7. If `gh pr view --json url` finds an open pull request for this branch, use that URL. Otherwise create one:

```bash
gh pr create --base main --head "$(git branch --show-current)" --title "F01 Foundation and ingest." --body "$(cat <<'EOF'
## Summary
- <what this feature ships, from the intent outcome>

## Test plan
- [ ] `make verify` is green on this branch
- [ ] Manual test from the last task's close-out

EOF
)"
```

The title starts with the feature id and the feature name from INDEX, and it
is one sentence. `--base` is `main`. Give the user the pull request URL.
Do not merge it. The next feature does not start until the user merges this
pull request.

## Output

```
## Feature Fnn — built | paused
| Task | Result | Commits | Human decision |
| ---- | ------ | ------- | -------------- |
### Verify
- make verify green on <branch> at <sha>
### Feature sweep
- rules/README cleaned; exempt hits: …
### Pull request
- <url> into main | not opened — <why>
### Study note
- `.private/learnings/Fnn.md` at <sha> | not written — <why>
### Next
- Merge the pull request, then /build-entire-feature Fmm | human: <what is waiting>
```

## Common rationalizations

| Excuse | Required action |
| ------ | --------------- |
| "Faster if I implement the small task myself." | Call `/task-1-plan`, then `/task-2-execute`, then `/task-3-complete`. Each call's prompt contains that skill's file path. |
| "I know what those skills say, so I'll follow them here." | They run in a subagent that has read the file. This chat does not. |
| "It's autonomous, so I'll approve the auth step." | Irreversible steps always go to the human via `AskQuestion`. |
| "The plan is ambiguous; I'll ask the human." | Resolve it from the intent and record it. Ask only if it changes scope, cost or security. |
| "Verify is flaky; mark it done and move on." | `BLOCKED` → replan once → ask. Never ✅ on red. |
| "Run two independent tasks in parallel." | Sequential only; branches and S ids depend on order. |
| "Docs can be refreshed in a later feature." | The complete skill updates the page that states the old fact before the next task starts. |
| "The study note can wait until the next feature." | Write `.private/learnings/Fnn.md` from the pushed tip before the pull request. |

## Red flags

- A phase whose subagent prompt did not contain the skill file path
- Planning, editing product code, or committing from this chat
- A question to the human in plain text instead of `AskQuestion`
- A task marked ✅ without its commits in `git log`
- A subagent that skipped dialectic, the DoD or the sweep
- The orchestrator editing product code or committing
- Starting a feature while the previous feature's pull request is open or missing
- A finished feature with no pull request into `main`
- Pausing for a non-critical choice
- A completed task whose docs still state a fact that task made false
- A finished feature with no `.private/learnings/Fnn.md`, or that file committed or copied into a tracked path

## Under pressure

- "Just finish the feature tonight." → Same gates, same pauses. A paused run with a clear question is a correct result.
- "Skip completes and close them all at the end." → Each task closes before the next starts; later plans read its Learnings.

## Verification

- [ ] Every open `Fnn` task called `/task-1-plan`, then `/task-2-execute`, then `/task-3-complete`, each by a subagent whose prompt named that skill's `SKILL.md`
- [ ] Every pause was a critical decision, asked via `AskQuestion`
- [ ] All `Fnn` rows are `✅`, `make verify` is green
- [ ] Feature sweep left only exempt `Fnn` hits in rules
- [ ] Previous feature's pull request was merged before this feature started
- [ ] The working tree was clean, the branch was pushed, and a pull request into `main` was opened
- [ ] Docs, README, and `FUTURE.md` match the code this feature shipped
- [ ] `.private/learnings/Fnn.md` cites this feature's code by file and line at the pushed SHA, includes a diagram for each flow the feature built, and is not tracked
