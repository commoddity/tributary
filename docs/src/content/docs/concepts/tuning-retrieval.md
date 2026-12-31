---
title: Tuning a retrieval pipeline
description: What was measured about context budget, diversity caps and query phrasing, and what turned out not to matter.
---

# Tuning a retrieval pipeline

This page records measurements taken on a real corpus of about 4,600 documents and
68,000 chunks. The numbers are from one question set of eight questions, so they are
**directional rather than conclusive**. What makes them worth writing down is that
three widely-assumed levers turned out to make no difference, and a fourth — query
phrasing — turned out to matter a great deal.

If you are tuning Tributary on your own corpus, this page tells you where to start
and, more usefully, where not to.

## Measure before you tune

Everything below came from `tributary-cli eval run --retrieval-only`, which uses no model
calls beyond the query embedding. Retrieval scoring is cheap and deterministic, so
there is no reason to tune by impression.

```bash
go -C backend run ./cmd/tributary-cli eval run --set your-set.yaml --retrieval-only
```

The report shows recall at 5, 10 and 20, nDCG@10 and MRR, broken down by question
class and kind, plus **the documents each search actually returned**. That last
section is the one that produces a diagnosis rather than a score.

## Three levers that did nothing

### Context budget — measured across 20 questions

Two runs of the identical 20-question set, differing only in
`chat.context_budget_tokens`:

| Budget | Judged dimensions passed | Cost | Cost per question |
| --- | --- | --- | --- |
| 16,000 | **82 / 134 (61%)** | **$0.1218** | $0.0061 |
| 64,000 | 74 / 134 (55%) | $0.2090 | $0.0105 |

The smaller budget scored **higher** at **42% lower cost**. Retrieval metrics were
identical at both settings, so the difference is not retrieval: the larger budget
admitted loosely relevant passages that answers then cited for claims those passages
did not support.

**Superseded 2026-12-31.** The measurements below compared expanded sections at
different budgets on a whole-corpus question, which is not the passage set a report
follow-up uses. A later paired run on a report follow-up, with an independent judge,
found the parent-section arm decisively better and the budget was never the binding
constraint: at 64,000 nothing was omitted, while the candidate pool was capped. The
default is now 200,000, with `search.keep` 20 and `search.max_per_document` 8. The
history below is kept as the record of what that earlier experiment measured.

#### Why the budget mattered at all

`chat.context_budget_tokens` defaults to 64,000. On this corpus a single grounded
question assembled **61,431 tokens across 8 passages**, because a hit expands to its
whole *section* and sections averaged 3,227 tokens (maximum 245,713).

Lowering the budget to 16,000 changed retrieval **not at all**, and in a judged run
scored marginally higher at 33% lower cost.

If your answers feel slow or expensive, this is the first thing to measure.

### The per-document diversity cap

`search.max_per_document` limits how many passages one document contributes. It is
often blamed when a single long work crowds out everything else. Measured at 1, 2 and
3, recall@5 was **identical** at all three settings.

The reason is visible in the ranking: the top twelve results were ten different
documents. Diversity was never the binding constraint.

### Fusion weighting

`search.rrf_k` damps the top of each ranked list before fusion. At 60 and at 10,
recall@5 was **identical**. Raising or lowering it cannot surface a document that the
candidate pool never ranked highly in the first place.

## The lever that worked: query phrasing

The same eight questions were rephrased as keyword lists — same ids, same gold, only
the wording changed:

| Phrasing | recall@5 | nDCG@10 | MRR |
| --- | --- | --- | --- |
| Full question sentences | 0.714 | 0.747 | 0.857 |
| Keyword forms | **0.857** | **0.857** | **0.929** |

The gain concentrated in exactly two questions, both of which ask about the relation
between two works. A question phrased as *"how does the argument that X connect to the
argument that Y"* is dominated by connective vocabulary that matches hundreds of
documents, diluting the terms that identify the second source.

A direct query-construction test showed the effect plainly. One gold document that
the full question never surfaced ranked:

| Query | Rank of the document |
| --- | --- |
| `dollar financialisation money form value` | 1 |
| `money material representation social relation` | 3 |
| The full question sentence | 21 |

### Where the current pipeline sits

Three numbers on the same 20 questions, all measuring the same thing:

| Path | recall@5 |
| --- | --- |
| The raw question, retrieval-only | 0.812 |
| The chat path, which adds model-authored rewrites | **0.844** |
| Keyword forms of the same questions | **0.969** |

So the existing rewrite step helped a little — 0.812 to 0.844.

### What changed, and what it was worth

Three changes were made, all in how a question becomes a query:

- **Rewrites lead, the question follows.** Fusion merges several ranked lists, so the
  list built from rewritten terms now outranks the one built from the question's
  prose. The question is still searched as a fallback.
- **A rewrite with no discriminating term is dropped.** A query made only of function
  words matches nearly every document. One measured example: a gold document ranked
  21st for the full question but 1st for its content terms.
- **`chat_understand` v2** now asks for content terms explicitly, forbids
  interrogative scaffolding, and asks for one rewrite per side of a comparison
  question, because a single rewrite containing everything tends to retrieve whichever
  half has more distinctive vocabulary.

Measured, on 40 questions:

| Metric | Before | After |
| --- | --- | --- |
| Chat-path recall@5 | 0.844 | **0.850** |
| Judged dimensions | — | 169/268 (63%) |

**A caution about set size.** On a 20-question subset the same change appeared to lift
recall from 0.812 to 0.875 — around +0.16. At 40 questions it is +0.03. The change is
real and worth keeping, but the smaller set overstated it fivefold. Measured effects
below about 40 questions are not trustworthy, including in this page.

**The fix is in how a question becomes a query**, not in the index or the ranking.

## What this implies for answers

Retrieval quality and answer quality are separate measurements, and a judged run
should report both. In the same set:

```
retrieval recall@5 = 0.714    judged = 59% of 56 verdicts
```

Failures by dimension, over eight questions:

| Dimension | Failed on |
| --- | --- |
| faithfulness | 7 of 8 |
| citation precision | 7 of 8 |
| attribution correctness | 4 |
| completeness | 3 |
| citation mechanics | 2 |

Faithfulness and citation precision dominate. That is the model asserting things its
supplied passages do not support — a different fault from failing to retrieve, and one
that needs a different fix.

There was also an inverse relationship worth knowing about:

| Passages supplied | Average score |
| --- | --- |
| 3 passages | 5.3 / 7 |
| 9–11 passages | 3.0 / 7 |

**Supplying more passages made answers less faithful.** A large context budget can
hurt: it fills the prompt with loosely relevant material that the answer then cites
for claims it does not support.

## Where to start on your corpus

1. Build a question set from documents you have read, with gold verified to exist.
2. Run `--retrieval-only` and read the per-question rankings, not only the scores.
3. If a gold document is missing from the results, test the same question as a
   keyword list. If keywords find it, the problem is query construction.
4. Only then consider retrieval parameters.
5. For answer quality, run a judged pass and look at which dimensions fail. Faithfulness
   failing everywhere is a prompt and citation problem, not a retrieval one.
