---
name: task-2-execute
description: >
  Execute one Planned phase task from planning/<stage>/phases/. Behavior changes start
  from a failing test. Commit each slice locally as V0B Fnn Tnn Sn with one
  sentence. Do not push. Manual only — /task-2-execute TXX.
disable-model-invocation: true
allowed-tools: Bash, Read, Grep, Glob, Edit, Write, Task
---

# /task-2-execute — Execute one atomic phase task

You implement **exactly one** task from `planning/<stage>/phases/`. Stop when the
acceptance criteria pass, or the task is blocked. Closing the task is
`/task-3-complete`.

Follow the plan on the model the human selected. Do not switch models. When
the plan is too vague to proceed, **stop** and send it back to
`/task-1-plan`. Do not invent a design. Ignore any older plan line that
recommends a large or premium model.

**Subagents.** Implement in this chat, one slice after another. Do not spawn
a reviewer, a test-runner, an implementer, or a refactorer. Spawn a subagent
only when several independent lookups can run at once and each one is simple.
Never pass a `model` argument. Never request Opus or any other large premium
model.

Resolve `<stage>` from `planning/ACTIVE` (currently `v0-beta`); all planning paths below are relative to `planning/<stage>/`. The commit stage token is `V0B` for `v0-beta` and `V1` for `v1`; the branch token is `v0b` or `v1`.

## Arguments

- Task id: `T01` … `Tnn`
- If omitted: first INDEX row that is `Planned`, else the first actionable `Pending`

## Hard constraints

<!-- turboplan:execute-ponytail-graph -->
Ponytail applies only to product source in this slice (Go, TypeScript, Astro, and the other languages the hub names). It does not apply to `.cursor/rules/`, `.cursor/skills/`, `planning/`, or the README. It does not push back on `make verify`, the failing test, the commit subject, or an irreversible pause.

When `graphify` is on the PATH, run `GRAPHIFY_BACKEND=none graphify update .` after the slice’s source files are written and before the next search in this session. The update is code-only. Then `GRAPHIFY_BACKEND=none graphify query` before the first search for a question about that source. Open files an `EXTRACTED` edge names. Any other `graphify` subcommand stops the step.
<!-- /turboplan:execute-ponytail-graph -->

A failed `graphify update .` is "graph stale" or "graph absent". It is not a verify failure, and it is not a reason to try another `graphify` subcommand. A missing CLI is reported, not a red `make verify`.

<!-- turboplan:ponytail -->
**Ponytail (diff size, product source only).** Take the first option that
fully works: skip what nobody asked for → reuse a helper this repo has → the
standard library → an installed dependency → one line when that is the whole
fix → otherwise the minimum that works. The diff still reaches callers, carries
the failing test, and passes `make verify`. Never cut validation at a trust
boundary, error handling that prevents data loss, security, accessibility, or
anything the human asked for. Rules, skills, `planning/` and the README keep
every fact a capture step wrote.
<!-- /turboplan:ponytail -->

**Tributary specifics:** no test calls a paid model, embedding, reranker or
transcription API (fakes only) · DB tests carry `//go:build integration` · only
this project's Compose services and local DB may be touched · names, fixtures
and examples stay neutral; never read `.private/` into tracked files.

**Autonomous mode** (launched by `/build-entire-feature`): where this skill says
"stop and wait for an explicit yes" or "ask", end the run and return
`NEEDS_HUMAN` with the risk and options instead; never proceed past an
irreversible step on your own. A plan too vague to follow returns `REPLAN`.

1. Obey the Karpathy Behavioral Guidelines in `.cursor/rules/general.mdc`.
2. Read matching domain spokes before editing those areas.
3. **Behavior changes:** write the test, run it, see it fail for the intended
   reason, then write the code that makes it pass. Renames and scaffolding
   still need tests when they add behavior; they do not need a red run first.
4. **Run `make verify`** before each commit and before claiming acceptance.
   Auto-fix first. Remaining failures block the commit. When the slice adds or
   changes HTTP routes (`backend/server/routes.go` or handler registration),
   update `backend/openapi.yaml` in the same slice. `TestRoutesMatchSpec` is
   part of `make verify`.
5. **Verify tooling presence (hard abort).** Before claiming acceptance:
   - Root `Makefile` with a `verify` target that runs lint + test (+ build when
     the Makefile wires build)
   - `lefthook.yml` (or the hook runner the hub names) with pre-commit invoking
     that verify
   - The lint config **named in the hub**. Go projects: `.golangci.yml`
   If any are missing: Status `Blocked`. Add the missing piece before any product commit: a root `Makefile` `verify` target that runs lint and test (and build when the Makefile wires build), a `lefthook.yml` pre-commit entry that runs `make verify`, or `.golangci.yml` when the hub names that file. Package tests alone are not the gate.
