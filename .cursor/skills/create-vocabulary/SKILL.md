---
name: create-vocabulary
description: >
  Author or revise a domain-agnostic, period-aware concept vocabulary for a
  corpus and load it with `tributary-cli vocabulary import`. Use when a
  question set keeps re-inventing the same contested terms, when one term has
  several incompatible senses in the sources, or when the operator asks to
  build, extend or validate a vocabulary. The procedure knows only the file
  shape; it carries no domain terms.
disable-model-invocation: true
allowed-tools: Bash, Read, Grep, Glob, Write
---

# /create-vocabulary — Author a curated concept vocabulary

A vocabulary is operator-curated reference material for the planner. It records
terms the corpus argues in, the distinct senses a term carries (with optional
period or stage annotations), and relation hints between terms. It is a
candidate list, not a finding: the planner may copy a term, split it by sense,
or ignore it, and the reader can still edit the plan.

This skill is domain-agnostic. It describes the file shape, the mining method
and the validation rules. It knows nothing about any particular corpus,
subject, author, work or question, and no domain term may be written into a
tracked file.

## Hard constraints

1. **No domain content in tracked files.** The authored vocabulary, the
   mining brief and the eval set stay under a gitignored path (or the operator's
   private notes). Only the file shape is shared.
2. **The closed predicate set.** Relations use only `contradicts`, `mediates`,
   `reproduces`, `determines`, `transforms_into`, `presupposes`, `expresses`.
   No other predicate is valid.
3. **State a cost cap before any paid call.** Mining and seed drafting with a
   model are the only paid steps. Print the estimate, set an explicit cap
   (default `$5`), and record the provider balance delta the run actually used.
4. **A sense is not a dictionary gloss.** Each sense says what the term means
   in a source or argument and how the sources split on it; a gloss is a short
   diagram label.
5. **Do not invent a beneficiary, cohort or actor the evidence does not supply.**
   The vocabulary records only senses and relations the mining sources support.

## Input sources

Mine in this order, falling back to the next when the earlier one is absent.

1. **Operator-curated collections (primary).** When the instance exposes curated
   collections, pull them read-only into a gitignored brief. Shape:
   `{collections: [{title, slug, summary, description, items: [{title, author,
   summary, keywords, type, ...}]}]}`. Title, summary, description and member
   metadata are the expert prior for terms, senses, periods and relations.
2. **Example-question pool (coverage supplement).** `research_suggestions`
   holds generated example questions per method and corpus fingerprint. Snapshot
   all methods for the current fingerprint to a gitignored file before mining so
   the vocabulary stays reproducible when suggestions are regenerated:

   ```bash
   tributary-cli vocabulary snapshot --out <gitignored-path>
   ```

3. **Private eval sets** may supplement either source.

Key the snapshot by the corpus fingerprint. Never write a live corpus's
questions, suggestions, collections or member works into a tracked file.

## Procedure

### 1. Snapshot the sources

Pull the collections brief and/or the suggestion snapshot into a gitignored
folder beside the vocabulary. Record the corpus fingerprint.

### 2. Mine candidate terms

Read the brief and pool. Collect recurring terms, contested terms and terms the
questions keep addressing. Prefer terms whose sources disagree about meaning or
scope. Keep the list small enough to prune (a few dozen at most).

### 3. Enumerate senses

For each candidate term, list the distinct senses the sources actually use.
A term with one sense may keep one. A contested term should split:

- `label`: a short unique name for the sense within the term.
- `gloss`: at most six words, for the diagram.
- `sense`: one or two clauses saying what the term means in this sense.
- `period` (optional): the historical period or stage this sense belongs to.
- `disambiguation` (optional): how to tell this sense from its siblings.

### 4. Propose relation hints

Draft links between terms using only the closed predicate set above. Each link
needs `from`, `predicate`, `to` and a one-sentence `why` that states the claim,
not the category. `from` and `to` name terms in the document (by slug or term).

### 5. Prune and check coverage

- Drop terms and senses the sources do not support.
- Drop relations that restate a term or add no claim.
- Check that the vocabulary covers the sense splits and periods the target
  questions turn on.
- Check sizes: keep the whole file reviewable and the matched candidates
  bounded (the planner sees at most a handful of matching terms).

### 6. Validate and load

Write the file as JSON, YAML or JSONL. The document shape is:

```json
{
  "terms": [
    {"slug": "example-term", "term": "Example Term", "kind": "concept",
     "senses": [
       {"label": "first sense", "gloss": "short label", "sense": "what it means here",
        "period": "if any", "disambiguation": "how to tell it apart"}
     ]}
  ],
  "relations": [
    {"from": "example-term", "predicate": "mediates", "to": "other-term", "why": "one sentence claim"}
  ]
}
```

`kind` is one of `concept`, `period`, `actor`, `place`, `work`. Slugs are
lowercase letters, digits, `-` or `_`. Length caps are enforced: slug 80, term
120, label 160, gloss 300, sense 1200, period 300, disambiguation 500, why 400
runes. Sense labels must be unique per term.

Load it with the CLI:

```bash
tributary-cli vocabulary import <path>
```

Import is idempotent by slug: re-importing a slug replaces its senses and
outgoing relations. With `research.vocabulary` off, or with no matching rows,
planning is unchanged.

## Paired evaluation

Measure the vocabulary's effect honestly. Run the same questions, methods and
models twice: once with `research.vocabulary: false` (empty) and once with it
`true` and the vocabulary loaded, under one explicit cost cap. Compare the two
reports with `tributary-cli eval compare` and the paired vocabulary report.

- Report per-question outcomes, the plan concepts/senses/relations each arm
  produced, and whether the vocabulary changed them (for example a sense split).
- **Say "inconclusive" on a small or overlapping sample.** A difference within
  run-to-run variance is not an effect; a paired sample with too few common
  questions cannot show one.
- Do not claim the vocabulary fixed a reported-speech clash or a
  citation-span mismatch; those are separate checks.
- Build a runnable seed set from the collections and pool with the CLI:

  ```bash
  tributary-cli vocabulary eval-set --collections <brief.json> --suggestions <snapshot.json> --out <gitignored-set.yaml>
  ```

## Skill checklist

- [ ] Brief/snapshot is gitignored and keyed by corpus fingerprint.
- [ ] Every sense has a unique label and a sense sentence.
- [ ] Every relation predicate is in the closed set and has a `why`.
- [ ] No domain term, author, work or corpus name is in a tracked file.
- [ ] Import validated and loaded idempotently.
- [ ] Any paid run stated a cap first and recorded its balance delta.
- [ ] The paired report states the measured delta or says "inconclusive".

## Common rationalizations

| Excuse | Required action |
| ------ | --------------- |
| "A few illustrative terms in the prompt will help the planner." | The vocabulary is data, not prompt prose. Keep every term in the gitignored file and load it with `tributary-cli vocabulary import`. |
| "One sense per term is simpler." | A contested term that sources read differently gets one sense per reading; check the sources before collapsing a split. |
| "The predicate is close enough to `mediates`." | Use only the closed predicate set. A relation that needs a new predicate is dropped or reworded, not forced. |
| "The sample is small but the delta looks positive." | Say "inconclusive" when the paired sample is small or the arms overlap within variance. |
| "The eval run was cheap, I'll skip the cap." | State the cap and the estimated spend before any paid call, and record the provider balance delta afterwards. |
| "I'll record the plan concepts by eye." | Run the paired comparison and the vocabulary report; the recorded change comes from the tool output. |

## Red flags

- A domain term, author, work, period or corpus name in a tracked file
- A relation whose predicate is outside the closed set, or whose `why` is empty or a category
- A sense that is a dictionary gloss rather than how the sources use the term
- A paid call with no stated cap or with no recorded balance delta
- A "before/after" table produced without the paired comparison
- A sense label duplicated within one term

## Under pressure

- "Just write the vocabulary into the prompt so it always applies." → It stays in Postgres and reaches the planner only when `research.vocabulary` is on and rows match.
- "Pad the relation graph to look complete." → Drop unsupported relations; a small graph the sources support beats a padded one.
- "Call the result positive, the operator wants a win." → Report the measured delta or "inconclusive", whichever the paired run supports.

## Verification

- [ ] The authored file validates and imports idempotently with `tributary-cli vocabulary import`
- [ ] No domain content appears in any tracked file (`make check-private-terms`)
- [ ] Every sense has a unique label and every relation uses a closed-set predicate with a non-empty `why`
- [ ] Any paid run has its cap, estimated spend and recorded balance delta under the gitignored eval path
- [ ] The paired comparison either shows a measured delta or states "inconclusive"
