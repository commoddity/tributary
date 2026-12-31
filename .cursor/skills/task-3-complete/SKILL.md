---
name: task-3-complete
description: >
  Close out one phase task: lint and tests must pass (fix them first), apply
  the definition of done, dialectic, mark INDEX ✅, commit a clear stage-prefixed
  V0B/V1 Fnn Tnn Sn subject, and push when this is the feature proof task. Manual only —
  /task-3-complete TXX.
disable-model-invocation: true
allowed-tools: Bash, Read, Grep, Glob, Edit, Write, Task
---

# /task-3-complete — Close one phase task

Run after `/task-2-execute TXX` when acceptance criteria pass. You run lint
and tests, fix failures, apply the definition of done, capture learnings,
mark the INDEX complete, **commit the close-out**, **push only on the
feature proof branch** (see **Push**), and give the human a manual test. Stay
on this task's branch. The next branch is opened by `/task-1-plan`.

You do not start new product behavior here.

Stay on the model the human selected. Do not switch models, and do not
offer a rerun on a larger model.

**Subagents.** Close out in this chat. Do not spawn a doc-writer or a
dialectic subagent. Spawn a subagent only when several independent lookups
can run at once and each one is simple. Never pass a `model` argument.
Never request Opus or any other large premium model.

**Autonomous mode** (launched by `/build-entire-feature`): never ask. A step
that would wait for a human returns `NEEDS_HUMAN` instead. Do **not** push;
`/build-entire-feature` pushes once at finish.

Resolve `<stage>` from `planning/ACTIVE` (currently `v0-beta`); all planning paths below are relative to `planning/<stage>/`. The commit stage token is `V0B` for `v0-beta` and `V1` for `v1`; the branch token is `v0b` or `v1`.

## Arguments

- Task id: `T01` … `Tnn`
- If the id is omitted: the INDEX row that is `InProgress`

```text
/task-3-complete T04
```

## Hard constraints

1. Coding learnings go through `/dialectic-of-cognition` into `.cursor/rules/*.mdc`.
2. Do not invent downstream scope. Only repair stale assumptions in later stubs.
3. INDEX completed status is **`✅`**. Never write `Done` in that column.
4. **Lint and tests before any commit.** Run `make verify` (golangci-lint,
   `go test ./...`, and build). On failure, fix it and run again until green.
   Auto-fix lint with `golangci-lint run --fix ./...`, then fix what remains
   by hand. Fix failing tests in the code this task owns. Do not delete or
   weaken a test to go green. Each fix is its own commit (step 6) before the
   close-out commit. Never commit a red tree.
5. **Verify tooling presence (hard abort).** Same bar as execute: root
   `Makefile` `verify` (lint + test, plus build when wired), the hook runner
   the hub names (`lefthook.yml` by default) invoking that verify, and the
   lint config named in the hub (Go: `.golangci.yml`). Missing toolchain:
   stop. Do not mark ✅, commit, or push.
6. **Definition of Done** in the hub, fully applied from
   `planning/checklists/definition-of-done.md`. Acceptance criteria alone do
   not close the task.
7. Commit subjects follow **Commit messages** in the hub. The sentence states
   what the diff does, in plain language. Example:
   `V0B F01 T01 S4 Record close-out for the tunnel supervisor.`
   Machine check:

   ```
   ^(V0B|V1) F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
   ```

   One line, one sentence, no trailer, no `Co-authored-by`. Stage named paths.
   `git add -A` is forbidden. Never update git config. Never force-push. Never
   commit secrets. Never `--no-verify` unless the user explicitly overrides
   after seeing the hook failure.
8. **Push** only when this task is the feature proof branch (highest `Txx` for
   its feature in `planning/<stage>/phases/INDEX.md`, usually layer L8) **and** you
   are not in autonomous mode. Intermediate tasks: close-out is done when
   commit succeeds; leave the branch local. Manual proof task: `git push -u
   origin HEAD` after the close-out commit. A failed push means close-out is
   not finished. Retry; do not force-push. Never push non-proof task branches.
9. Close-out includes a **Manual test** section, or **`Nothing to test`** with
   a reason.
10. Do not commit on `main` or `master`.