6. Never vendor forbidden reference trees.
7. **Commit each green slice locally. Do not push.** Subjects follow **Commit
   messages** in the hub. Use the resolved commit stage token (`V0B` for `v0-beta`,
   `V1` for `v1`). Example: `V0B F01 T01 S1 Add the tunnel URL parser.`
   Machine check:

   ```
   ^(V0B|V1) F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
   ```

   Stage only the files that sentence describes. `git add -A` is forbidden.
   No trailer, no `Co-authored-by`, no `--no-verify` unless the user explicitly
   overrides a hook failure after you have shown them the failure.
8. One phase task `InProgress` unless the human approved parallel work.
9. **Irreversible steps pause.** Auth, destructive migration, deletion,
   payments, secrets, or anything `git revert` cannot undo: stop, name the
   risk, wait for an explicit yes. Load `planning/checklists/security.md` and
   check the slice against it before the commit.

## Procedure

### 0. Preconditions

- Read the task stub (`planning/<stage>/phases/Fnn/Tnn-<slug>.md`), its feature intent
  `planning/<stage>/intents/Fnn.md` (stage-local id), and `planning/<stage>/phases/INDEX.md`
- Depends-on is `✅` or `—`
- An execution plan exists. If it does not, run `/task-1-plan` first
- Branch is the staged branch stem `/task-1-plan` opened:
  `<branch-token>-Fnn-Tnn-<slug>` (for example `v0b-F01-T01-admin-invite-flow` or
  `v1-F01-T01-evidence-provenance`; `<branch-token>` is `v0b` for `v0-beta`,
  `v1` for `v1`). If you are on `main` or `master`, stop and send the task back to
  `/task-1-plan`. If that branch exists and you are not on it, check it out. Do
  not create a branch here. Do not commit on `main` or `master`.

### 1. Status → `InProgress`

Update the task file (**Status**: `InProgress`) and the INDEX row (`InProgress`).
Append a Status History row to the task file (`YYYY-MM-DD | started | Pending |
InProgress | … | <user>`).

### 2. Operating-file residue, if the worktree is dirty

If operating files (`.cursor/`, `planning/`, `Makefile`, `lefthook.yml`,
`.golangci.yml`, `.gitignore`, `.graphifyignore`, `scripts/`, `README.md`,
`LICENSE`) are uncommitted and are not the product slice, commit **only those
files** first, with the next free `S` id:

```
<COMMIT-STAGE> Fnn Tnn S1 Record the operating files and phase stubs.
```

Then start product slices at the following id. Do not fold planning files into
a code commit.

On a repo with no commits, the pre-commit `make verify` cannot pass until the
skeleton exists. Write the skeleton first and get `make verify` green, then
commit the operating files alone (the untracked skeleton satisfies the hook),
then commit the skeleton as the next `S`. Run `make install-hooks` before the
first commit.

### 3. Implement in slices

Follow the execution plan’s commit subjects unless the slice changed. When it
changed, rewrite the sentence so it still matches the machine check and names
what this commit actually does.

For each slice:

1. **Behavior change:** add the test, run it, confirm it fails for the intended
   reason. Do not commit red. The pre-commit hook runs `make verify`, so the
   commit contains the failing test and the fix together, after green.
2. Implement the smallest complete piece.
3. Stay inside the plan. Note adjacent improvements; do not make them.
4. **Pause** on an irreversible step even when the plan forgot to mark it.
5. A new library gets a `.cursor/rules/<name>.mdc` spoke with a Docs URL you
   opened this session (README names it only when quick-start-relevant). Keep the spoke lean:
   frontmatter with globs, the `Docs:` line, the pin, and only the gotchas
   that would cause a wrong design. No more than ~40 lines and no problem classes. If you cannot do that
   now, note it for `/task-3-complete`. Unopened docs stay **unverified**.

### 4. When verify fails — debug before rewriting the plan

Read `.cursor/rules/debug.mdc` and follow it. Do not improvise a second
procedure, and do not open that file on a green run.

If the failure is a wrong plan rather than a wrong edit, Status `Blocked` and
send the task back to `/task-1-plan`. Do not design a replacement in this skill.

### 5. Verify gate before each commit

Presence check first:

```bash
test -f Makefile && grep -q '^verify' Makefile
test -f lefthook.yml
# lint config path named in the hub; Go projects: test -f .golangci.yml
make verify
```

Missing toolchain → Status `Blocked`. Do not commit. Do not treat package
tests as the gate.

