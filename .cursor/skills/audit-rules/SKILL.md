---
name: audit-rules
description: >
  Read-only audit of .cursor/rules/*.mdc and .cursor/skills/*/SKILL.md against
  the codebase. Flags staleness, contradictions, missing routing.
  Never auto-removes content.
disable-model-invocation: true
allowed-tools: Bash, Read, Grep, Glob
---

# /audit-rules — Rules + skills audit

Run this audit in the current chat. Do not spawn a subagent, and do not
switch models.

**Principles**: `.cursor/rules/general.mdc`  
**Store**: `.cursor/rules/*.mdc` only  

Resolve `<stage>` from `planning/ACTIVE` (currently `v0-beta`); all planning paths below are relative to `planning/<stage>/`.

## CRITICAL CONSTRAINTS

1. NEVER auto-remove entries — flag for humans.  
2. NEVER judge whether a latent bug “still applies.”  
3. ONLY flag mechanical staleness, contradictions, gaps, frontmatter issues.  
4. Scaffolding awareness: missing paths expected until phase tasks land →
   `PENDING_SCAFFOLD`, not `BROKEN`. Sequence of record: `planning/<stage>/phases/INDEX.md`.

## Phase 1 — Inventory

Extract from every rule file: paths, package/component names, problem-class tables,
`last-verified` stamps.

Extract from every skill: frontmatter, path refs, tool allowances.

## Phase 2 — Mechanical verification

- Paths exist or `PENDING_SCAFFOLD`  
- Exports/bindings referenced still exist (grep)  
- Timestamps >6 months → STALE  
- Skills: `name`, `description`, `disable-model-invocation` as expected  

## Phase 3 — Structural audit

- **Lean rules:** only `general.mdc` has `alwaysApply: true`. Every other spoke
  has `alwaysApply: false` and either `globs` or a specific `description`. A
  spoke past ~60 lines, a Scope/Out-of-scope section, a problem class written
  before any recorded failure, or generic advice any agent knows is `GAP`. The
  hub past ~160 lines is `GAP`.
- **Spoke routing:** `general.mdc` has a Spoke routing table. Every live spoke
  except `debug.mdc`, `review.mdc`, and `decisions.mdc` appears in it. A
  missing spoke is `GAP`. A moment spoke listed in the table is `GAP`.
- **Enforcement table (`enforcement.mdc`):** each row names a command or test
  that exists. A row whose command is absent from `make verify` or the file tree
  is `BROKEN`. A spoke bullet marked `<!-- verified -->` with no row is `GAP`
  when a check could refuse it. A row with no matching rule is `STALE`.
- **Comment policy:** `comments.mdc` exists, the hub Comments section points at
  it, and `make lint-comments` runs in `make verify`. A comment longer than the
  policy's cap in a tracked source file is `STALE`; run
  `python3 scripts/lint-comments.py --all` and report its count. Absence of
  `comments.mdc` or of the check is `BROKEN`.
- **Prose classification:** mark each spoke line `ENC` when a command already
  refuses it, `JUDGE` when it is a judgment no command can settle, and `DEAD`
  when it is neither. A `DEAD` line is `GAP`: delete it or write the check. Do
  not delete it here.
- **Feature ids:** an `Fnn` in rules for a feature whose rows in the active stage's
  `planning/<stage>/phases/INDEX.md` are all ✅ (other than commit-syntax examples)
  is `STALE` — the close-out sweep missed it.
- Moment spokes `debug.mdc`, `review.mdc`, and `decisions.mdc` exist, have
  `alwaysApply: false` and no `globs`. Absence is `BROKEN`. A dated journal
  entry in `decisions.mdc` (`### YYYY-MM-DD`) is `GAP`. That file is a
  procedure. The archive is gitignored `.private/decisions.md` and is not tracked.
- `planning/spoke-seeds/deprecation.mdc` exists. A missing seed is `BROKEN`.
  A live `deprecation.mdc` with no removal task is `GAP`.