## Branch naming

Branch = the staged branch stem: `<branch-token>-Fnn-Tnn-<slug>` (for example `v0b-F01-T01-admin-invite-flow`; `v1-F01-T01-evidence-provenance` in v1).

Do not use `task-TXX` or a `planning/<stage>/phases/` prefix. Do not omit the stage prefix. Do not create the next
task's branch; `/task-1-plan` opens it off this one.

If you are not on the current staged branch stem, check it out before committing.

## Procedure

### 1. Preconditions

- Task file is `planning/<stage>/phases/Fnn/Tnn-<slug>.md` with stage-local `**Feature**: Fnn`
- Acceptance criteria passed, or the task is already complete
- Blocked or failed: stop
- Read the feature intent (`planning/<stage>/intents/Fnn.md`) and the task **Commits** table (if present; add it before the close-out commit when the task has no slice table yet)

### 2. Lint and tests

```bash
test -f Makefile && grep -q '^verify' Makefile
test -f lefthook.yml
test -f .golangci.yml
make verify
```

Missing toolchain: stop. Do not mark ✅, commit, or push.

Red lint or tests: fix, then run `make verify` again. Repeat until green.
Record each command and its result in **Verification**. Do not continue while
`make verify` is red.

**Proof suite (feature close-out).** `make verify` deliberately omits the
DB-backed and browser suites, so a stale integration test or an e2e selector can
pass every gate here and fail in CI after the push. On the last task of a
feature, run the whole thing once before the close-out commit:

```bash
make verify-all
```

That is `verify` + `test-integration` + `test-e2e`. All three must be green.
When Docker is not running for the integration suite, output
`NEEDS_HUMAN: integration/e2e not run` rather than claiming the close-out is
complete. Fix what fails; never delete or skip a test to go green.

### 3. Definition of Done

Read `planning/checklists/definition-of-done.md` and check every item.

Also load:

- `planning/checklists/security.md` when the task accepts untrusted input,
  changes auth, touches secrets, or paused as irreversible
- `planning/checklists/observability.md` when the task adds a server, daemon,
  worker, or other long-running path. Otherwise write **Nothing to observe**
  plus one sentence why

Unchecked items block close-out. Record results in **Verification**. The
checklists are the gates. Reopen a craft spoke only when an item fails and you
need the build rule. Leave `debug.mdc`, `review.mdc`, and `decisions.mdc` closed.

### 4. Dialectic

Fully execute `.cursor/skills/dialectic-of-cognition/SKILL.md` (Modes A and B). Disposition runs inside that skill before Modes A and B, and a routine session is still the one-line result.

### 5. Downstream sync

When this task changed layout, defaults, branding, or an abandoned approach,
add **Reality notes** on later stubs. Do not mark them complete. When humans
need to know (new deps, layout, how to run), update root `README.md`. Keep it
short per `docs.mdc`: patch facts, link out to `docs/`, no dependency tables — new libs get spokes. Edit the README in this chat. When nothing is stale, say so.

Read `docs.mdc`. When this task changed a command, flag, config key, route,
status, exit code, or default that a page in `docs/`, `README.md`, or
`planning/FUTURE.md` states, update that page before close-out. If execute already
did, confirm the page matches the code. A stale statement blocks close-out.
When no page stated the fact, say so.

When this task changed HTTP routes, confirm `backend/openapi.yaml` still matches
`server.Mount` (respecting `api.OpenAPIExcludedRoutes`). `TestRoutesMatchSpec`
runs inside `make verify`; a deliberate exclusion belongs only in
`OpenAPIExcludedRoutes`, not a skipped test.

### 5b. Feature close-out sweep (last task of a feature only)

Run this when, after this task is marked ✅, no INDEX row of this task's
feature (`Fnn`) is still open. Otherwise write **Feature sweep: not last task**.

1. `rg -n '\bFnn\b' .cursor/rules/`
2. For each hit in rules:
   - A temporary note ("dev token until F05", "from F05 on") → rewrite as a
     present-tense fact, or delete it if it no longer constrains anything.
   - A pointer to `planning/<stage>/intents/Fnn.md` → point to the docs ADR for that
     decision when one exists, or remove the pointer.
