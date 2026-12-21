# Beta-tester feedback: free-form reports as a finding list

Thank you for testing. This template turns what you noticed into the same finding
list the automated research-quality review uses, so your report can be compared and
triaged beside it.

Fill in one report header, then one block per finding. Keep the headings: the parser
reads them. You may paste prose inside the fenced blocks, or leave a block empty when
it does not apply.

Send the filled copy back through the feedback channel. Do not commit a filled copy:
reports that quote corpus text belong under the gitignored `backend/evals/out/`
path, and never in tracked files.

## The finding classes

- `failing_check` — a rubric check or judged criterion failed.
- `unsupported_claim` — a claim has no passage in its evidence that states it.
- `uncited_claim` — a factual sentence carries no citation marker.
- `inconsistency` — sections, or two methods answering the same claim, contradict each other.
- `shape_coverage_error` — missing or empty sections, missing synthesis, missing works, or a partial report.
- `unanswered_subquestion_or_work` — a sub-question or work went unanswered.
- `citation_support_failure` — a citation points at a passage that does not support its sentence.

## Report

**Method.** One of `literature-review`, `compare-sources`, `build-a-timeline`,
`simple-retrieval`.

```

```

**Question.** The exact question text you asked.

```

```

**Pool id.** The id shown with the question, or `private:<id>` for a private set.

```

```

---

## Finding 1

**Method.**

```

```

**Question.**

```

```

**Pool id.**

```

```

**Class.**

```

```

**Cited evidence.** The claim, passage, or report section you are reacting to.

```

```

**Tester's words.** What you expected and what you saw, in your own words.

```

```

**Approval status.** Leave `pending`; a person sets `approved` or `rejected`.

```

pending
```

---

## Finding 2 (optional)

**Method.**

```

```

**Question.**

```

```

**Pool id.**

```

```

**Class.**

```

```

**Cited evidence.**

```

```

**Tester's words.**

```

```

**Approval status.**

```

pending
```
