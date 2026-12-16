---
name: setup-tasks
description: >
  Pre-planning step for a new feature on an existing project. Reads the
  confirmed planning/<stage>/intents/Fnn.md and appends phase stubs for that feature
  id. Does not rewrite existing infrastructure. Manual only — /setup-tasks.
disable-model-invocation: true
allowed-tools: Bash, Read, Grep, Glob, Edit, Write, WebFetch, WebSearch, Task
---

# /setup-tasks — New feature → context → phase stubs

You add tasks for a new feature, subsystem, or capability expansion in an
existing project. You do **not** rewrite rules,
skills, or the hub. You only produce new `planning/<stage>/phases/Fnn/TXX-….md` stubs
appended to INDEX.

Resolve `<stage>` from `planning/ACTIVE` (currently `v0-beta`); all planning paths below are relative to `planning/<stage>/`. The commit stage token is `V0B` for `v0-beta` and `V1` for `v1`; the branch token is `v0b` or `v1`.

## Arguments (user provides in the invocation)

- **Feature goal** — what the user gets when this feature is done (1–3 paragraphs)
- **Technical scope** — what parts of the codebase this touches, what new deps it needs
- **Non-goals** — explicit exclusions
- **Constraints** — any new constraints specific to this feature
- **Dependencies / libraries** — new frameworks or APIs (each needs a rules spoke)
- **References** — code, docs, or examples to study

**Context comes from the intent file.** A vague one-liner is not ready. Stop
and tell the human to run `/grill-me`.

**Preferred input:** a confirmed `/grill-me` file at `planning/<stage>/intents/Fnn.md`.
When that file exists, its decisions answer the context questions. Do not
re-ask them. Grill only what the file left open. The feature id is the id in
that filename. Do not allocate a second id.

If the human invokes `/setup-tasks` with no intent file, stop and tell them
to run `/grill-me` first. A vague one-liner is not a feature yet.

## Procedure

### 1. Read current state

- Read `.cursor/rules/general.mdc` — architecture, safety rails, commit format, slice shape
- Read `planning/<stage>/intents/Fnn.md` for this feature
- Read `planning/<stage>/phases/INDEX.md` — what exists, what is done, the next task id, the highest feature id
- Read the spokes for the feature area
- Search the repo in this chat. Spawn a subagent only when several independent areas can be searched at once, and each search is simple. Never pass a `model` argument. Never request Opus or any other large premium model. Small greps stay inline.

### 2. Use the intent

Take goal, scope, non-goals, constraints, dependencies, and slice shape from
the intent file. Ask the human only about gaps the file marks Open or Deferred.

**Feature order guard.** `Tnn` ids are stage-global and feature-ordered. If any
lower feature id in this stage still has no INDEX task rows, stop and tell the
human to run `/setup-tasks` for that lower feature first. Do not assign numbers
out of feature order.

### 3. Propose tasks

1. Place new tasks on the existing Depends-on graph. Follow the INDEX slice
   shape: another horizontal layer, or one vertical user path.
2. Split before writing when the title joins two capabilities with “and”,
   behavior acceptance criteria need more than five bullets, or the work
   touches two independent subsystems.
3. Create stubs in the shape of a current stage stub (for example
   `planning/v1/phases/F01/T01-evidence-provenance.md` or a numbered v0-beta stub)
   under `planning/<stage>/phases/Fnn/Tnn-slug.md`. Same header fields and headings:
   `# Tnn — Title`, **Status**: Pending, **Feature**: Fnn (stage-local id),
   **Parent INDEX**: [INDEX.md](../INDEX.md), **Depends-on**, **Next**, **Layer**,
   **Behavior change**, **Irreversible**; then `## Description`, `## Status History`,
   `## Requirements` (acceptance criteria), `## Verification` (including the
   definition-of-done pointer), and `## Notes`. Do not add an Execution plan or
   Commits section: `/task-1-plan` adds `## Execution plan (filled by /task-1-plan)`
   and `/task-2-execute` tracks commits.
4. Assign `Tnn` in stage-global feature order: the first task of `F01` is `T01`; each later
   feature starts at the previous feature's final `Tnn` + 1. Append INDEX rows. Set the
   previous tail’s **Next** when it was `—`. Do not renumber existing rows or change their
   feature ids.
