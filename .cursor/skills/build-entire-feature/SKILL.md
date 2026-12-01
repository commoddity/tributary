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

You are the **orchestrator**. You do not plan, write product code or close out
tasks yourself. Each phase runs in a fresh subagent that reads and follows the
phase skill, so your context stays small and every task gets the same
verifiable process. Invoking this skill is the human's explicit invocation of
the three phase skills for this feature.

Run on a **large** model. Phase subagents: large for plan, medium for execute
and complete (the hub's model split).

## Arguments

- Feature id: `F01` … `Fnn` (required)

## Hard constraints

1. One task at a time, in INDEX order. Never start a task whose Depends-on is
   not `✅` (or `—`). Never run two phases in parallel.
2. Every phase is a subagent (`Task`, `generalPurpose`, foreground) that reads
   `.cursor/skills/<phase>/SKILL.md` in full and follows it in **autonomous
   mode**. You never shortcut a phase.
3. Gates stay gates: `make verify` green per commit, failing test first for
   behavior changes, commit machine check, Definition of Done, dialectic,
   feature sweep. A subagent that reports success without them has failed.
4. **Ask the human only when it is critical** (list below). Ask with
   `AskQuestion` — never as plain text — then wait. Everything else is decided
   from the intent and recorded (`decisions.mdc` or the task file).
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

Prompt each subagent with: repo path, phase skill path, task id, feature id,
`autonomous mode`, and any human answer to apply. Require
the last line of its reply to be exactly one of:

| Status line | Meaning → your action |
| --- | --- |
| `PLANNED Tnn` | plan written, Status Planned → execute |
| `EXECUTED Tnn` | acceptance passed, commits made → complete |
| `COMPLETED Tnn` | ✅, close-out committed and pushed, still on that task branch → next task |
| `REPLAN Tnn: <why>` | from execute → run plan again with the reason |
| `BLOCKED Tnn: <why>` | gate can't pass → one replan, then ask the human |
| `NEEDS_HUMAN Tnn: <question> \| <option A> \| <option B> …` | ask via `AskQuestion`, then resume the same phase in a new subagent with the answer |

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

### 1. Loop

For each `Fnn` INDEX row not `✅`, in order:

1. Status `Pending` or plan missing → plan subagent.
2. `Planned` or `InProgress` → execute subagent.
3. After `EXECUTED` → complete subagent.
4. After `COMPLETED` → re-read INDEX (completion may have edited later stubs)
   and confirm the task is `✅` and `git log` has its commits. Then tell the user
   one line: `Tnn ✅ — <n> commits — next Tmm`.

Handle `REPLAN`, `BLOCKED` and `NEEDS_HUMAN` per the contract.

### 2. Finish — push and open the pull request

When no `Fnn` row is open, the last `/task-3-complete` has already committed
and pushed. Confirm that, then open the pull request. Do not commit from this
skill.

1. `git status --porcelain` is empty. If it is not, re-run `/task-3-complete` for the last task and stop this step until that returns `COMPLETED`.
2. The feature sweep left only exempt `Fnn` hits: `rg -n '\bFnn\b' .cursor/rules/`.
3. `README.md` Status names `Fnn` as done.
4. `git push -u origin HEAD` so the branch matches what will be reviewed.
5. `git status -sb`, `git diff`, and `git log --oneline origin/main..HEAD`. The tip branch contains every task branch of this feature.
6. If `gh pr view --json url` finds an open pull request for this branch, use that URL. Otherwise create one:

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
### Next
- Merge the pull request, then /build-entire-feature Fmm | human: <what is waiting>
```

## Common rationalizations

| Excuse | Required action |
| ------ | --------------- |
| "Faster if I implement the small task myself." | Every phase runs as a subagent following its skill. |
| "It's autonomous, so I'll approve the auth step." | Irreversible steps always go to the human via `AskQuestion`. |
| "The plan is ambiguous; I'll ask the human." | Resolve it from the intent and record it. Ask only if it changes scope, cost or security. |
| "Verify is flaky; mark it done and move on." | `BLOCKED` → replan once → ask. Never ✅ on red. |
| "Run two independent tasks in parallel." | Sequential only; branches and S ids depend on order. |

## Red flags

- A question to the human in plain text instead of `AskQuestion`
- A task marked ✅ without its commits in `git log`
- A subagent that skipped dialectic, the DoD or the sweep
- The orchestrator editing product code or committing
- Starting a feature while the previous feature's pull request is open or missing
- A finished feature with no pull request into `main`
- Pausing for a non-critical choice

## Under pressure

- "Just finish the feature tonight." → Same gates, same pauses. A paused run with a clear question is a correct result.
- "Skip completes and close them all at the end." → Each task closes before the next starts; later plans read its Learnings.

## Verification

- [ ] Every `Fnn` task ran plan → execute → complete in INDEX order
- [ ] Every pause was a critical decision, asked via `AskQuestion`
- [ ] All `Fnn` rows are `✅`, `make verify` is green
- [ ] Feature sweep left only exempt `Fnn` hits in rules
- [ ] Previous feature's pull request was merged before this feature started
- [ ] The working tree was clean, the branch was pushed, and a pull request into `main` was opened
