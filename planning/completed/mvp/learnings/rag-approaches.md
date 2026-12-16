# RAG approaches: what the literature claims, and what held up

**Purpose.** A reference for building RAG systems, assembled from six sources read in full
during F08. Written to be re-read rather than skimmed: every claim carries its number, and
where the sources disagree with each other, both are recorded.

**Sources read (2026-12-09):**

| Short name | What it is |
| --- | --- |
| Ferrazzi et al., *Is Agentic RAG worth it?* | arXiv 2601.07711v2, LREC 2026 Industry track. Four-dataset experiment. |
| Qian et al., *VeriCite* | SIGIR-AP 2025, arXiv 2510.11394v1. Citation verification pipeline. |
| Rubrex, *RAG citations* | Industry briefing on three 2026 attribution preprints. |
| *Inherently Unstable* | Practitioner write-up; its payload is a determinism POC. |
| Skipper Soft, *Architecting Verification* | CTO thought-leadership on evaluation gating. |
| Master of Code, *RAG Chunking Strategies* | Secondary survey citing Anthropic and Chroma measurements. |

**How to read the strength of a claim.** The two arXiv papers are experiments with ablations.
Rubrex is a summary of preprints its authors do not claim to have reproduced. The chunking
survey aggregates other people's numbers. Where a number comes from a commercial blog's own
test, it is a single-vendor result and is marked as such.

---

## 1. The three paradigms, and what separates them

**Naïve RAG** is a retriever and a generator. Take top-k chunks, concatenate, answer.

**Enhanced RAG** adds fixed modules, each patching a known weakness: a router that decides
whether retrieval is needed at all, a query rewriter, a reranker.

**Agentic RAG** replaces the fixed sequence with an LLM deciding what to do next. It can skip
retrieval, rewrite, retrieve again, or answer directly.

The distinction that matters in practice is not "does it use tools" but **who decides the
control flow**. Enhanced RAG has one path; Agentic RAG has a policy.

---

## 2. Where each wins: the four measured dimensions

Ferrazzi et al. isolate four weaknesses of naïve RAG and compare one implementation of each
paradigm per weakness. This is unusually clean experimental design because each dimension is
tested separately rather than as one aggregate score.

### 2.1 User intent: should we retrieve at all?

| Dataset | Domain | Naïve | Enhanced (semantic router) | Agentic |
| --- | --- | --- | --- | --- |
| FIQA | Finance QA | 66.7 F1 | 95.7 | **98.8** |
| CQADupStack-EN | Grammar forum | 66.7 | 96.6 | **99.8** |
| FEVER | Wikipedia claim verification | 66.7 | **87.9** | 64.6 |

Agentic wins where the domain is well-defined. On FEVER it collapses to **49.3 recall** —
it retrieves when it should not, because "is this claim checkable from the corpus" is a much
fuzzier boundary than "is this a finance question".

**The transferable finding:** a router trained on labelled examples beats an agent when the
in-scope/out-of-scope boundary is unclear. Agentic routing is not strictly better; it is
better where the boundary is crisp enough for the model to infer it unaided.

### 2.2 Query rewriting: does rewriting help, and who should decide?

| Setting | FIQA | NQ | FEVER | CQAD | Average |
| --- | --- | --- | --- | --- | --- |
| Naïve (no rewrite) | 45.3 | 43.7 | 66.2 | 45.8 | 50.3 |
| Enhanced (forced HyDE) | 43.5 | 43.9 | 81.1 | 42.8 | 52.8 |
| Agentic (adaptive) | 43.2 | **51.7** | **83.1** | 44.3 | **55.6** |

NDCG@10. Two findings:

- Rewriting helps most where the query is furthest from document form. FEVER statements
  ("the Eiffel Tower is in Berlin") are nothing like the prose that supports them, so the gain
  is +17 points. On FIQA, where queries are already finance questions, forced rewriting
  *hurts* slightly (45.3 → 43.5).
- **Forcing a rewrite is worse than deciding whether to rewrite.** Enhanced is forced; Agentic
  chooses. The adaptive arm wins on average by 2.8 points and by 7.8 on the open-domain set.

