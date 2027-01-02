---
name: build-entire-feature
description: >
  Build every open task of one feature end to end, with no human in the loop:
  for each task in INDEX order run /task-1-plan → /task-2-execute →
  /task-3-complete in this chat. Pauses only for decisions that critically
  need a human, asked via the question UI. When the feature is done, push once
  on the proof branch and open a pull request into main. Manual only —
  /build-entire-feature Fnn.
disable-model-invocation: true
allowed-tools: Bash, Read, Grep, Glob, Edit, Write, Task, AskQuestion
---

# /build-entire-feature — Plan, execute and close every task of a feature

You are the **orchestrator in this chat**. For every task, in order, you
**follow** these three skills and no others. Naming them is not enough. At
the start of each phase, read that skill's file in full and follow it here.
Do not hand the phase to a subagent. These skills set
`disable-model-invocation: true`, so they do not start themselves when their
names appear. You start them by reading the file.

| Order | Skill | File to read before the phase |
| --- | --- | --- |
| 1 | `/task-1-plan` | `.cursor/skills/task-1-plan/SKILL.md` |
| 2 | `/task-2-execute` | `.cursor/skills/task-2-execute/SKILL.md` |
| 3 | `/task-3-complete` | `.cursor/skills/task-3-complete/SKILL.md` |

Do not start 2 until this chat has finished 1 (`PLANNED`). Do not start 3
until 2 is `EXECUTED`. Do not start the next task until 3 is `COMPLETED`.
Invoking this skill is the human's explicit invocation of those three skills
for this feature.

Stay on the model the human selected for this chat. Do not switch models.
Do not spawn a subagent on a larger, slower, or more expensive model.

**Subagents.** Default is this chat, one step after another. Spawn a
subagent only when several independent lookups can run at once and each one
is simple (search a directory, fetch a doc). Never pass a `model` argument.
Never request Opus or any other large premium model. A phase of this skill
is not one of those lookups.

Resolve `<stage>` from `planning/ACTIVE` (currently `v0-beta`); all planning paths below are relative to `planning/<stage>/`. The commit stage token (`<COMMIT-STAGE>`) is `V0B` for `v0-beta` and `V1` for `v1`; the branch token is `v0b` or `v1`. Feature and task ids are stage-local; branch names carry the stage token so they cannot collide across stages. Never write into `planning/completed/`.

## Arguments

- Feature id: `F01` … `Fnn` (required)

## Hard constraints

1. One task at a time, in INDEX order. Never start a task whose Depends-on is
   not `✅` (or `—`). Never run two phases in parallel.
2. Every phase runs in this chat. Before it starts, read the absolute skill
   path from the table above. The phase is that task id, that feature id, in
   `autonomous mode`. Follow the file. Do not invent a shorter procedure.
   The finish sequence below is the only work outside those three skills,
   and its claim check also runs in this chat.
3. Gates stay gates: `make verify` green per commit, `make verify-all` green
   once before the feature's pull request, failing test first for
   behavior changes, commit machine check, Definition of Done, dialectic,
   feature sweep. A phase that claims success without them has failed.
4. **Ask the human only when it is critical** (list below). Ask with
   `AskQuestion` — never as plain text — then wait. Everything else is decided
   from the intent and recorded in the task plan. Do not append to `decisions.mdc`.
5. Never waive an irreversible pause, a cost cap, or the other-projects rail
   because the run is "autonomous".
6. Do not `git push` during the task loop. Only the finish sequence pushes
   the proof branch to `origin` (one feature tip branch on GitHub, not every
   `Txx`).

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

## Phase contract

Before a phase, read its skill file. The only legal paths are:

- `.cursor/skills/task-1-plan/SKILL.md`
- `.cursor/skills/task-2-execute/SKILL.md`
- `.cursor/skills/task-3-complete/SKILL.md`

A phase that did not start by reading one of those three files is not that
skill. When the phase ends, record exactly one status, then act on it:

| Status | Meaning → your action |
| --- | --- |
| `PLANNED Tnn` | `/task-1-plan` finished → read and follow `/task-2-execute` |
| `EXECUTED Tnn` | `/task-2-execute` finished → read and follow `/task-3-complete` |
| `COMPLETED Tnn` | `/task-3-complete` finished (✅, local commits, still on that branch) → next task starts again at `/task-1-plan` |
| `REPLAN Tnn: <why>` | `/task-2-execute` rejected the plan → read and follow `/task-1-plan` again with the reason |
| `BLOCKED Tnn: <why>` | gate failed → read and follow `/task-1-plan` once more, then ask the human |
| `NEEDS_HUMAN Tnn: <question> \| <option A> \| <option B> …` | ask via `AskQuestion`, then repeat the **same** skill with the answer |

An unparseable ending counts as `BLOCKED`. Tell the user the status in one line. Do not stop the feature between phases unless the status says to pause.

