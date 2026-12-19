# Beta-tester feedback: an example, filled in

This is what a well-formed beta-tester report looks like. Do not copy these findings; they
are here to show the shape over the public-domain sample corpus. The blank template is
`beta-feedback.md`. The filled copy is not to be committed: a real report quoting corpus
text belongs under gitignored `backend/evals/out/`.

## Report

**Method.** One of `literature-review`, `compare-sources`, `build-a-timeline`,
`simple-retrieval`.

```
compare-sources
```

**Question.** The exact question text you asked.

```
Do two of the sample's stories use the public-certainty turn to make the same point or
different ones?
```

**Pool id.** The id shown with the question, or `private:<id>` for a private set.

```
sample-certainty-turn
```

---

## Finding 1

**Method.**

```
compare-sources
```

**Question.**

```
Do two of the sample's stories use the public-certainty turn to make the same point or
different ones?
```

**Pool id.**

```
sample-certainty-turn
```

**Class.**

```
unsupported_claim
```

**Cited evidence.** The claim, passage, or report section you are reacting to.

```
The report says both stories treat certainty as irony, but the passage quoted for the
second story only says the character is confident, not that the narrator is ironic.
```

**Tester's words.** What you expected and what you saw, in your own words.

```
It reads like the report forced the two stories into one theme. The second story's
comparison claim is not in the passage it cites.
```

**Approval status.** Leave `pending`; a person sets `approved` or `rejected`.

```
pending
```

---

## Finding 2 (optional)

**Method.**

```
compare-sources
```

**Question.**

```
Do two of the sample's stories use the public-certainty turn to make the same point or
different ones?
```

**Pool id.**

```
sample-certainty-turn
```

**Class.**

```
inconsistency
```

**Cited evidence.**

```
The synthesis says the stories make different points, while the section above says they
share a single theme.
```

**Tester's words.**

```
The report contradicts itself between the section and the synthesis.
```

**Approval status.**

```
pending
```
