---
name: dialectic-of-cognition
description: >
  After a hard debug or a structural code change, choose a check, a pointer,
  or a problem class, then encode only the class. Manual; also from
  /task-3-complete.
disable-model-invocation: true
allowed-tools: Bash, Read, Grep, Glob, Edit, Write
---

# /dialectic-of-cognition — Capture session learnings into evolving rules

This skill is the only way rules grow. Rules start lean: a problem class is
written only after an agent actually hit it in a session. Run it in this
chat. Do not spawn a subagent, and do not switch to a larger model.

**Store (this project)**: `.cursor/rules/*.mdc` only. The hub (`general.mdc`)
gets no problem classes. Planning paths resolve `<stage>` from `planning/ACTIVE`
(`planning/<stage>/intents/Fnn.md`, `planning/<stage>/phases/`, `planning/<stage>/learnings/`);
completed stages are frozen under `planning/completed/` and are never edited.

**Triggers:** debugging took >5 minutes · external docs were consulted · more
than one corrective attempt · root cause non-obvious from the error. Typos,
config values and one-line renames never trigger an entry.

**Class gate:** a recognition class is statable in one sentence without a
specific file, function, variable or endpoint. If it is not, the value stays in
the diff.

**Entry format** (one bullet, in the spoke whose globs own the paths, or the
dependency's spoke):

```markdown
- **<Class name>** — Symptom: <observable>. Cause: <root pattern>. Fix: <steps>. <!-- verified: YYYY-MM -->
```

## Nothing private, ever

A rule is a tracked file, so a rule is public. Before writing any bullet, strip
every one of these out of it. The test is mechanical: if the bullet would be
refused by `scripts/check-private-terms.sh`, it is not a rule.

| Never write | Write instead |
| --- | --- |
| A corpus, publication, work, author or domain term | "the operator's corpus", "a work", "a source" |
| A hosting provider, VPS vendor, cloud name or region | "the host", "the provider" |
| A hostname, subdomain, IP address, port on a real host | "the public name", "the issuer host", a documentation address |
| An operator username, email, SSH key name or repo path outside this one | "the operator", "the deployment directory" |
| A database name, schema name or bucket that exists on a real instance | "the eval database", "the restored corpus" |
| A secret, token, client id, key fingerprint, or the first characters of one | "a client secret", "the rotation value" |
| A private file path (`.private/…`, a personal checkout path) | "operator notes", "a gitignored file" |
| A real error string that embeds any of the above | The generic shape of the error |

Two harder rules:

- **A symptom is written as the class of failure, not the instance.** "The run
  reported 0 scored of 11" names a count from one corpus. "A run scores 0 of N
  when the question set and the database describe different corpora" is the class.
- **Never quote a real value to explain a fix.** A bullet that says "the old value
  was `abc123…`" leaks it again. Say "the pre-rotation value", and let the
  rotation record hold the fact that it changed.

If a class cannot be stated without a private detail, the detail stays in the diff
or in the operator's notes and no bullet is written. That is the correct outcome,
not a gap.

**Integrity:** refine an overlapping bullet instead of adding a second one · when
a new fix conflicts with an old one, encode the boundary condition · a fix that
rests on external docs names the spoke's `Docs:` URL, opened this session ·
bullets older than 6 months are re-checked when working in that domain · a spoke
past ~60 lines is compressed or a split is proposed (never split without a yes) ·
every enforced bullet has a row in `enforcement.mdc`, and a bullet that only
restates its row is deleted · a constraint a comment claims is encoded in the
slice that deletes the comment, never left as prose.

---

<!-- turboplan:disposition -->
## Disposition — before Mode A and Mode B

Run this before Mode A. One candidate ends with one mechanism and one destination. The step is done when every candidate has a mechanism and a destination.

| What the session showed | Destination |
| --- | --- |
| A mistake a command can refuse | A check in `make verify`, written first: a lint, a script in `scripts/`, or a test. Add its row to `enforcement.mdc`, delete the prose it replaces, and prove it fails on the mistake before the fix. |
| A mistake `make verify`, lefthook, or an existing test already refuses | Nothing new. If the capture left a bullet for it, delete the bullet and keep the row in `enforcement.mdc`. |
| A judgment a diff reviewer can apply | A proposal for `review.mdc`, held for a yes. Leave that moment spoke closed during capture. |
| The agent was slow to find a file | One pointer in the spoke whose globs already cover that path. |
| A failure the next agent must recognize from symptoms, that no check can refuse | A symptom / cause / fix bullet in the entry format above. |
| A log or service the agent could not see | An access note in that spoke, held for a yes. |
| A steering sentence that does not change behavior | A removal proposal, held for a yes. |

The ladder, highest level first: a type that cannot express the bad state, then a
check, then a test, then a symptom bullet, then prose. Take the highest rung that
works and stop. Prose is for judgment a machine cannot settle.

Evidence:

- A problem class comes from the session.
- Read the target spoke before writing. If a row already covers that symptom, refine it.
- The only write that does not wait is a path in a spoke whose replacement file exists on disk. `STALE` and `GAP` are reported.

Encode, when the destination is a recognition row:

- Symptom, cause, and fix are all present, or the row is unfinished.
- A boundary sits with the entry it bounds.
- A `Makefile` target or a path the agent can open is a pointer, not a restated paragraph.
- The gotcha no config confesses stays written out.
- A hard guard stays next to the action it protects: encode a class that passes the gate, and do not fabricate; propose a deletion, and wait for a yes; leave `debug.mdc`, `review.mdc`, and `decisions.mdc` closed during capture.

Mode A uses the class gate. Mode B may name files, routes, and components. There is no Mode C.
<!-- /turboplan:disposition -->

## Mode A — Debugging learnings

### A0 — Triage

Triggers: debugging >5 min; external docs; multiple corrective attempts; non-obvious root cause.

If none: "Mode A: no debugging triggers — skipping." → Mode B.

### A1 — Extract (Particular → General)

Symptom, root-cause **class**, resolution **pattern**.

### A2 — Route

Use the **Spoke routing** table at the bottom of `.cursor/rules/general.mdc`.
Write the class into the spoke named for those paths. Do not add it to the
hub, and do not open `debug.mdc`, `review.mdc`, or `decisions.mdc`.

---

## Mode B — Code change → rule impact

### B0 — Summarize changes

### B1–B2 — Route and read spokes

Route with the **Spoke routing** table in `.cursor/rules/general.mdc`, then
read those spokes before encoding.

### B3 — Abort gate

Mode A writes a recognition class. State that class in one sentence without a specific file, function, class, variable, or endpoint. If it cannot, do not encode it.

Mode B may write a map entry that names files, routes, and components. A map entry that fails the class test is still valid.

### B4 — Encode into `.cursor/rules/*.mdc`

Prefer refine. Add `<!-- last-verified: YYYY-MM -->`.

### B5 — Docs that state the change

When the diff makes a statement in `docs/`, `README.md`, or `planning/FUTURE.md` false, update that page in this run. A rule bullet does not replace the page. Read `docs.mdc` first. When no page states the changed fact, say so.

When the diff adds or changes HTTP routes, update `backend/openapi.yaml` in the same run unless the route belongs in `api.OpenAPIExcludedRoutes` only. `TestRoutesMatchSpec` is part of `make verify`.

---

## Shared integrity

Apply **Integrity** above: contradictions, duplicates, decay, ~60-line spoke size.

## Output format

Include Mode A, B, and project encodings table, plus Integrity.

If nothing: **"Nothing to capture — session was routine."**

When an entry rests on an external doc, include that spoke’s Docs URL and the
month it was opened. Open the URL in this session before encoding. If it was
not opened, the entry stays unfinished.

## Common rationalizations

| Excuse | Required action |
| ------ | --------------- |
| “This bug is specific to one function, but the story is useful.” | Apply the class gate to a recognition class. If that class needs the name, it stays in the diff. A Mode B map entry may name the file. |
| “I’ll write it up next session.” | This skill is the session’s write-up. Encode now or say the session was routine. |
| "This mistake belongs in a rule." | If `make verify` or a test can refuse it, the destination is the check. |
| “A new spoke is cleaner than editing the old entry.” | Refine the overlapping entry. Propose a split only past the size threshold. |
| “The docs probably say this.” | Open the Docs URL. Until then the claim is unverified. |
| “The rule bullet is enough; the docs page can wait.” | Update the page that states the old fact in this run. |

## Red flags

- A recognition class (Mode A) that names a file, function, class, variable, or endpoint
- A second entry for a symptom the file already explains
- A recognition row that dropped symptom, cause, or fix
- Opening `debug.mdc`, `review.mdc`, or `decisions.mdc` during capture
- Deleting a class or a steering line without a yes
- A doc URL cited without opening it this session
- A bullet naming a corpus, provider, host, address, operator account, secret or private path
- A real value quoted to explain a fix, which leaks it a second time
- A rule file edited outside this skill or `/task-3-complete`
- Silence where the output should say the session was routine
- A docs page, the README, or `planning/FUTURE.md` still stating a fact this diff made false

## Under pressure

- “Skip the write-up, the commit explains it.” → The commit is one sentence about the slice. The spoke is the problem class. Write the class or say there is nothing to capture.
- “The user wants the close-out pushed now.” → Dialectic is part of close-out. A routine session is a one-line result, not a skipped result.

## Verification

- [ ] Mode A and Mode B each reported a result
- [ ] Encoded recognition classes pass the class gate and include symptom, cause, and fix
- [ ] Disposition ran, or the output says the session was routine
- [ ] Each encoded class passes the class gate and has symptom, cause, and fix
- [ ] Each map entry from Mode B is allowed to name files
- [ ] Every bullet is free of a corpus name, provider, host, address, account, secret or private path
- [ ] Conflicts list the winning rule and do not change that row
- [ ] Doc-backed entries name a URL opened this session
- [ ] Contradictions, duplicates, decay, and the size threshold were checked
- [ ] Output is either a table of encodings or “Nothing to capture — session was routine.”
- [ ] Any page that stated a fact this diff made false was updated, or the output says no page stated it