## Procedure

### 0. Preconditions

Fail fast. Do not plan, branch, or execute until every item below passes.

- `planning/<stage>/intents/Fnn.md` exists and is `Status: Confirmed`; else stop: run `/grill-me`.
- INDEX (`planning/<stage>/phases/INDEX.md`) has rows for `Fnn`; else stop: run `/setup-tasks Fnn`.
- Every stub of `Fnn` is `planning/<stage>/phases/Fnn/Tnn-<slug>.md` with stage-local `**Feature**: Fnn` and no `awaiting stage numbering` placeholder; else stop: run `/setup-tasks Fnn`.
- `git status`: dirty product files from an earlier run → ask the human.
- **Previous feature is merged into `main`.** If a lower feature id exists:
  1. Every INDEX row of that feature is `✅`. If not, stop and say to finish it with `/build-entire-feature` for that id.
  2. `git fetch origin main`.
  3. `gh pr list --base main --state open --json number,title,url` has no pull request for this feature (`<branch-token>-<feature id>` in the branch stem). If one is open, stop and give the URL. Tell the human to merge it, then re-run. Do not start this feature.
  4. `gh pr list --base main --state merged --json number,title` has a pull request for that feature. If none is merged, stop with the same instruction.
  5. `git checkout main` and `git pull --ff-only origin main`.
- The first feature (no lower id) starts on `main`. If `origin/main` exists, fast-forward it. If `main` has no commits yet, stay on it.
- Tell the user, in one line, which tasks will run.

### 1. Loop — call the three skills, in this order, for every open task

For each `Fnn` INDEX row not `✅`, in order. Do not skip a skill because the
task looks small or already obvious.

1. Read and follow `/task-1-plan` (`.cursor/skills/task-1-plan/SKILL.md`) unless
   that task's file already contains an execution plan and its Status is
   `Planned`. Finish at `PLANNED Tnn`.
2. Read and follow `/task-2-execute` (`.cursor/skills/task-2-execute/SKILL.md`).
   Finish at `EXECUTED Tnn`.
3. Read and follow `/task-3-complete` (`.cursor/skills/task-3-complete/SKILL.md`).
   Finish at `COMPLETED Tnn`.
4. Re-read INDEX (the complete skill may have edited later stubs). Confirm
   the task is `✅` and `git log` has its commits. Confirm `docs/`, `README.md`,
   and `planning/FUTURE.md` match the facts that task changed. If a page still states
   the old command, flag, config key, route, status, exit code, or default,
   read and follow `/task-3-complete` again. Tell the user one line:
   `Tnn ✅ — <n> commits — next Tmm`.

`REPLAN` goes back to step 1. `BLOCKED` goes back to step 1 once, then to the
human. `NEEDS_HUMAN` repeats the same step after the answer. Never answer a
`NEEDS_HUMAN` yourself.

### 2. Finish — push and open the pull request

When no `Fnn` row is open, every task has local commits on the proof tip
branch but nothing was pushed during the task loop. Confirm that, then run the
finish sequence. Slice commits happen inside the task skills. The finish sequence commits the study note, the claim check commits any tests it adds, and
an audit fix is its own commit. The first `git push` for this feature is step 8, after `make verify-all` is green.