**HyDE** (Gao et al. 2023, cited throughout) is the standard method: ask the model to write a
hypothetical answer passage, embed *that* instead of the question. The mechanism is a form
match — a short question and a long chunk embed badly because they are different kinds of
text, so you manufacture a document-shaped query.

### 2.3 Document refinement: does iterating retrieval help?

This is the paper's most useful negative result.

Enhanced RAG with an ELECTRA cross-encoder reranker: 48.0 → 49.5 NDCG@10 (with rewriting).
Agentic RAG, allowed to re-retrieve as often as it liked: **43.9**. Lower than naïve RAG's
45.5 in the same table.

The mechanism, stated plainly in the paper:

> In those cases in which the agent decided to perform again the retrieval (10% of the times),
> 53% of the retrieved documents remain the same.

And: *"once the model has taken a decision, it is not likely to reconsider it."*

**The lesson:** an agent that re-retrieves is mostly re-running the same query and getting
overlapping results. Reranking a wider candidate set beats asking again. If you have one
retrieval budget to spend, spend it on a better ranker, not on more rounds.

**This is also the result that most needs checking against your own measurements.** See
section 8, where it did not transfer.

### 2.4 Generator size: does the bigger model help?

Four Qwen3 sizes (0.6B, 4B, 8B, 32B), judged by an LLM. **Both paradigms improve at the same
rate** as the model grows. There is no interaction: the architecture does not compensate for a
weak generator, and a strong generator does not remove the need for the architecture.

### 2.5 The cost of agentic

| Ratio (Agentic / Enhanced) | Input tokens | Output tokens | Wall time |
| --- | --- | --- | --- |
| Average | **3.3×** | **1.9×** | **1.5×** |
| Worst cell | 3.9× | 1.8× | 2.3× |

Where Enhanced RAG's latency actually goes: **45–50% answer generation, ~the same on query
rewriting, 0–5% retrieval, 0–2% reranking.** The LLM calls dominate; optimising the retriever
is optimising the small part.

**The paper's own conclusion is a synthesis, not a winner:** use agentic for routing and
adaptive rewriting, but keep an explicit reranking step inside the agentic pipeline.

---

## 3. Retrieval: what actually breaks, and the standard fix

### 3.1 Two failure modes that need each other

- **Dense (vector) search** is strong on meaning, weak on exact tokens: error codes, acronyms,
  proper nouns, product IDs. It will return a semantically adjacent document when the exact
  string was what mattered.
- **Sparse (BM25) search** is strong on exact tokens, weak on paraphrase. It returns a document
  for a term-heavy query that mentions the term but never makes the argument.

**Hybrid search** runs both and merges. The standard merge is **Reciprocal Rank Fusion**:
`score = Σ 1/(k + rank)` over each list, with k typically 60. RRF compares *rankings*, not
scores, which sidesteps the fact that BM25 and cosine similarity are on incomparable scales.

Measured contribution, in the order the sources give it (Master of Code, citing Anthropic):

| Change | Miss rate |
| --- | --- |
| Baseline dense retrieval | 5.7% |
| + contextual chunk headers (a note saying where the chunk came from) | 3.7% |
| + exact-word (BM25) matching | 2.9% |
| + a second-pass reranker | **1.9%** |

Each step is a third-to-a-half reduction. None of them is exotic; the sequence is the
standard stack.

### 3.2 Oversampling, then reranking

Retrieve wide (top 50–100 per method), fuse, then let a **cross-encoder reranker** cut to the
handful the generator reads. The cross-encoder is more accurate than the embedding dot-product
because it sees query and document together rather than comparing two independent vectors.

The cost is latency, not quality. Measured in this project: ~1.8 s per rerank call, 185 s
across 102 calls for a six-question set.

**Anthropic's configuration** (cited by the survey): fetch 150 candidates, rerank, pass the
best 20. Note that 20 is *more* context than most tutorials suggest and still narrower than
the 150 fetched.

### 3.3 The context-window question

Google DeepMind (cited in the survey) found that models with very long context beat RAG on
answer quality *when given enough resources* — but RAG is far cheaper. Routing each query to
whichever is cheaper for that query cut cost 65% for one model and 39% for another.

There is also a floor: Anthropic's guidance is that a knowledge base under ~200,000 tokens
(about 500 pages) can go straight into the prompt with no retrieval at all. Below that size,
building a retrieval system is the more expensive choice.