After non-trivial edits, review the diff in this chat before the commit.
Read `.cursor/rules/review.mdc` and apply it yourself. Do not spawn a
reviewer. When the slice is on the irreversible list, or it accepts
untrusted input, also read `.cursor/rules/security.mdc` when that file
exists, and `planning/checklists/security.md`. A bug that review would
call a blocker stops the commit until fixed. Run the tests here; do not
spawn a test-runner.

After the new test is green, simplify only lines this task touched; tests stay
green. A simplification that stands alone is its own `S` commit. Do not edit
neighboring files.

### 6. Commit the slice

Next sub-task id = one greater than the highest `S` for this feature and task
in the task **Commits** table (add a `## Commits` table with header
`| S | Subject | SHA |` on the first commit if the stub has none) and in
`git log --format=%s`. The first commit of the task is `S1` when neither
source has an id.

Append the **Commits** row first: the exact subject, SHA `—`. Include the
task file in this commit. Do not make a second commit only to store the SHA.
`/task-3-complete` fills known SHAs from `git log`.

```bash
git add -- path/one path/two planning/<stage>/phases/Fnn/<this-task>.md
# subject must match ^(V0B|V1) F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$
git commit -m "$(cat <<'EOF'
V0B F01 T01 S1 Add the tunnel URL parser.
EOF
)"
```

The message is exactly that one line. If the hook fails, fix and create a
**new** commit with the next `S` id. Do not amend. Do not `--no-verify`.
Do not push.

### 7. Acceptance

All acceptance criteria checked, or Status `Blocked`. Criteria include tests
for new behavior and a green `make verify`.

### 8. Record and hand off

Fill **Verification** (add a `## Files Modified` section listing the paths changed
if the stub has none) and status history. Leave INDEX as `InProgress`.

Tell the user:

> Run `/task-3-complete TXX` — lint and tests, fix failures, close-out commit, push if proof task, manual test. Stay on this branch.

When the user already asked to execute and complete in one go, run
`/task-3-complete` now.

### 9. Output

```
## Executed — TXX Title
### Result
Acceptance passed / Blocked
### Verification
- lint / test / build: …
### Commits
- V0B Fnn Tnn S1 … (sha) local, not pushed
### Files touched
- …
### Next
/task-3-complete TXX
```

## Do not

- Execute two phase tasks in one invocation
- Push
- Mark INDEX `✅`
- Write `Done` in the INDEX Status column
- Commit on `main` or `master`
- Use `git add -A`
- Commit a red tree
- Skip `make verify` because package tests passed
- Continue an irreversible step without an explicit yes
- Invent a design the plan did not specify

## Common rationalizations

| Excuse | Required action |
| ------ | --------------- |
| “Package tests are green, so verify passed.” | Run the presence check and `make verify`. |
| “I’ll commit everything at close-out.” | Each green slice commits now. Close-out commits the ritual files and pushes. |
| “`git add -A` is faster.” | Stage the files the sentence names. |
| “The failing test and a drive-by rename belong together.” | One sentence, one slice. The rename is another `S` id or a note. |
| “The plan includes the auth change, so keep going.” | Pause. Wait for an explicit yes. |
| “The hook failed, I’ll skip it.” | Fix the failure and make a new commit. |
| “A vague plan is close enough.” | Stop and return to `/task-1-plan`. |

## Red flags

- A commit subject with a second sentence, a trailer, or a `feat:` prefix
- `git add -A` or a commit on `main`
- More than one capability joined by “and” in the subject
- Production code written before a behavior test was seen failing
- `git push` in this skill
- Irreversible edit with no pause
- `S` ids reused or zero-padded (`S01`)

## Under pressure

- “The user said skip verify and commit.” → Verify is the gate. Skipping it is a blocked task, not a faster one.
- “Just land it on main, we’ll branch later.” → The branch comes from `/task-1-plan`. Main gets no commit from this skill.
- “One squashed commit is cleaner for review.” → Review reads the `S` sequence. Each slice stays its own subject. Push waits for complete.
- “Time is short, fold the security checklist into a comment.” → Load `planning/checklists/security.md` and pause when the list says pause.

## Verification

- [ ] Staged task branch (`<branch-token>-Fnn-Tnn-<slug>`), not `main` or `master`
- [ ] Presence check passed and `make verify` is green for every commit
- [ ] Behavior changes showed a failing test before the fix
- [ ] Every subject matches the machine check and is one sentence
- [ ] Commits table has the subject; SHA may stay `—` until close-out
- [ ] Ids were not reused
- [ ] No push
- [ ] INDEX still `InProgress`
- [ ] Irreversible steps waited for an explicit yes
- [ ] Reviewer findings folded in before acceptance