1. `git status --porcelain` is empty. If it is not, read and follow `/task-3-complete` (`.cursor/skills/task-3-complete/SKILL.md`) for the last task again and stop this step until that returns `COMPLETED`.
2. The feature sweep left only exempt `Fnn` hits: `rg -n '\bFnn\b' .cursor/rules/`.
3. `docs/`, `README.md`, and `planning/FUTURE.md` state the code this feature shipped. The README describes that code. It does not name a feature id, a task, or a file under `planning/`. The Turboplan note and the repository tree after License are the exceptions. Keep README terse per `docs.mdc`: quick start + links, not dependency tables. A page that still states an old command, flag, config key, route, status, exit code, or default means read and follow `/task-3-complete` (`.cursor/skills/task-3-complete/SKILL.md`) again. If the feature changed HTTP routes, `backend/openapi.yaml` must still match `server.Mount` (see `api.OpenAPIExcludedRoutes` and `TestRoutesMatchSpec`).
4. Write `planning/<stage>/learnings/Fnn.md` (create `planning/<stage>/learnings/` if absent) from the current `HEAD`. Do not read `.private/` to write it. If an older copy exists at `.private/learnings/Fnn.md`, delete that copy after the tracked file is written. Do not copy any other file out of `.private/`. The note is how a reader studies this feature: industry names for the RAG concepts this feature's code actually applies, why the code does it that way, and the file and line numbers to read. Cite lines at that SHA. Start the file with the feature id, the feature name, and the SHA. Include a mermaid diagram for each flow this feature built. Skip a concept the code does not implement. Include a **Glossary** section near the top, immediately after the opening summary paragraph and before the first deep technical section. Format it as a markdown table with columns `Term`, `Definition`, and `Learn more`. One row per RAG or retrieval term the feature uses. Definitions are one short sentence tied to what this repo’s code does. **Learn more** is a single intro-level link (official docs, specification, or a stable overview article). No paywalled links. End the file with a **Manual testing** section: numbered steps a human can run on this project's local stack (Compose, migrate, dev token, sample corpus where relevant). Each step is a copy-paste shell command or a short sequence (`curl`, `go -C backend run ./cmd/tributary serve`, MCP initialize, and so on). After each step, say what success looks like (HTTP status, JSON field, log line, visible UI). No paid API keys unless the step is explicitly optional and labeled optional. Do not reference feature or task ids in the commands. A later feature writes its own file and does not rewrite this one. Commit only that file. Subject: the next `V0B Fnn Tnn Sn` sentence, where `Tnn` is this feature's last task.
5. Run the claim check in this chat. Follow the claim-check prompt below, with the ids filled in. Do not spawn a subagent for it. Write a missing test before changing product code, and change product code only when a test fails because the code does not do what the note says. Commit each test slice. If the result is `BLOCKED`, stop and give the user the reason. Do not start the audit with a dirty tree.
6. Run `/audit-rules` (`.cursor/skills/audit-rules/SKILL.md`) in this chat. It does not edit files. `PENDING_SCAFFOLD` is expected and stays. Any `BROKEN`, `STALE`, `MISSING`, `CONTRADICTION`, or `GAP` is fixed in a follow-up commit on this branch, then the audit is run again until only `PENDING_SCAFFOLD` remains.
7. Run `make verify-all` in this chat and see it green. It is `verify` plus `test-integration` plus `test-e2e`, which is the database and browser work CI runs and `make verify` does not. Do not push and do not open the pull request while it is red. Fix the failure and run it again. When Docker is not running, stop with `NEEDS_HUMAN: integration/e2e not run` rather than opening the pull request.
8. `git push -u origin HEAD` so the branch matches what will be reviewed.
9. `git status -sb`, `git diff`, and `git log --oneline origin/main..HEAD`. The tip branch contains every task branch of this feature. `git status --porcelain` is empty.
10. If `gh pr view --json url` finds an open pull request for this branch, use that URL. Otherwise create one:

The body opens with a fenced `diff` block holding the change totals by category, so
a reviewer sees the shape of the pull request before its prose. `scripts/pr-diff-summary.sh`
prints it; paste its output inside the fence.

```bash
TITLE="feat(<branch-token>-<feature id>): <lowercase feature name without a trailing period>"
sh scripts/lint-pr-title.sh --title "$TITLE"
DIFF_SUMMARY="$(scripts/pr-diff-summary.sh --base origin/main)"
gh pr create --base main --head "$(git branch --show-current)" --title "$TITLE" --body "$(cat <<EOF
\`\`\`diff
$DIFF_SUMMARY
\`\`\`

## Summary
- <what this feature ships, from the intent outcome>

## Test plan
- [x] `make verify-all` was green in this chat immediately before the push (integration and e2e, which CI runs and `verify` does not)
- [ ] Manual test from the last task's close-out

EOF
)"
```

The three categories are fixed: **functional** is every path that is not
Markdown or a test, **test** is every `*_test.go`, `*.test.*`, `*.spec.*`,
`testdata/` and `tests/` path, and **markdown** is every `*.md`/`*.mdx` path.
The summary prints them in that order, so functional code leads. A rename contributes nothing, because its content did
not change. `percent` is each category's share of all changed lines (added plus
removed), so a reviewer sees at a glance whether the branch is mostly code, mostly
tests, or mostly prose. An open pull request for this branch gets the same header rewritten with
`gh pr edit --body`, so the summary never goes stale.

The title is a Conventional Commits title the `pr-title` CI job accepts:
`<type>(<branch-token>-<feature id>): <lowercase subject with no trailing period>`
(`feat` for a feature; `<branch-token>` is `v0b` or `v1`). The
`lint-pr-title.sh --title` call must pass before `gh pr create`; the shell guard
also refuses an invalid or missing `--title`. `--base` is `main`. Give the user the pull request URL.
Do not merge it. The next feature does not start until the user merges this
pull request.

### Claim-check prompt

```text
Repo: current checkout root
You start blank. Read planning/<stage>/learnings/Fnn.md and no earlier chat.
For every claim that the code behaves a certain way, find a unit test or an
integration test that fails if the claim is false. Use judgement: a database,
index, or round-trip claim needs an integration test; a pure function needs a
unit test. Interview advice, "this feature does not do X yet", the **Glossary**, and the
**Manual testing** section need no test.
Where a claim has no test, write the test first, using hardcoded or mock data
for a unit test and the real sample files for an integration test. Run it.
Change product code only if the test fails because the code is wrong, not
because the test guessed wrong. Do not edit the learnings file. Do not commit
secrets or .private/. Commit each green slice with the next <COMMIT-STAGE> Fnn Tnn Sn
subject (the token for the active stage). Stage named paths only. Your last lines are: CLAIMS OK, or BLOCKED
and the claim that has no test.
```