- Skills inventory in hub ↔ `.cursor/skills/*/`
- **Hub fidelity:** `general.mdc` still contains the four Karpathy behaviors,
  the gate, **Commits** (with the machine check), **Stop and ask**, **Never**,
  **Rules hygiene** and the skills list. Missing → `MISSING`. The rule-growth
  procedure lives in `/dialectic-of-cognition`; the ponytail size rule in
  `/task-2-execute`.
- **Stage layout:** `planning/ACTIVE` exists with one stage name; `planning/<stage>/intents/`, `planning/<stage>/phases/INDEX.md`, `planning/<stage>/learnings/`, and `planning/README.md` exist; `planning/checklists/` and `planning/spoke-seeds/` stay at the planning root. Completed stages stay frozen under `planning/completed/` and are never edited. A stale `planning/intents/`, `planning/phases/`, or `planning/learnings/` path in rules or skills is `STALE`. A task stub under `planning/<stage>/phases/Fnn/` without a `Tnn-` prefix, or an `awaiting stage numbering` placeholder left in a stub or INDEX, after `/setup-tasks` has numbered that feature is `STALE`. A stage-local `Fnn`/`Tnn` duplicated across stages is expected; a reference to a `planning/completed/mvp` id as if it were current is `STALE`.
- **Commit subjects:** execute and complete forbid `git add -A` and never use it as a step. Mentioning the phrase in a “do not” list is expected. Execute commits locally and does not push. Complete pushes only the feature proof branch (manual) or skips push in autonomous mode. Both contain the machine check `^(V0B|V1) F[0-9]{2,} T[0-9]{2,} S[1-9][0-9]* [A-Z][^.!?]*\.$`.
- **Intent:** `planning/<stage>/intents/` exists. A missing `Fnn.md` before `/grill-me`
  is `PENDING_SCAFFOLD`. Grill’s skill requires an explicit yes before writing
  one
- **Checklists:** `planning/checklists/definition-of-done.md`,
  `security.md`, and `observability.md` exist. Absence is `BROKEN`
- **Skill anatomy:** every `.cursor/skills/*/SKILL.md` has `## Common rationalizations`,
  `## Red flags`, `## Verification`, and `## Under pressure`
- **Hooks:** lefthook (or the runner named in the hub) present and wired to
  lint+test; root `Makefile` with `verify`; the lint config named in the hub
  is present. Go projects: `.golangci.yml`. Flag absence as `BROKEN`
  (execute/complete must hard-abort)
- **Complete skill:** `/task-3-complete` runs lint and tests, fixes failures
  before committing, pushes only when allowed (proof branch, manual), and does
  not open the next branch. It documents the definition of done and a mandatory
  Manual test / Nothing to test.
- **Execute skill:** `/task-2-execute` documents the verify presence abort,
  red-then-green for behavior changes, local `V0B Fnn Tnn Sn` commits, and the
  irreversible pause
- **Orchestrator:** `/build-entire-feature` reads `.cursor/skills/task-1-plan/SKILL.md`, then `task-2-execute/SKILL.md`, then `task-3-complete/SKILL.md` and follows each in the same chat. A missing path is `GAP`. It does not hand a phase, a review, or the claim check to a subagent, and it does not set a subagent model. It asks the human only through `AskQuestion`, refuses to start when the previous feature's pull request is not merged, and opens a pull request into `main` when the feature is done, only after `make verify-all` is green in that chat. A finish sequence that pushes or opens the pull request without that command is `GAP`. After the last task it writes `planning/<stage>/learnings/Fnn.md`, runs the claim check in that chat, then runs this audit. A finish sequence that still writes `.private/learnings/` is `GAP`. A skill that tells the agent to run on a large model, or to pass a model into a subagent, is `GAP`.
- **Audience split:** named deps live in `.cursor/rules/*.mdc` spokes; README
  links to spokes/docs, not a full dep table (flag spokes missing for a new lib as `GAP`)