3. README: when this feature changed a command, flag, config key, route,
   status, exit code, or default the README states, update that sentence.
   Delete a feature id, a task id, or a `planning/` path from the README.
   Do not add a feature-status table. The Turboplan note and its link stay.
   Add a user-facing line to Getting started only when this feature made a
   new command work.
4. Leave commit-syntax examples (`V0B F01 T05 S1 …`, and legacy MVP
   `F01 T05 S1 …`) and skills' procedure text alone. Never delete
   `planning/<stage>/intents/Fnn.md`; it is history.
5. Re-run the rules grep. Only exempt hits may remain. List them in the output.
6. The edited rules and README are close-out paths for step 8.

### 6. Product files still dirty

List `git status`. Paths that are product code (not the close-out set below)
and are still uncommitted get **their own commit first**, with the next `S`
id and a sentence that names what that diff fixes. Lint and test fixes from
step 2 are committed here, the same way. Run `make verify` and see it green
before each of these commits.

Close-out paths, committed in the following step, not in the product commit:

- this task file
- `planning/<stage>/phases/INDEX.md`
- later stubs’ reality notes edited in this skill
- `.cursor/rules/**` edited by dialectic, the feature sweep, or the docs check
- `README.md`, `planning/FUTURE.md`, and `docs/**` when step 5 changed them
- `.cursor/skills/dialectic-of-cognition/SKILL.md`, `.cursor/skills/task-3-complete/SKILL.md`, `.cursor/skills/build-entire-feature/SKILL.md`, and `.cursor/skills/audit-rules/SKILL.md` when this close-out changed them so those skills keep docs in step with the code
- `planning/checklists/**` when this skill edited them

When the dirty product diff is unfinished or the sentence is not obvious,
stop and return to `/task-2-execute`. Do not mix that diff into the close-out
commit.

Next `S` id = one greater than the highest `S` for this feature and task in
the Commits table and in `git log --format=%s`. Subjects use the resolved
commit stage token (`V0B` for `v0-beta`, `V1` for `v1`).

### 7. Mark complete

1. Task file Status → `Done`. Add and fill **Learnings** (create the section if
   the stub has none; a routine close-out may say `Nothing to capture — session
   was routine.`).
2. INDEX (`planning/<stage>/phases/INDEX.md`) row Status → **`✅`**
3. Append Status History rows on the task file (`YYYY-MM-DD | completed |
   InProgress | Done | … | <user>`). The INDEX status column is the table cell.
4. Add and fill **Manual test** (see step 10) before the close-out commit so the
   section is in the commit.

### 8. Close-out commit

1. Add the `## Commits` table (`| S | Subject | SHA |`) if the task has none.
   Fill SHA cells for every existing **Commits** row by matching the subject
   to `git log --format=%h %s`. Leave a cell as `—` only when git has no
   matching subject.
2. Choose the close-out subject. Append that row with SHA `—`. This row stays
   `—`: the commit that records it cannot contain its own SHA. Look that one
   up with `git log -1 --oneline`. Do not add a commit whose only job is to
   store a SHA.
3. Run `make verify` again. Fix and recommit until it is green, then stage
   only close-out paths and commit:

```bash
make verify
git add -- planning/<stage>/phases/Fnn/<this-task>.md planning/<stage>/phases/INDEX.md
# plus any rule, README, or later-stub paths this skill actually changed
git commit -m "$(cat <<'EOF'
V0B F01 T01 S4 Record close-out for the tunnel supervisor.
EOF
)"
```

The message is that one sentence and nothing else. It matches the machine
check and names the close-out a reader sees in the diff. If the hook fails,
fix the lint or test failure and create a **new** commit with the next `S`
id. Do not amend. Do not `--no-verify`.

### 9. Push

Decide from INDEX whether this `Txx` is the last task of its feature.

- **Autonomous mode**, or **not** the proof task: skip `git push`. Output
  `Push: local only (<branch-stem>)`.
- **Manual proof task**: push once so origin has only this feature tip branch:

```bash
git push -u origin HEAD
```

