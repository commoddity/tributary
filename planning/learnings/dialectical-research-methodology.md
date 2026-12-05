# Dialectical-research methodology: findings and application to Tributary

**Sources:** A published account of a dialectical research system over a theory-heavy corpus
(institute publication, 2026), read 2026-12-03. The URL is kept out of this file because the
project name is on the private-term list; ask the operator for the link.
**Assessed against:** `internal/chat`, `internal/reading`, `internal/policy`, `prompts/`, and
`planning/intents/F03.md`, `F06.md`, `F07.md`, `F08.md` at `6faded2`.

This note is the record of the assessment. The binding decisions live in `planning/intents/F07.md`
(D11–D16) and `F08.md`; this file explains *why* they say what they say.

## Why the methodology matters here

The reference system is built on a corpus with the same shape as this one: a large, theory-heavy body of work
where the categories are dialectical rather than definitional, and where "which formulation, from
which work, under which conditions" is part of the claim. Its central finding is a warning:

> The problem was not retrieval but interpretation. Pulled out of the surrounding scholarship, an
> isolated passage of Marx leaves even a capable model reasoning from first principles rather than
> from the established understanding of what the passage means.

That is the failure mode a retrieval-only system cannot see, because the retrieval looks correct.
Its first experiments "retrieved the correct passages from the correct texts, and the human experts
still rated the answers as shoddy and careless".

## The four requirements the reference system names

1. **Faithful retrieval of originals**, not paraphrase, with chapter and section identified.
2. **A dialectical, historically aware analytical scaffold** before searching: which categories are
   in play, how they relate, which formulations are foundational, which extend or revise them.
3. **Interpretation anchored in established scholarship**, so a passage is read the way the field
   reads it.
4. **Traceable, section-level citation** in the output.

And one explicit non-requirement, which matters as much as the four:

> The goal is not to turn every sentence into a forensic fact-check [...] but to give the researcher
> a rigorously sourced foundation for deep, dialectical thinking.

So the reference system is *not* the "cite every sentence or refuse" contract. In one respect
Tributary's current quick-chat prompt is stricter than it.

## How the code measured against it

| Reference practice | Tributary at `6faded2` | Verdict |
| --- | --- | --- |
| Faithful retrieval of originals | `Passage.Text` from the stored span; never model prose | aligned |
| Section-level citation chain | `Locator`, `SectionPath`, char offsets, deep links | **stronger** |
| Citations born from retrieval | `chat.Verify` substring-checks the quote against the passage | **strong** |
| Chunks as pointers, read the whole section | `reading.Select`, capped at `MaxTokens = 4000` | **partly — truncates typical chapters** |
| Dialectical skeleton before search | absent in chat; planned in F07 | absent |
| Typed graph, periods, split senses | deferred | absent |
| Expert method documents | planned (F07 D3) but not reaching chat | absent |
| Human checkpoint | planned (F07 D5) | absent |
| Contradictions held open | prompt instruction only | prompt-only |
| **Interpretation from scholarship, not face value** | **nothing** | **biggest gap** |
| Self-review loop | planned (F07 D8) | absent |

### Four defects found while assessing

1. **Enforcement is split, and split in the wrong place.** `chat.Verify` genuinely enforces three
   things: cited numbers must be supplied passages, quoted spans must be literal substrings after
   normalisation, and only verified citations emit events. Everything else in
   `prompts/chat_answer.prompt` is prompt-only: "every factual sentence needs at least one citation",
   "label general knowledge", "present disagreements with both sides". Nothing in code checks
   sentence-level citation, and `Verify` does not check that a claim is *entailed* by its quote — a
   true quote attached to an unrelated claim passes.

2. **The draft streams before it is verified.** `internal/chat/engine.go` emits tokens at line 76 and
   calls `Verify` at line 81. An uncited or miscited answer reaches the reader first; the
   "does not cover this" sentence is appended, not substituted. Even the code-enforced part is
   retrospective.