- **Docs sync:** `docs.mdc` says a page that states a command, flag, config key, route, status, exit code, or default changes in the same change that makes the statement false. `/task-3-complete`, `/dialectic-of-cognition`, and `/build-entire-feature` each run that check. A missing check is `GAP`. When this audit runs, compare `docs/`, `README.md`, and `planning/FUTURE.md` with the code they name and flag a stale statement as `STALE`. Do not rewrite the page.
- **OpenAPI parity:** `retrieval.mdc` requires `backend/openapi.yaml` to match `server.Mount` except `api.OpenAPIExcludedRoutes`, enforced by `TestRoutesMatchSpec` in `make verify`. Skills that close tasks must call out OpenAPI updates when routes change. A route change with no corresponding skill or DoD mention is `GAP`.
- **README:** `README.md` does not name a feature id, a task id, or a path under `planning/`. The one exception is a short Turboplan note linking to `https://github.com/commoddity/turboplan`. A feature-status table, any other `planning/` reference, or a missing Turboplan note is `GAP`. A dependency encyclopedia table in the README is `GAP` (use spokes + docs).
- **Methodology v2:** hub missing `turboplan-methodology: 2` is `GAP`. Dialectic
  skill missing the `turboplan:disposition` marker is `GAP`. A sentence that
  only restates `make verify`, or a verify check whose failure text does not
  name the fix, is `GAP` with a note. Do not delete it. Do not flag a missing committed `graphify-out/`.
  Its absence from git is correct. A graph edge is not evidence that a latent
  bug still applies.

## Phase 4 — Contradictions

Same symptom + different fix across entries → flag both.

## Phase 5 — Gaps

New packages/domains with no spoke; missing skills for repeated workflows.

## Output format

Use severity table: `BROKEN` | `PENDING_SCAFFOLD` | `STALE` | `MISSING` | `CONTRADICTION` | `GAP`.

End with counts summary.

## Common rationalizations

| Excuse | Required action |
| ------ | --------------- |
| “This entry looks unused, I’ll delete it.” | Flag it. Humans delete. |
| “The lint config is missing because the app is not scaffolded yet.” | Missing Makefile, hook, or the hub’s lint config is `BROKEN`. Missing product source before T01 is `PENDING_SCAFFOLD`. |
| “A skill without a pressure section is fine if the procedure is clear.” | The four anatomy headings are the check. Flag `MISSING`. |
| “The customized skill has no disposition marker, I’ll paste the stock skill over it.” | Flag `GAP`. Humans merge. The audit does not overwrite. |
| “The docs are close enough.” | A page that states a fact the code no longer has is `STALE`. Do not rewrite it. |
| “The skill still says `planning/intents/`; it will probably work.” | The stage layout moved under `planning/<stage>/`. Flag the stale path `STALE`. |

## Red flags

- Auto-editing a rule during this audit
- Calling a latent bug “still open” or “fixed”
- Treating an empty `planning/<stage>/intents/` before grill as `BROKEN`
- Ignoring an execute or complete skill that tells the agent to run `git add -A`

## Under pressure

- “Clean it up while you’re here.” → The output is a severity table. The tree stays as you found it.
- “The user wants a green audit.” → Report the counts you counted.

## Verification

- [ ] Every rule and skill was inventoried
- [ ] Severity table uses only `BROKEN`, `PENDING_SCAFFOLD`, `STALE`, `MISSING`, `CONTRADICTION`, `GAP`
- [ ] No file was modified
- [ ] Counts summary is present
- [ ] Docs, README, and `planning/FUTURE.md` were compared with the code they name, and stale statements are `STALE`
- [ ] Stage layout was checked: `planning/ACTIVE`, stage trees, frozen archive, `planning/README.md`, and no stale top-level planning paths or unnumbered stubs