### 3.4 Lost in the middle

Models answer worse when the key passage sits in the middle of a long input. Doubling the
document count (20 → 50) helped only slightly. This is why "retrieve more" is not a fix for
"the answer missed something", and why reranking to a smaller, better-ordered set usually
beats widening k.

---

## 4. Chunking: the literature contradicts itself, and that is the finding

### 4.1 The evidence genuinely disagrees

| Study | Winner | Setting |
| --- | --- | --- |
| Shaukat et al. (36 strategies × 6 subjects × 5 embedders) | **Paragraph grouping**, mean nDCG@5 ≈ 0.459 | Fixed-size scored under 0.244 |
| Chroma | **200 tokens, no overlap** — 88.1 recall / 7.0 precision | vs 800/400 at 85.4 recall / 1.5 precision |
| NVIDIA | **1,024 tokens** on financial questions, 512 on earnings reports | Best size varied by dataset |
| El Bachyr et al. | **Sentence-based** near-optimal and cheap; recursive smallest index (~2 chunks/page) | Semantic chunking trailed by 0.045 MRR |

Four credible studies, four different answers. The honest conclusion is the survey's own:
**no single size wins; test your own corpus.** Any article that names a universal best chunk
size is overstating its evidence.

### 4.2 What the strategies preserve

| Strategy | Preserves | Cost | Fails when |
| --- | --- | --- | --- |
| Fixed-size | Nothing but length | Cheapest | Documents have structure |
| Recursive | Paragraphs, then sentences | Low | Tables must stay whole |
| Sentence-based | Sentence boundaries | Low | Answers span many sentences |
| Paragraph-based | Whole arguments | Low | No paragraph breaks (verse, transcripts) |
| Semantic | Topic shifts | Medium | Rarely beats sentence splitting |
| Structure-aware | Author's own sections | Medium | The format has no structure |
| Parent-child | Both precision and context | High (two indexes) | — |
| LLM/agentic chunking | Whatever the model decides | Highest (model calls at ingest) | Small collections only |

### 4.3 Contextual chunking beats overlap

Two different attempts to solve "a chunk loses its context":

- **Overlap** repeats the tail of the previous chunk. Costs index size, and repeats text
  without saying what the chunk is about.
- **Contextual chunking** prepends a short note, written with the whole document in view,
  saying where this chunk sits and what it argues. Anthropic measured 50–100 token notes
  cutting misses from 5.7% to 3.7%.

**Overlap percentages** if you use it: test 10–25% first. El Bachyr found 25% best (0.658 vs
0.647 at 50%, where stored data doubled); NVIDIA found 15% best of the three it tried.

### 4.4 The cost formula

`chunks = tokens ÷ (chunk size − overlap)`

Verified against Microsoft's measurement for a 200-page PDF: 2,000-character chunks with 500
repeated gives 113 chunks versus 85 without, a ratio of 1.33 — which the formula predicts.

Consequence: OpenAI's default 800/400 overlap embeds **every token twice**. On a 10M-token
corpus that is $0.40 instead of $0.20 on a small embedding model. The fees are small; the
lesson is that a default can double your ingest cost for no measured benefit.

---

## 5. Attribution: the part most systems get wrong cheaply

### 5.1 Two ways to attach a citation

- **Intrinsic** — the generator writes the marker as it writes the text. Requires fine-tuning
  on annotated data, or few-shot examples that generalise poorly.
- **Extrinsic** — generate first, match citations afterwards by similarity (BLEU/ROUGE) or
  entailment (NLI).

The problem with post-hoc similarity matching is threshold selection: too loose and it cites
anything, too tight and it cites nothing. The problem with post-hoc NLI is that it handles one
premise per claim badly when a claim needs two sources.

### 5.2 Pre-attribution: attach at extraction, not at writing

VeriCite's central design decision, and the one worth stealing. Three stages:

1. **Draft** an answer from all passages, with citations.
2. **Extract per-passage evidence**: for each passage, generate the statements *that passage*
   supports, and verify each with NLI. Verified statements keep the marker of the passage they
   came from.
3. **Refine**: the model reorganises, deduplicates and merges. It is a *synthesis engine* over
   pre-verified, pre-attributed statements, not a writer who must also decide attribution.