3. **The usage reservation uses the wrong input.** `internal/api/chat.go` passes
   `PromptBytes: len(body)`, where `body` is the user's message. A ~48k-token prompt reserves as
   ~25 tokens, so `accounts.mdc`'s "overshoot by at most one in-flight estimate" does not hold: N
   concurrent requests each reserve nothing and all pass the cap.

4. **`reading.MaxTokens = 4000` truncates silently.** A typical book chapter is 4k–11k tokens, so
   `reading.Select` returns a paragraph window rather than the section, and the locator reflects the
   window so nothing looks wrong. This is precisely "meaning artificially confined to the unit that
   matched the query".

### Intent/behaviour drift worth recording

`planning/intents/F03.md:132` permits labelling general knowledge. The running system refuses it
outright — the refusal reproduced in the transcript that prompted this assessment. So the intent and
the prompt already disagree, and the "assisted" mode below is partly a way of making the intent
honest again.

## What was decided, and where

- **`planning/intents/F07.md`** gained Outcome, Success, Why-now and **Decisions 11–16**:
  interpretive method documents reaching every step; closed relation vocabulary with periods and
  split senses; skeleton inspectable before retrieval; structured contradictions; a total context
  budget with completeness marking; optional book translator/edition.
- **`planning/intents/F08.md`** gained five judged dimensions for research mode and the
  strict/assisted comparability success bullet.
- **Task stubs** T44, T46, T48, T49 gained the requirements that implement D11–D16.
- **`FUTURE.md`** records *Answer grounding modes: strict and assisted*, including the designs
  deliberately rejected.

## The context-budget reasoning

The naive reading of "1M token context" is a trap, for three reasons:

- **Cost is linear, quality is not.** Doubling tokens doubles spend; it does not double quality.
- **Attention is U-shaped over long context.** 200k of concatenated passages is a lot of "middle".
  This is why *fewer, whole sections* beats *more, truncated ones*.
- **Prefill latency** is paid on every turn of an interactive chat.

At ~1M tokens per answer the US$20 monthly cap yields roughly 140 answers a month. That is a demo,
not a product.

The design chosen instead: **one total budget per answer, filled with whole sections in rank order**,
minimum three passages, falling back to a paragraph window only when a single section exceeds the
budget (and marking that citation truncated). Short sections then cost less than the old flat 4k,
long sections stop being clipped, and spend is capped by construction.

| Knob | Default | Bounds |
| --- | --- | --- |
| `chat.context_budget_tokens` | 64000 | 16000–128000 |
| `research.context_budget_tokens` | 262144 | 64000–1000000 |
| `providers.<p>.max_context_tokens` | per provider | guard only |

Illustrative costs, assuming US$0.14 per million input tokens (the repo's test fixture rate, **not**
a verified current vendor price — treat ratios as reliable and absolute cents as indicative):

| Budget | Cost per answer | Answers per US$20 |
| --- | --- | --- |
| 48k (the old ceiling) | ~0.7¢ | ~2,900 |
| 64k (proposed) | ~0.9¢ | ~2,200 |
| 1M | ~14¢ | ~140 |

**Still to measure before fixing numbers:** the section-size distribution from `segments`
(p50/p90/max) and the real `input_tokens` per answer from `usage_events`. If p90 is under 4000 the
old default was fine; if p90 is 12000 then 4000 was actively harming quality.

## The assisted-mode boundary

Recorded here because it is the design most likely to be reintroduced badly.

**Strict** (default): corpus only; every substantive claim cited and verified; abstain when
uncovered.

**Assisted**: identical rule for corpus claims, plus a clearly separated, visually distinct
**beyond the corpus** section, explicitly uncited and labelled.

**Deliberately rejected:**

- A numeric 0–10 "looseness" dial. It puts two different concerns — provenance and content — on one
  axis, and lets "must still ground in the corpus" mean nothing.