## Output

```
## Feature Fnn — built | paused
| Task | Result | Commits | Human decision |
| ---- | ------ | ------- | -------------- |
### Verify
- make verify green on <branch> (`<branch-token>-Fnn-Tnn-<slug>`) at <sha>
### Feature sweep
- rules/README cleaned; exempt hits: …
### Pull request
- <url> into main | not opened — <why>
### Study note
- `planning/<stage>/learnings/Fnn.md` at <sha> | not written — <why>
### Claim check
- CLAIMS OK | BLOCKED — <claim>
### Audit
- only PENDING_SCAFFOLD | findings still open — <which>
### Next
- Merge the pull request, then /build-entire-feature Fmm | human: <what is waiting>
```

## Common rationalizations

| Excuse | Required action |
| ------ | --------------- |
| "Faster if I skip a phase." | Read `/task-1-plan`, then `/task-2-execute`, then `/task-3-complete`, each file in full, in this chat. |
| "Hand each phase to a subagent so the context stays small." | Read the skill file and do the phase here. A subagent is only for several simple lookups at once, and it does not get a model override. |
| "It's autonomous, so I'll approve the auth step." | Irreversible steps always go to the human via `AskQuestion`. |
| "The plan is ambiguous; I'll ask the human." | Resolve it from the intent and record it. Ask only if it changes scope, cost or security. |
| "Verify is flaky; mark it done and move on." | `BLOCKED` → replan once → ask. Never ✅ on red. |
| "`make verify` passed, so the pull request can open." | Run `make verify-all` and see it green before the push. Do not open the pull request while it is red. |
| "Run two independent tasks in parallel." | Sequential only; branches and S ids depend on order. |
| "Docs can be refreshed in a later feature." | The complete skill updates the page that states the old fact before the next task starts. |
| "The study note can wait until the next feature." | Write `planning/<stage>/learnings/Fnn.md`, commit it, then run the claim check and the audit before the pull request. |

## Red flags

- A phase that started without reading that skill's `SKILL.md`
- A subagent launched to plan, implement, close out, review, or claim-check
- A subagent launched with a model argument, or on a large premium model
- Planning or editing product code during the task loop outside the skill you are following, or committing anything except the study note and an audit fix
- A question to the human in plain text instead of `AskQuestion`
- A task marked ✅ without its commits in `git log`
- A phase that skipped dialectic, the DoD or the sweep
- Starting a feature while the previous feature's pull request is open or missing
- A finished feature with no pull request into `main`
- A pull request opened, or the proof branch pushed, without a green `make verify-all` in this chat
- Pausing for a non-critical choice
- A completed task whose docs still state a fact that task made false
- A finished feature with no committed `planning/<stage>/learnings/Fnn.md`, or with that note left only under `.private/`
- A claim check that changed product code without a failing test
- An audit that still reports `BROKEN`, `STALE`, `MISSING`, `CONTRADICTION`, or `GAP`

## Under pressure

- "Just finish the feature tonight." → Same gates, same pauses. A paused run with a clear question is a correct result.
- "Skip completes and close them all at the end." → Each task closes before the next starts; later plans read its Learnings.

## Verification

- [ ] Every open `Fnn` task followed `/task-1-plan`, then `/task-2-execute`, then `/task-3-complete` in this chat, after reading that skill's `SKILL.md`
- [ ] Every pause was a critical decision, asked via `AskQuestion`
- [ ] All `Fnn` rows are `✅`, `make verify` is green, and `make verify-all` was green immediately before the push and the pull request
- [ ] Feature sweep left only exempt `Fnn` hits in rules
- [ ] Previous feature's pull request was merged before this feature started
- [ ] No file under `planning/completed/` was modified
- [ ] The working tree was clean, the branch was pushed, and a pull request into `main` was opened
- [ ] Docs, README, and `planning/FUTURE.md` match the code this feature shipped
- [ ] `planning/<stage>/learnings/Fnn.md` is committed, cites this feature's code by file and line, includes a diagram for each flow the feature built, a **Glossary** with learn-more links near the top, and ends with copy-paste **Manual testing** steps
- [ ] Commit subjects and branch stems carry the stage token (`V0B`/`v0b` or `V1`/`v1`), and the PR title passes `scripts/lint-pr-title.sh`
- [ ] The claim check in this chat reported `CLAIMS OK`
- [ ] `/audit-rules` reports nothing except `PENDING_SCAFFOLD`