The point: **the mark is attached where the evidence was found**, so the final writer reuses a
correct marker rather than guessing one. This decouples attribution from generation.

### 5.3 Correctness and citation quality are near-orthogonal

VeriCite's ablation on ASQA (Llama3-8B):

| Variant | Answer correctness (EM) | Citation F1 |
| --- | --- | --- |
| Full VeriCite | 41.63 | **77.73** |
| without initial answer | 39.24 | 73.55 |
| without evidence selection | 38.57 | 75.43 |
| **without NLI verification** | **41.59** | **68.91** |

Removing verification changes correctness by **0.04** — noise — while citation F1 falls **8.8
points**. This is the single most useful number in the paper for anyone planning work:

> **Fixing your citation quality will not fix your answer correctness, and vice versa.** They
> are separate bugs with separate fixes, and a system can be right and mis-cite at the same
> time.

### 5.4 Which verifier

| Verifier | EM | Citation F1 |
| --- | --- | --- |
| NLI model (TRUE, 2022) | 36.88 | **80.05** |
| Llama3-8B (same model that generated) | 35.75 | 73.01 |
| DeepSeek-R1 (frontier) | **37.04** | 79.22 |

**Self-verification by the generating model is the worst option.** This is intuitive in
hindsight: a model checking its own output shares its own blind spot. The frontier model
matched the small NLI model on quality at far higher cost. The recommendation is a small
dedicated entailment model — cheap, independent, reproducible.

### 5.5 Three questions, not one

Rubrex's taxonomy, and the clearest framing of what "citation quality" means:

| Question | Answerable from the transcript? |
| --- | --- |
| **Support** — does the cited text justify the claim? | Yes |
| **Coverage** — do the material claims have citations at all? | Yes |
| **Causal faithfulness** — did the source actually influence the answer? | **No** |

The third requires intervention: remove or alter a supporting passage and see whether the
answer changes. Even then it is not conclusive, because other passages or prior knowledge may
support the same claim.

**A working link is not evidence.** A URL that resolves proves the document exists, not that
it says what the claim says.

### 5.6 Claim-level labelling

Label each claim `supported` / `contradicted` / `insufficient` / `not assessable`, and keep
enough surrounding text that an isolated phrase is not accepted as proof. Note the distinction
that matters in a corpus with commentary:

> An unsupported claim and a claim supported by an unreliable or outdated source are different
> failures. Report them separately.

---

## 6. Evaluation: measuring without fooling yourself

### 6.1 The RAG triad, and the metrics that localise a failure

Two metrics for retrieval, two for generation:

| Metric | Question | Points at |
| --- | --- | --- |
| **Context relevance** | Does the retrieved context contain enough to answer? | Embedder, chunking, corpus gap |
| **Chunk relevance** | Which specific chunks help? (binary, lenient) | Which chunks to cut from top-k |
| **Context adherence** | Is every claim in the response grounded in context? | Hallucination; alert on this |
| **Completeness** | Was the relevant context actually used? | Prompt, context ordering |

Context adherence is precision; completeness is recall. Both are needed — a response can be
perfectly grounded and still miss most of what was asked.

**The diagnostic value is in ruling things out.** The survey's worked example: one of three
retrieved chunks was relevant, adherence was low, and the conclusion was *"the LLM is not the
bottleneck, and neither is the prompt — two-thirds of the retrieved context is irrelevant."*
That conclusion is only reachable because retrieval and generation were measured separately.

### 6.2 The seven failure modes

Worth memorising, because the fixes have nothing in common:

| # | Failure | Where it lives |
| --- | --- | --- |
| FP1 | Missing content — the corpus cannot answer | Corpus |
| FP2 | The right document ranked too low | Retrieval / ranking |
| FP3 | Retrieved but never reached the generator | Context assembly, truncation |
| FP4 | In the context but not extracted | Prompt, noise |
| FP5 | Wrong format for the request | Prompt |
| FP6 | Wrong level of detail | Prompt |
| FP7 | Incomplete despite the context holding it | Prompt, context ordering |

**FP1–FP3 are retrieval. FP4–FP7 are generation.** Deciding which side of that line a failure
is on is the first diagnostic step, because the remedies are disjoint.

### 6.3 Judge bias

Two documented biases:

- **Position bias** — favouring what appears at the start or end of the context.
- **Verbosity bias** — rating longer, more formatted answers higher regardless of accuracy.

Mitigation with evidence behind it: **force a reasoning block before the score.** Chain-of-
thought in the judge "drastically reduces verbosity and position bias."

### 6.4 The economics of judging

- Never in the critical path. A judge call takes 1–5 s; adding that to a user's wait is not
  acceptable.
- Sample rather than score everything (5–10% of production traffic is the suggested rate).
- Judging 100,000 queries monthly with a frontier model costs thousands of dollars. Smaller
  specialised models reduce that by ~90% while keeping >85% correlation with human judgement.

### 6.5 The trap: hard thresholds

The same source that recommends forced reasoning also recommends gates like
`faithfulness >= 0.90` that fail a build.

**That advice needs a precondition: a measured noise floor.** If the same configuration scores
0.77 and 0.98 on identical inputs, a 0.90 gate fires on sampling luck. A threshold is only
meaningful once you know how much the metric moves when nothing changed. Measure the spread
first; set the gate from the spread, not from ambition.

---

## 7. Determinism: why "temperature 0" is not determinism

Five sources of run-to-run variation, and only one is sampling:

1. **ANN approximation** — HNSW and IVF are approximate by design. Results shift when top-k
   changes, the index is rebuilt, documents are added, or embeddings drift.
2. **Context construction** — chunk order, noise placement, truncation and formatting change
   attention even when the chunk set is identical.
3. **Sampling and inference noise** — logit micro-drift, hardware and batch variation persist
   **at temperature 0**. Determinism is not guaranteed by the prompt looking deterministic.
4. **Planner amplification** — a tiny change in an intermediate result cascades into a
   different plan, which is a different execution path. The butterfly effect is the mechanism
   by which a 1% input change becomes a 40% output change.
5. **No explicit state machine** — state lives in the prompt, so it cannot be inspected,
   replayed or audited.

**The architectural claim worth taking seriously:** *"If you cannot replay a run, you cannot
trust the system."* Reproducibility is a product property, not a research nicety — and the
prescription is that agents should *"behave more like compilers and less like improvisational
actors."*

**A caution on that framing.** A deterministic execution graph guarantees the same *path*, not
the same *quality*. For a research system whose value is argumentative judgement, a fixed path
can remove the variation that produces good work as easily as the variation that produces bad
work. Determinism is a means, not the goal.

---

## 8. When published advice did not transfer

This section is the most useful one for anyone reusing this document, because the temptation
is to adopt findings that were measured on a different problem.

### 8.1 "Reranking is where the win is" — did not replicate

The paper's result is clear: reranking gave +1.5 to +4.5 NDCG@10, while agentic re-retrieval
gave nothing.

Measured on this project's own system, paired across six questions:

- Mean judged-score delta: **+0.067**
- 95% CI: **−6.8% to +20.2%**, t = 0.97
- Correlation between starting score and delta: **−1.00** — weak questions improved, strong
  ones declined. That is regression to the mean, not an effect.
- Cost: +31 s per question.

**Why the difference.** The paper benchmarks against **gold-document ground truth**; it can
measure whether the right document moved up. A rubric judge measures whether the *report read
better*, which is a different and noisier question. Where you have ground truth, reranking's
ranking improvement is real. Where you have a judged rubric, it may be invisible.

**The transferable rule:** a retrieval metric can improve measurably while the output quality
does not move. Measure the thing you care about.

### 8.2 "Hard CI thresholds" — wrong without a noise floor

Covered in 6.5. The published gate assumes a stable metric.

### 8.3 "Fixed planner templates" — contradicted by a neighbouring result

The determinism argument implies constraining the planner. But the *same* experiment paper
finds **adaptive** decomposition beats fixed decomposition by 2.8 points, and that the win
concentrates exactly where the domain is open-ended.

Both can be true: template the *routing*, keep the *decomposition* adaptive. The mistake is
applying a routing result to a planning problem.

### 8.4 "NLI-verify every claim" — the right tool for a different defect

VeriCite verifies **entailment**: does this text follow from that passage? A small NLI model
cannot check **provenance**: was this passage authored by the work the paragraph names? The
premise does not contain its own metadata.