5. Number moved slug-only stubs in the same pass. For each `planning/<stage>/phases/Fnn/<slug>.md`
   with no `Tnn` prefix, in dependency order:
   - `git mv` it to `Tnn-<slug>.md`; drop an old feature prefix in a proof slug (for
     example `f15-proof.md` becomes `Tnn-f03-proof.md`, `f17-proof.md` becomes
     `Tnn-f05-proof.md`).
   - Change the heading to `# Tnn — <Title>`.
   - Replace every `awaiting stage numbering` placeholder in **Depends-on** and **Next**
     with the real `Tnn` id, or `—` where there is no dependency/next task. Add an
     **Origin** line if the stub does not already carry one.
   - Append a Status History row for the numbering (`YYYY-MM-DD | numbered | Pending |
     Pending | assigned Tnn |` and the user).
   - Add the INDEX Tasks row and move the task out of the awaiting-numbering helper
     table; update the Features table `Tasks` cell to the feature's `Tnn` range (for
     example `T01–T06`). Update the `Tasks` cell for that feature in `planning/README.md`
     if it still says `none yet` or `moved stubs awaiting numbering`.
6. New dependency: ask before creating a spoke. If yes, open the official
   docs, write a lean spoke (globs, `Docs:` line, pin, gotchas; ≤ ~40 lines,
   no problem classes); link it from README only if humans need the name in the quick start.
   Unopened docs stay unverified.
7. If the intent removes or replaces a public surface, copy
   `planning/spoke-seeds/deprecation.mdc` to `.cursor/rules/deprecation.mdc`
   and set its globs to that surface. Otherwise leave the seed where it is.
   This skill never edits the hub.

### 4. Output

```
## /setup-tasks complete — Fnn {{FEATURE}}

### Intent
- planning/<stage>/intents/Fnn.md

### Context gathered
- Goal: …
- Scope: …
- Non-goals: …
- Slice shape: …
- New deps: … / none

### New tasks
| ID | Feature | Title | Layer | Depends-on |
| -- | ------- | ----- | ----- | ---------- |
| TXX | Fnn     | …     | LX    | TYY        |

### Moved stubs numbered (if any)
- `old-slug.md` → `Tnn-new-slug.md`

### INDEX updated
- Appended after TYY; Features `Tasks` cell and `planning/README.md` updated

### First action
- /task-1-plan Tnn
```

Report the first task's branch stem too: `<branch-token>-Fnn-Tnn-<slug>`.

## Do not

- Rewrite the hub, existing rules, or skills (a new dependency spoke is an
  explicit yes; the deprecation row in step 6 is the exception)
- Delete or reorder existing INDEX rows, or change their feature ids
- Implement product code
- Invent tasks for decisions the intent file does not contain
- Allocate a feature id different from the intent filename
- Create dependency spokes without an explicit yes

## Common rationalizations

| Excuse | Required action |
| ------ | --------------- |
| “The chat summary is enough; I’ll skip the intent file.” | Stop and send the human to `/grill-me`. |
| “I’ll tuck this feature into F01 so the index stays short.” | The intent’s feature id is the id on every new row. |
| “One task called ‘API and UI’ is easier to track.” | Split on “and”, on two subsystems, or on more than five behavior criteria. |
| “The new library is popular; I’ll add the spoke silently.” | Ask. Open the docs before writing the spoke. |

## Red flags

- New rows with a blank Feature column
- Existing rows renumbered
- Tasks that contradict Out of scope in the intent
- A spoke written from memory

## Under pressure

- “They’re busy, draft the tasks from the one-liner.” → A one-liner is not an intent file. Stop.
- “Reorder the old phases so the new feature sits in the middle.” → Append. Depends-on expresses the edge. Titles and ids of existing rows stay.

## Verification

- [ ] `planning/<stage>/intents/Fnn.md` was read and is Confirmed
- [ ] Every lower feature id in the stage has INDEX task rows (or none exists)
- [ ] Stubs live in `planning/<stage>/phases/Fnn/` with stage-global, feature-ordered `Tnn` ids
- [ ] Moved stubs were renamed to `Tnn-slug.md`, their heading updated, and no
      `awaiting stage numbering` placeholders remain
- [ ] New stubs and INDEX rows use that feature id
- [ ] Features table `Tasks` cell and `planning/README.md` updated
- [ ] Slice shape of the INDEX was followed
- [ ] Existing rows were not reordered or renumbered
- [ ] Output names `/task-1-plan` on the first new task and stops

