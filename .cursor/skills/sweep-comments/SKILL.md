---
name: sweep-comments
description: >
  Bring one package or directory to the comment policy in comments.mdc: run the
  check, decide each finding as delete, encode, or doc comment, apply, rerun.
  Manual only via /sweep-comments.
disable-model-invocation: true
allowed-tools: Bash, Read, Grep, Glob, Edit, Write
---

# /sweep-comments — bring a scope to the comment policy

Use when a package predates the policy, or a diff adds comments the checker
would refuse. `make lint-comments` is the verdict; this skill is the judgment it
cannot make.

## 1. Measure

```bash
python3 scripts/lint-comments.py <scope>
```

The checker decides every mechanical category: in-body, trailing, too long,
banner, marker, task id, narration, commented code. Do not re-litigate one it
already refused.

## 2. Decide each survivor

For a comment the checker would delete, read the code it sits above and pick one:

- **Delete.** It restates the line, narrates history, or justifies a change.
  This is the default.
- **Encode as a name.** A body comment explaining what a value means becomes a
  constant or a function whose name says it.
- **Encode as a test.** A comment warning about a failure mode becomes a test
  that fails when the mode returns. Name the symbol it protects.
- **Encode as a doc comment.** An exported identifier whose contract a caller
  cannot see from the signature keeps one, at most 3 lines, starting with the
  identifier.
- **Keep as a bullet.** A constraint nothing can encode goes in the spoke whose
  globs own the path as a `<!-- verified -->` row, and its row lands in
  `enforcement.mdc` as `unencoded`.

A comment that names an external system's oddity we cannot reshape is the only
free keep. Write it as a doc comment on the symbol the oddity constrains.

## 3. Apply, then prove

Edit, then run the checker on the scope until it prints `clean`. Run the package
tests; a comment that was the only record of a constraint shows up as a failure
here, which is the signal to encode it rather than delete it.

## 4. Report

Name the scope, the count per decision, the constraints encoded and where, and
any comment left as prose because nothing could encode it.

## Do not

- Delete a comment in the same slice that changes behavior it describes; split.
- Leave a `MUST KEEP` comment whose claim you did not verify by reading the code.
- Rewrite a comment into a shorter version of itself. Either it encodes, or it goes.

## Common rationalizations

| Excuse | Required action |
| ------ | --------------- |
| "This comment is useful context." | If a reader needs it, a name or a test carries it. Otherwise it goes. |
| "The constraint is real but hard to encode." | Then it is a `verified` bullet in the spoke, not a comment. |
| "I will shorten it instead of deleting it." | Shortening leaves the same unenforced claim. Delete or encode. |
| "The doc comment explains the algorithm." | The algorithm is the code. Keep only what a caller cannot see. |

## Red flags

- A comment kept because deleting it felt risky
- A shortened comment where the policy says delete
- A claim moved into prose instead of a test, constant or name
- A sweep that mixes a behavior change into the same commit

## Under pressure

- "Ship it, the comments are fine." → Run the checker. It is the verdict, not an opinion.
- "This one is important." → Then a test or a name must exist. A comment is not enforcement.

## Verification

- [ ] `python3 scripts/lint-comments.py <scope>` prints clean
- [ ] Package tests pass
- [ ] Every survivor is a doc comment, a directive, or a `verified` bullet
- [ ] Encoding landed in the same slice as the deletion
- [ ] Report names the counts and the encodings