- Blending outside knowledge into cited prose. This is the one that matters: it does not degrade the
  prose, it degrades the **audit trail**. A corpus whose citations cannot be trusted is worth less
  than no citations, because it *looks* rigorous.
- Building assisted mode before the eval rubric exists. Without the rubric, "assisted is better" is
  an assertion, not a measurement.

## Honest limits of this assessment

- It rests on a single article describing a system I cannot run. The 118/118 benchmark result is
  self-reported, and the "four practices" F07 cites as its `Why now` come from the same source. So
  "aligned with the reference system" means aligned with its published account, not with a
  verified result.
- The reference system's own note on its benchmark — that it ran on "a restricted, canonical slice" and that its
  advantage is expected to grow as the corpus broadens — is worth copying as a habit of mind.
- The pricing above is a fixture assumption, not a quoted rate.

## Second pass: what a live answer got wrong (2026-12-04)

A real question on the operator's corpus — the relation between the socialisation of labour and the
rising organic composition of capital — produced fluent, well-shaped, cited prose whose argument was
not in the passages. Recorded because it separates defects that look stylistic from defects that are
mechanical.

**What the answer did.** It reported two categories as "two sides of a single process" without a
passage stating that relation; quoted a work it attributed to Marx that was a secondary text quoting
Marx; promoted one author's aside ("the difference need not detain us here") into a terminological
dispute between sources and then dissolved it; and closed on the triad *content / form / expression
of the contradiction*, which fits any pair of terms and needs no evidence.

**Why the mechanics allowed it.**

| Finding | Evidence |
| --- | --- |
| Passages carried a title and nothing else | `formatPassages` emitted `[n] Title` + text. Author, kind, date and section were on `Passage` and never shown, so a commentary quoting Marx read exactly like Marx. |
| The primary text was absent, the commentary present | The cited "general intellect" formulation is in a secondary book and article. The Grundrisse is not in the corpus at all; 134 chunks mention it and none are it. |
| A silent truncation hid the section | `reading.MaxTokens = 4000`. Capital III ch. 14 is 4,414 tokens, ch. 15 is 13,046, ch. 9 is 9,489; Capital I ch. 15 is 27,374. Every substantial chapter came back as a paragraph window under a locator naming the whole chapter. |
| The defining passage ranked below the cut | Capital III's own resolution — the value-composition *is* the organic composition only in so far as it reflects the technical one — is chunk 59694. BM25 put it at rank 21 for the question; `search.keep` is 12. |
| The prompt asked for disagreement | "Where the passages disagree, say so" was correct in intent and, over a top-12 lexical set, an instruction to find one. It found one. |

**The lesson that generalises.** The reference system's first named failure — "silently blending
later commentary into the primary voice" — is not a prompt problem. It is a missing label, and no
amount of instruction recovers a fact the model was never shown.

**Fixed here:** passage provenance (author, kind, publication, date, section) and an explicit
truncation marker, both in the block the model reads; the conversation source list no longer
renumbers markers it does not correspond to; the answer prompt gains the reading instruction and
loses the standing invitation to manufacture a relation; and a total context budget
(`chat.context_budget_tokens`, default 64,000) replaces the per-passage cap, so sections are supplied
whole in rank order.

**What the budget does to the real question.** Against the corpus, the twelve lexical candidates for
Mariana's question total 259,100 tokens of sections. Under the old 4,000-token cap every one was
clipped to a paragraph window. Under the budget the first four are supplied whole — 520, 19,596,
13,127 and 30,158 tokens, 63,401 of the 64,000 allowance — and the rest are omitted. Fewer passages,
none clipped, and spend fixed rather than multiplied by twelve.

**Left to F07/F08:** the retrieval reach that finds a definitional passage ranked 21st; the skeleton
and method documents that make a relation a plan rather than a flourish; and the judge that scores
this answer as weak rather than strong. Until that judge exists, "the prompt is better" is an
assertion.