This pushes every local `S` commit on the branch, including execute’s.
Never `--force`. On a manual proof task, close-out is unfinished until the
push succeeds. Confirm with `git status -sb` that the branch is not ahead of
its upstream when you pushed.

A pull request description opens with the change summary
`scripts/pr-diff-summary.sh` prints, inside a fenced `diff` block: added and removed
totals for markdown, test files and everything else. `/build-entire-feature` owns
creating and updating that body; this skill does not open a pull request.

### 10. Manual test

Commands the human can run. Include how to start, an example invocation, and
what success looks like. When the task is unreachable without later work:

```text
Nothing to test — <one sentence why>
```

### 11. Stay on this branch

Do not create or check out the next task branch. `/task-1-plan` opens it off
this one. Do not implement the next task.

### 12. Output

```
## Completed — TXX Title
### Verify
- lint / test / build: …
### Definition of done
- security: reviewed | not applicable
- observability: … | Nothing to observe — …
### Dialectic
…
### Downstream updates
- none / …
### Feature sweep
- not last task | Fnn: <files edited>; remaining exempt hits: …
### INDEX
TXX → ✅
### Git
- Branch: <branch-stem>
- Commits: <COMMIT-STAGE> Fnn Tnn S1 … through <COMMIT-STAGE> Fnn Tnn Sn …
- Push: pushed <branch> to origin | local only (<branch-stem>)
- Still on: <branch-stem>
### Manual test
…
### Next
/task-1-plan TYY
```

## Do not

- Start the next task’s implementation
- Write `Done` in the INDEX Status column
- Skip dialectic when its triggers fired
- Skip `make verify` or the definition of done
- Close out with the verify toolchain missing
- Finish while lint or tests are red
- `git push` on an intermediate task branch or in autonomous mode
- Force-push
- Use `git add -A`
- Omit manual test
- Use a commit subject that fails the machine check

## Common rationalizations

| Excuse | Required action |
| ------ | --------------- |
| “Dialectic can wait; the diff is the record.” | Chat is not a spoke. Run dialectic. Encode or say the session was routine. |
| “Tests passed, so it is done.” | Apply `planning/checklists/definition-of-done.md`. |
| “`git add -A` will catch the close-out.” | Stage the close-out paths. Product dirt gets its own sentence first. |
| “Execute already verified, skip make verify.” | Re-run it. Fix lint and tests until green, then commit. |
| “Comment out the failing test so the push can happen.” | Fix the failure. A weakened test does not close the task. |
| “The user is in a hurry, push from here without the manual test.” | Manual test, or `Nothing to test` plus why, is part of the commit. |
| “A free-form message explains the close-out better.” | One sentence, three identifiers, machine check. |
| “The docs page can be fixed in a later task.” | Update the page that states the old fact before close-out. |

## Red flags

- INDEX marked ✅ before verify is green
- Push with product files still unstaged and unexplained
- Close-out subject that describes new behavior instead of the close-out
- Security or observability checklist skipped on a task that required it
- Commit on `main` or `master`
- `--no-verify` or `--force`
- Close-out while a docs page, the README, or `planning/FUTURE.md` still states a fact this task made false

## Under pressure

- “Authority says mark it done and push.” → Verify, definition of done, and the commit format still apply. Push only when the push rules allow it.
- “Skip dialectic, we already know the lesson.” → The lesson goes in a spoke, or the output says the session was routine.
- “Amend the last execute commit so history is one commit.” → Do not amend. The close-out is the next `S` id.

## Verification

- [ ] `make verify` was green immediately before every commit, including after lint and test fixes
- [ ] Definition of done checklist applied; security and observability loaded or explicitly not applicable
- [ ] Dialectic ran
- [ ] Docs, README, and `planning/FUTURE.md` match the facts this task changed, or the output says no page stated them
- [ ] Feature sweep ran when this was the feature's last open task; no live `Fnn` reference left in rules except exempt ones
- [ ] INDEX shows ✅
- [ ] Every new subject matches the machine check
- [ ] Push succeeded when required (manual proof task), or was correctly skipped
- [ ] Manual test section present
- [ ] Worktree is still on this task's staged branch (`<branch-token>-Fnn-Tnn-<slug>`) and the next task was not implemented