If your citation failures are "the quoted sentence does not support the claim", NLI helps. If
they are "this passage is from a different work than the one credited", NLI cannot see the
problem and the fix is showing the writer the metadata.

### 8.5 "Just increase k" — contradicted by lost-in-the-middle

More context is not monotonic. Key passages in the middle of a long context get less
attention, and 50 documents beat 20 only slightly. Rerank to a narrow, well-ordered set.

---

## 9. Choosing a design

| If your situation is… | Start with | Avoid |
| --- | --- | --- |
| Corpus < 200k tokens | No retrieval; long-context prompt | Building a pipeline for 500 pages |
| Narrow, well-defined domain | Agentic routing is safe | Over-engineering a router |
| Broad or fuzzy domain | Classifier router with labelled examples | Letting an agent decide scope |
| Queries unlike your documents | Adaptive query rewriting (HyDE) | Forced rewriting |
| You can measure ranking | Retrieve wide, rerank hard | Iterating retrieval rounds |
| You can only measure output quality | Small, well-ordered context | Assuming rerank gains will show |
| Claims must be checkable | Pre-attribute at extraction; verify with NLI | Post-hoc similarity matching |
| Need auditability | Explicit state, replayable traces | Prompt-resident state |
| Tight budget | Hybrid + rerank; skip the agent | Agentic loops (3.3× input tokens) |

---

## 10. Glossary

| Term | Meaning | Reading |
| --- | --- | --- |
| **Naïve RAG** | Retriever plus generator, fixed top-k | [Lewis et al. 2020](https://arxiv.org/abs/2005.11401) |
| **Enhanced RAG** | Naïve plus fixed modules (router, rewriter, reranker) | [Huang & Huang 2024](https://arxiv.org/abs/2404.10981) |
| **Agentic RAG** | An LLM decides the control flow | [ReAct](https://arxiv.org/abs/2210.03629) |
| **HyDE** | Embed a hypothetical answer instead of the question | [Gao et al. 2023](https://arxiv.org/abs/2212.10496) |
| **RRF** | Merge ranked lists by `Σ 1/(k+rank)` | [Cormack et al. 2009](https://plg.uwaterloo.ca/~gvcormac/cormacksigir09-rrf.pdf) |
| **BM25** | Sparse lexical ranking; strong on exact terms | [BM25](https://en.wikipedia.org/wiki/Okapi_BM25) |
| **Cross-encoder** | Scores query and document together; accurate but slow | [Cross-encoder](https://www.sbert.net/examples/applications/cross-encoder/README.html) |
| **nDCG@k** | Ranking quality against an ideal order | [nDCG](https://en.wikipedia.org/wiki/Discounted_cumulative_gain) |
| **NLI** | Natural language inference: entailment, contradiction, neutral | [NLI](https://en.wikipedia.org/wiki/Textual_entailment) |
| **TRUE** | Small NLI model used by VeriCite for verification | [Honovich et al. 2022](https://arxiv.org/abs/2204.04991) |
| **Parent-child chunking** | Search small chunks, supply the larger parent | — |
| **Contextual chunking** | Prepend a document-aware note before embedding | — |
| **Lost in the middle** | Long contexts are read unevenly | [Liu et al. 2023](https://arxiv.org/abs/2307.03172) |
| **LLM-as-judge** | A model scores output against a rubric | [Zheng et al. 2023](https://arxiv.org/abs/2306.05685) |
| **ANN** | Approximate nearest neighbour; fast, not exact | [ANN](https://en.wikipedia.org/wiki/Nearest_neighbor_search) |
| **Noise floor** | How much a metric moves when nothing changed | [Statistical noise](https://en.wikipedia.org/wiki/Statistical_noise) |

---

## 11. The five sentences worth remembering

1. **Adaptive beats fixed for rewriting; explicit reranking beats agentic iteration.** The
   agent is not the upgrade — the reranker is.
2. **Correctness and citation quality are orthogonal.** Verifying citations improved F1 by 8.8
   and correctness by 0.04.
3. **A working link is not evidence.** Support, coverage and causal use are three questions.
4. **Measure the noise floor before setting a threshold.** Otherwise the gate fires on luck.
5. **Check whether a finding was measured on your problem.** Gold-document ranking gains do
   not necessarily survive a rubric judge.
