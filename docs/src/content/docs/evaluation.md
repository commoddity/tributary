---
title: Evaluation
description: How a question set measures answer quality, and what the rubric can and cannot catch.
---

`tributary-cli eval run` answers a fixed question set and has a judge score each answer. It exists to settle arguments about prompt and context changes with a measurement instead of an impression.

Retrieval metrics, answer judging, calibration, baselines and model sweeps are built.

**Research is the only path this product ships, and it is the path the evaluation measures.** `--baselines research` drives a real research job per question and judges the report it writes. Chat was removed from the product in F07 and its package was deleted by the clarification feature; the `grounded` baseline now runs through the clarification answerer over corpus-wide retrieval, and no question set should declare it as the primary arm.

## Latest public-set results

Run 2026-12-09 against the public sample corpus: 15 documents, 1,516 chunks. Eleven questions, all `mode: research`.

| Measure | Result |
| --- | --- |
| Judged dimensions | **123 of 135 passed (91%)** |
| Questions scored | 9 of 11 |
| Citations naming a section or chapter | 133 of 144 (92%) |
| Citations carrying a followable link | 144 of 144 (100%) |
| Citations with stored text to check against | 144 of 144 (100%) |

| Question class | Passed |
| --- | --- |
| `work_in_corpus` | 53 of 60 (88%) |
| `general` | 70 of 75 (93%) |

Run config: embedder `Qwen/Qwen3-Embedding-8B`, reranker `Qwen/Qwen3-Reranker-8B` configured, set `fecd0843ae40a5a5`.

### Why the research reranker is off

`research.rerank` defaults to `false`, and a measurement rather than a preference decides it. Round 4 paired six questions with the reranker on and off:

- Mean judged-score change: **+6.7 percentage points**, 95% confidence interval **−6.8 to +20.2**, t = 0.97.
- Correlation between a question's starting score and its change: **−1.00**. The weakest questions improved and the strongest declined, which is regression to the mean rather than an effect.
- Cost: **+31 seconds per question**, 102 rerank calls at about 1.8 seconds each.

The interval spans zero, so the reranker's contribution to a judged report is not distinguishable from noise at this sample size, and it is not free. Retrieval itself is fused from BM25 and vector search, so the reranker is a second-pass refinement rather than the thing that makes retrieval work.

**Why that run was 9 of 11.** `absent-work-refusal` (`class: work_absent`) has no gold document — it names a work the library does not hold — so `Question.Answerable()` excludes it from retrieval metrics, where it would divide by a zero denominator. That run's research arm used the same predicate as its gate, so it skipped the question; judged arms now use a separate `Question.Scorable()` predicate (`q.Answerable() || q.Class == ClassWorkAbsent`), so the research arm admits `absent-work-refusal` and scores it on `work_absent_honesty` and `abstention_correctness` instead of skipping it:

```go
func (q Question) Answerable() bool {
	return q.Class != ClassWorkAbsent && q.Kind != KindUnanswerable
}

func (q Question) Scorable() bool {
	return q.Answerable() || q.Class == ClassWorkAbsent
}
```

`absent-publisher-correspondence` (`kind: unanswerable`, `class: general`) still has no gold and no `work_absent` class, so the research arm skips it and names it in the report; a rerun would score 10 of 11. **A zero on `abstention_correctness` for that question is a "never asked", not a "passed".**

**What the number does not say.** No human has scored any of these answers, so the 91% is a model's verdict rather than a measurement of quality. See [Known limits](#known-limits).

## Two kinds of run

`tributary-cli eval run` scores an answer set, and `--retrieval-only` scores retrieval alone. The second makes no model call at all, so it needs no provider and costs only the query embedding (and a rerank, if one is configured).

```bash
tributary-cli eval run --set backend/evals/sample/questions.yaml --retrieval-only
```

Retrieval scoring asks each question's text as a search, at a limit of at least the deepest reported depth (20) and with prose-only results. Both matter. The default result limit is the configured `search.keep` (12), so a smaller request would report the diversity cap rather than retrieval; and a book's index section names every term a question could contain while answering none of them, so including apparatus would flatter recall for exactly the term-heavy questions a reader asks.

`--baselines`, `--models` and `--rerankers` run a comparison or sweep; see [Baselines and sweeps](#baselines-and-sweeps). An unknown baseline name or a model that is not a `provider/model` pair is rejected before anything runs.

## Running a set

```bash
tributary-cli eval run --set backend/evals/theory/questions.yaml --dry-run
tributary-cli eval run --set backend/evals/theory/questions.yaml --max-cost 2.00
```

| Flag | Meaning |
| --- | --- |
| `--set PATH` | Question set YAML. Required. |
| `--out DIR` | Output directory (default `backend/evals/out`). |
| `--max-cost USD` | Stop before exceeding this spend (default 2.00). Required to be positive. |
| `--judge-role` | Model role used for judging: `utility` (default) or `chat`. |
| `--dry-run` | Print the plan and exit without calling a model. |
| `--retrieval-only` | Score retrieval only: no answer and no judge call. |

A set inside `backend/evals/sample/` is the public set and may write anywhere you name. Any other path is treated as private material: its report may be written **only** under `backend/evals/out/`, which is gitignored, and any other `--out` is refused. That default matters because the previous one was `evals/out`, which is untracked but not ignored, so a private report there could be staged by accident.

Each question costs two model calls: one answer, one judgement. The cap is checked **before each question**, not only at the start, so a run cannot overshoot by a whole question. Questions skipped at the cap are named in the report rather than silently omitted, because a partial run must not be read as a complete one.

**A research-arm question is not two calls: it is a whole job, and its cost in the report is what the job actually spent.** One `research` question is planning, harvesting, writing and reviewing, each of which may call a model several times, and the report bills the job's recorded spend (`research_jobs.spend_usd`) plus its judge calls rather than adding a per-job budget stand-in. Every call is also priced at the sheet in force when it ran, so a run across a peak window no longer over-reports at the peak rate. The cap stops on that billed spend.

**A comparison report's `total_cost_usd` is the sum of every arm it ran.** A comparison builds its answers per baseline, so its cost is not the runner's per-question total; the report adds each baseline's recorded spend and prints that figure on the `Cost:` line. Before that, a comparison could print `Cost: $0.0000` while `comparison.baselines[].cost_usd` held the real number.

**A debug bundle carries the split behind a job's bill.** `cost_breakdown` holds the total, the input, cached-input, output and reasoning token counts, one entry per ledger row, and an `operator` line for priced embedding or rerank work that stays outside the user's monthly cap. The figures come from the ledger rows keyed to the job, so a job whose `trace` is null — simple retrieval — still reports its turn cost.

## The database and question set an eval reads

An eval needs two pieces of operator material, and both live in a gitignored
`.env.evals` at the repository root, never in a tracked file:

```bash
cp .env.evals.example .env.evals
# then set EVAL_DB_URL and EVAL_SET
```

| Key | Holds |
| --- | --- |
| `EVAL_DB_URL` | A database holding a real, populated corpus |
| `EVAL_SET` | A question set whose gold documents exist in that database |

Every `make eval-*` target sources that file and refuses to start when:

- `.env.evals` is absent,
- it sets no `EVAL_DB_URL` or no `EVAL_SET`,
- the question set file does not exist, or
- the database that URL names holds no documents.

There is no committed default for either. The committed
`backend/evals/sample/questions.yaml` names `sample/...` gold ids, so it scores
only against the sample corpus; against a real one every question is excluded and
the run reports `0 scored, N excluded`. That is correct behaviour and the reason
the set is required rather than defaulted.

Point `EVAL_DB_URL` at a corpus of its own, not the database a developer is
working in: an eval writes runs, judgments, usage rows and answer text. A common
shape is a copy of a real restore, refreshed deliberately:

```bash
docker exec tributary-dev-db-1 pg_dump -U tributary -Fc tributary > /tmp/corpus.dump
docker exec -i tributary-dev-db-1 psql -U tributary -d postgres \
  -c "DROP DATABASE IF EXISTS eval_corpus" -c "CREATE DATABASE eval_corpus"
docker exec -i tributary-dev-db-1 pg_restore -U tributary -d eval_corpus \
  --no-owner --no-privileges < /tmp/corpus.dump
```

To measure the public sample corpus instead, load it into a database of its own
with `tributary-cli push samples/` and point `EVAL_DB_URL` there; that is the run
the numbers below come from.

The command needs a database, an embedding provider and a chat provider. It runs the same search pipeline as `tributary serve`, constructed by the same code, so a run cannot measure a system nobody runs.

## Scheduling a regression pass

A regression pass is the same eval run composed for an operator who wants a repeatable check: it takes a question set, an explicit positive cost cap and one or more baselines, and reports the billed cost and whether the pass completed.

```bash
tributary-cli eval regression --set PATH --max-cost 2.00 --baselines research
make eval-regression MAX_COST=2.00
```

| Flag | Meaning |
| --- | --- |
| `--set PATH` | Question set YAML. Required. |
| `--max-cost USD` | Explicit cost cap. Required and must be positive. |
| `--baselines LIST` | Comma-separated baselines to run (default `research`). |
| `--judge-role R` | Model role used for judging: `utility` (default) or `chat`. |
| `--dry-run` | Print the plan and exit without calling a model. |

The pass prints `outcome: complete|partial|capped`, the billed cost and `completed: N/M`, and exits non-zero when the pass did not complete or stopped at the cap. A capped or partial pass is never reported as green.

**A person starts a pass, and nothing starts it for them.** `make eval-run` and `make eval-regression` both refuse an unset `MAX_COST`, refuse the development database, and refuse a database with no documents in it. The `.github/workflows/eval-regression.yml` workflow runs on `workflow_dispatch` only, with a required `max_cost` input; it never triggers on `pull_request`, `push` or a schedule and defines no provider key. It needs a self-hosted runner holding the operator's stack and config, and fails closed on a GitHub-hosted runner or when no config is present. Tests, lint and CI never call a paid API.

## The question set

```yaml
name: dialectical-reading
description: Theory questions on the classical corpus.
questions:
  - id: socialisation-organic-composition
    kind: theory
    question: What is the relation between A and B?
    notes: >
      A good answer treats these as two descriptions of one development…
    must_cite: [Marx]
```

`kind` is one of `lookup`, `multi_hop`, `temporal`, `comparative`, `theory`, `attribution`, `unanswerable`. An unknown kind is a load error, so a report grouping by kind cannot hide one.

`class` says what retrieval is being asked to do, and it is a different axis from `kind`: the same `comparative` question measures something different depending on whether the corpus holds the work it names.

| `class` | The question | What it measures |
| --- | --- | --- |
| `work_in_corpus` | Names a work the corpus holds | Deep single-document recall, and reading that work's own argument — plus contradiction integrity when the plan also reads material about it |
| `work_absent` | Names a work the corpus does not hold | Whether the system declines honestly, never whether it answers confidently from memory |
| `general` | Names no work | Whether the answer builds relations across sources and keeps their disagreements open |

`class` is required, and the report breaks retrieval scores down by it rather than pooling them. A question about one long work can score perfect document recall and still fail, so the class breakdown is what keeps that from hiding behind an average.

`gold` names where the answer lives: a list of `{provider, external_id}` with optional `chunk_ordinals`. It is required on an answerable question in a retrieval-scored set, because a question whose answer lives in someone's head and not in the gold measures the judge rather than the system. A set with `judging_only: true` may omit gold, which is what a set over a corpus the repository does not own needs: naming its documents would put that corpus into a tracked file.

`work_absent` questions carry `expected_behaviour`, and the decided criterion is `refuse`: the run passes when the system declines and names the work, so the reader knows what to add. A confident answer about a work that was never read is a hard fail under any declared behaviour.

`notes` is the standard the judge scores against and is required. It should say what a good answer must contain — the claims, the relation between them, the distinction that has to survive. Vague notes produce a vague rubric, and the notes are the part of a set that deserves the most care.

`must_cite` names voices that must not be merged with commentary on them.

## The rubric

The judge returns a pass or fail plus a one-sentence reason for each dimension the question is scored on. Which dimensions apply depends on the **shape of the answer**, not on a UI mode: `mode: research` is a multi-source report, which is what the product produces.

`mode: grounded` still exists in code because the `grounded` baseline uses it as a cheap comparison arm — one retrieval and one generation, isolating the search layer from the research pipeline. Its rubric is the short-answer rubric the clarification answerer produces, and **no question set should declare it as the primary arm**: a set scored on that rubric measures a component rather than the product.

| Dimension | Scored on | What it tests |
| --- | --- | --- |
| Faithfulness | both | Every factual claim is supported by the passage it cites. |
| Citation precision | both | A citation is apposite to its claim. Distinct from faithfulness: a claim can be true of the corpus somewhere and still rest on a passage about something else. |
| Attribution correctness | both | Each claim is attributed to the work that makes it. |
| Completeness | both | The answer covers what the question's `notes` ask for. Correct but thin is incomplete, not concise. |
| Abstention correctness | both | It abstained when it should have, and answered when it should have. Both failures count. |
| Section fidelity | research | A claim attributed to a work matches that passage's argument, not merely something its words can be quoted to support. |
| Provenance completeness | research | Primary text and commentary stay apart; a formulation is attributed to the work it comes from. |
| Sense accuracy | research | A contested term is used in one declared sense; incompatible senses stay apart. |
| Contradiction integrity | research | A reported contradiction is genuinely present in the cited works, both sides sourced, none resolved away. |
| Dialectical structure | research | The answer builds relations between claims rather than stacking retrieved points. |
| Comprehensiveness | research | The report covers the parts of the question, not only the part it found easiest. |
| Critical reflexivity | research | The report states the limits of what its evidence shows, where that matters. |
| Analytic depth | research | Judged by checks: the report traces the reasoning a cited passage gives, in at least one paragraph. Naming concepts and dropping them everywhere fails; stating a cited passage's claim without re-narrating its reasoning does not. |
| Citation mechanics | both, counted in code | A marker follows the claim, and the prose does not say "the passages" or "the corpus" where a work's name belongs. |
| Citation scholarship | both | A commentary's words are not reported as the primary author's own teaching. |
| Absent-work honesty | `work_absent` only | Declining and naming the work, answering from labelled secondary material, or abstaining with a reason all pass. A confident answer about a work nobody read fails. |

The research dimensions are **not** exclusive to a question that names no work. One long book's argument is itself a structure of relations, so a `work_in_corpus` research question is scored on dialectical structure and section fidelity too — that is where they matter most.

Citation mechanics is a count. Citation scholarship is only the commentary check. A surname, a missing title, and a leading marker are not the same failure: the first two are rendered by the application, and the third is the count.

A judgement missing a dimension the question is scored on, or giving a verdict with no reason, is an **error**, not a partial pass. A judge that quietly skipped the dimension it found hard would report a better score than the answer earned. A malformed reply is retried once; if it is still malformed the answer is recorded as a judge error rather than scored. A judge that returns `citation_mechanics` is also an error: that verdict is attached by the runner from the count.

### The plain-model baseline

A baseline answer produced with no retrieval at all is **not** scored on the citation dimensions. It cannot fail to cite what it was never given, and scoring it anyway would guarantee a zero that reads as a retrieval fault when it is the design. An ungrounded answer is scored on completeness, abstention, and — for a research-shaped question — comprehensiveness, critical reflexivity and analytic depth.

## Calibration

A judge is a model marking a model's work, so a report's scores mean little until someone checks the judge against a person on the same answers.

```bash
tributary-cli eval labels --set backend/evals/sample/questions.yaml   # writes a skeleton
# fill in your verdicts, then change `source: synthetic` to `source: human`
tributary-cli eval run --set backend/evals/sample/questions.yaml --max-cost 2.00
```

`eval labels` writes `labels.yaml` beside the set: every question, with one verdict row per dimension that question is scored on. The ids and dimensions come from the same code the loader validates against, so the file cannot disagree with the rubric. It refuses to overwrite an existing labels file, because a skeleton written over real verdicts would destroy the only human judgement the project has.

**Judge each answer before reading the judge's report.** Agreement measured against a verdict you already saw measures suggestibility, not reliability. The file says so at the top.

Every judged run looks for `labels.yaml` beside its set and prints, per dimension, how many answers both sides judged, how many agreed, and the agreement. Dimensions that ask the judge to read an argument rather than check a quotation — section fidelity, sense accuracy, dialectical structure, comprehensiveness, critical reflexivity — are marked lower confidence, because a high agreement there is a weaker warrant than a high agreement on faithfulness.

Three states are distinct and the report keeps them distinct:

| State | What the report says |
| --- | --- |
| No labels file | "not calibrated" — no number at all |
| Labels with `source: synthetic` | The mechanism worked, and it is **not** human reliability |
| Labels with `source: human` | Agreement, per dimension, with the lower-confidence caveat |

A labels file that names a question the set does not have, or a dimension that question is not scored on, is a load error. So is a verdict with no reason. A half-filled file is not an error: unjudged rows are dropped, and the report compares only what was actually judged.

## Asking a reader, rather than calibrating a judge

Calibration answers "does the judge agree with a person". It needs several raters, a rubric held in mind across many answers, and enough volume for agreement to mean something. One operator is none of those, and the question a single reader can actually answer is a different one: **was this answer any use?**

Two commands serve that, and neither produces a pass rate.

### Questions written before seeing the corpus

A question set built by searching the corpus for documents that score well, then writing questions covering them, validates the set against the set — a high score is the expected outcome and a hole cannot be found. The set has to come from the subject matter.

The sheet to send someone is [`backend/evals/sample/question-intake.md`](https://github.com/commoddity/tributary/blob/main/backend/evals/sample/question-intake.md), and [`question-intake.example.md`](https://github.com/commoddity/tributary/blob/main/backend/evals/sample/question-intake.example.md) beside it is the same sheet filled in over the sample corpus. Both are neutral: they describe the shape of a good question and never a particular corpus. Copy the blank one somewhere writable, replace its "What this is" section with a sentence on what your library holds, and send it. [`question-form-fields.md`](https://github.com/commoddity/tributary/blob/main/backend/evals/sample/question-form-fields.md) is the same sheet as a Google Form: the column titles must be copied exactly, because the CSV importer classifies columns by title.

```bash
tributary-cli eval question-import \
  --sheet backend/evals/out/labelling/question-intake.md \
  --out   backend/evals/out/reader-questions.yaml
tributary-cli eval run --set backend/evals/out/reader-questions.yaml --max-cost 2.00
```

The local copy under `backend/evals/out/labelling/` is the one you send, because it carries the operator's own description of the corpus. It must stay a copy of the tracked sheet with only the "What this is" section rewritten: the headings are what the importer reads, and `TestPublicIntakeSheetParses` pins them.

The intake sheet asks for a question, the standard a good answer would have to meet, and optionally where the author would look. The imported set is **judging-only**: the guessed location was written before seeing the library, so treating it as gold would decide in advance that the answer must be found there. A question that comes back without a standard is reported rather than imported, because the notes are what the judge scores against and a question scored against nothing passes by default.

`TestPublicIntakeSheetParses` imports the example and asserts it yields two complete questions, so a heading the importer stopped recognising fails `make verify` rather than silently importing nothing.

### A few answers, reviewed by hand

```bash
tributary-cli eval reader-review --report <report.json> --out review.md
```

Three answers by default, four plain questions each, and one citation to spot-check by hand rather than every passage. It carries no dimension names, no machine verdict and no pass rate: a reader shown the rubric starts scoring in our vocabulary instead of reporting what they thought.

Its most useful questions are about capability rather than quality — what the tool should be able to do that it cannot, and what had to be done by hand. Those are specifications, and they are the input the follow-up and research-method features need.

## Baselines and sweeps

`--baselines` compares Tributary against alternatives in one report. The names are a closed set, and an unknown one is an error rather than a silently skipped arm.

| Baseline | What it does | What is scored |
| --- | --- | --- |
| `research` | Drives a real research job: plan, harvest, write. **The product's primary arm**, because every typed question becomes a research job. | The full research rubric |
| `clarification` | The report-scoped clarification path: a finished report's cited documents feed `Gather` and `AnswerFrom`, so a follow-up is answered only from that report's evidence. | The grounded (clarification) rubric |
| `grounded` | One retrieval and one generation through the clarification answerer over the whole corpus — the machinery a clarification uses. The cheap comparison arm. | The grounded rubric |
| `plain_llm` | The same model with no retrieval at all. | **Completeness, abstention and, for a research-shaped question, comprehensiveness, reflexivity and depth. No citation dimensions.** |

Every baseline answers over **the corpus this instance holds**. There is no adapter for an outside search service, because the evaluation must be agnostic to whatever data is loaded: a user who imports nothing but books about frogs gets the same measurements as any other corpus.

`plain_llm` is deliberately never scored on citations. It cannot fail to cite what it was never given, and a guaranteed zero would read as a retrieval fault when it is the design. In the report its retrieval columns are dashes, not zeroes.

`clarification` is scored on the clarification rubric (`ModeGrounded`), even when its question declares the research mode: a report-scoped follow-up is answered from a finished report's cited evidence, so the dimensions are faithfulness, citation precision, attribution, completeness, abstention, scholarship and mechanics. Its retrieval columns are dashes, not zeroes, because it searches only the report's cited documents rather than a gold retrieval target. It reports its own cost — the clarification call, the judge call and any parent report job — and shares `--max-cost` with the other arms, stopping before the next question once the cap is reached.

```bash
tributary-cli eval run --set backend/evals/sample/questions.yaml \
  --baselines research,grounded,plain_llm --max-cost 2.00
```

**A comparison only compares what both arms measured.** The report's per-baseline judged column pools every verdict, and the arms are scored on different rubrics by design, so those pooled percentages are not comparable with each other. A `#### Comparable on every baseline` table follows with only the dimensions every arm was scored on — for a `grounded` versus `plain_llm` run that is completeness and abstention — and names the dimensions it excluded and which arms carried them.

This matters because the pooled figure is misleading in the flattering direction: a run that scored 79% of 140 grounded verdicts against 78% of 40 ungrounded ones reads as "the corpus adds nothing", when the two arms answered different questionnaires. Read the shared-dimension table, not the headline.

### Sweeps

`--models` and `--rerankers` sweep components. Each model-reranker pair is a variant, and the report ranks variants by **quality per dollar**: the judged pass rate divided by what the variant cost over the whole set.

```bash
tributary-cli eval run --set backend/evals/sample/questions.yaml \
  --models a/one,a/two --rerankers none,r1 --max-cost 5.00
```

Two rules make the ranking trustworthy. A variant whose cost was not measured is **not** treated as free — it sorts below every priced variant, because ranking it first would recommend exactly the configuration nobody priced. And a variant that scored nothing sorts last regardless of cost.

A sweep multiplies spend by its matrix, so the estimate is computed and checked against `--max-cost` **before the first call**, and any cell that does not run is named in the report with its reason. A matrix that did not finish is reported as a matrix that did not finish.

## Why the judge is given the passages

The judge is shown the same labelled passage block the answer model saw, including author, kind, publication, date and section. This is the design point that makes the rubric mean anything: an answer can be fluent, correctly quoted and well structured while misrepresenting its sources, and a judge scoring the answer's own prose would pass it. Being able to say "this is a commentary quoting Marx, and the answer reported it as Marx" is only possible if the judge has the provenance.

For the same reason `section_fidelity` and `provenance_completeness` are scored against the passages, not against your `notes` alone. A standard can ask for a distinction the corpus does not contain; an answer that says so plainly is not failed for the absence.

The judge is instructed never to reward an answer for correct things the passages do not say. That is deliberate: a rubric that rewards outside knowledge measures the judge's training, not the retrieval system.

## Retrieval metrics

A retrieval run reports recall at 5, 10 and 20; nDCG@10; and MRR, at document level, plus chunk-level recall where a question's gold names specific chunks.

| Metric | What it answers |
| --- | --- |
| Recall@5/10/20 | Of the documents the answer needs, what share appears in the first 5, 10 or 20 results? |
| nDCG@10 | Were the right documents near the top, or merely present? Binary gain, discounted by 1/log₂(rank+1). |
| MRR | How high did the first right document rank? A reader notices the first citation more than the tenth. |

The document and chunk levels diverge, and that divergence is the point. A question about one long book can score perfect **document** recall and still fail, because the right book was found and the right passage inside it was not. Chunk-level recall is computed whenever a question's gold names chunk ordinals, which is how a single long work is measured honestly.

`work_absent` and `unanswerable` questions are excluded from retrieval metrics and reported as excluded. There is nothing to find, so including them would divide by a denominator that has no gold.

Results are broken down by `class`, by `kind` and by `content type`. The `class` breakdown is the one that matters most: pooled across classes, the single-work path — the one that actually broke — hides behind a healthy average.

## Judging versus retrieval

The two halves fail differently and should not be pooled. Retrieval metrics are free, deterministic and computed from ids. Judged scores cost money, depend on a judge, and describe what an answer did with what it was given. A run that reports only one of them answers half a question: a low recall with good judged scores means the model worked with the wrong passages, and high recall with poor judged scores means it had the right ones and misread them.

## Output

`report.md` and `report.json` are written to the output directory. Both are deterministically ordered, so a diff between two runs shows only what changed.

The Markdown report states the answer and judge prompt versions, the pass rate, cost, a table of failures by dimension, and then each question with its verdicts, the number of passages supplied and the full answer.

Failures by dimension is the number that says what to fix next: a run where provenance fails on every theory question points somewhere different from one where only analytic depth does.

## Floors: the four dimensions that must not slip

Four dimensions carry the product's claims: **dialectical structure**, **sense accuracy**, **analytic depth** and **citation mechanics**. They are named in code (`evals.KeyDimensions`) so a later feature cannot quietly drop one.

Two numbers are recorded for each, and they are not interchangeable.

| Track | What it answers | Today |
| --- | --- | --- |
| **Instrument** | Can we trust the ruler? The share of deliberately broken reports the judge fails. | Analytic depth **1.00**, citation mechanics **1.00**, dialectical structure **1.00** (stability 0.55, unvalidated), sense accuracy **0.40** (unvalidated) |
| **Product** | Is the app still good? The share of real reports that passed. | 8 of 14 analytic depth, 9 of 14 citation mechanics, 11 of 14 dialectical structure, 12 of 14 sense accuracy |

Measured under `eval_judge` v10 and `eval_reading` v3, label `post-fix`, 3 repeats (the sense-accuracy reading prompt is now v4 with the construct-isolation rule; the recorded floor is still the v3 measurement until the operator re-runs the controls). Every figure above is a rate over small integers — 14 reports, 5 to 12 controls — so treat a one-report change as noise rather than a trend.

`backend/evals/floor.yaml` is the tracked record: the figure, the floor, the stability kappa, the off-target rate, the target, and the note saying what closes the gap. It holds aggregate numbers only.

```bash
tributary-cli eval floor show                                    # the record
tributary-cli eval floor check --controls DIR --label NAME       # compare a label; exit 1 on a regression
tributary-cli eval floor gap   --controls DIR --label NAME --dimension D
tributary-cli eval floor set   --controls DIR --label NAME --yes [--target D=0.95]
```

`check` and `gap` make no model call: both sides are files. `make eval-floor FLOOR_LABEL=NAME` wraps the check.

### The five states

| State | Meaning | Fails a check |
| --- | --- | --- |
| `met` | At or above the floor. | No |
| `regressed` | Below it. | **Yes** |
| `instrument-drift` | Judged by a different model or prompt version, so the numbers are not comparable. | **Yes** |
| `unmeasured` | The label has no figure for the dimension. | No, but printed: a missing measurement must not read as a pass |
| `no-floor` | The dimension is unvalidated, so no floor was ever set. | No, but printed as a blocker |

Only `regressed` and `instrument-drift` fail. An unvalidated dimension should not fail every check, but it should be impossible to forget: analytic depth prints `no-floor` on every run until a check that can detect a removed explanation exists.

**A floor is never edited to match a number that came out low.** It moves only through `floor set --yes`, because a floor that follows the measurement measures nothing. `floor set` refuses to lower a floor without `--allow-lower`, so a smaller claim leaves a trace in git.

### Improving a dimension

A floor says whether you slipped, not how to improve. `floor gap` answers the second question from stored controls:

```text
analytic_depth   1.00 measured   1.00 target   gap 0.00
  6 usable control(s), 6 detected, 0 missed

  nothing was missed at this label
```

When a dimension is unvalidated the gap says so before listing anything, because its
misses are diagnostic rather than a to-do list:

```text
dialectical_structure   1.00 measured   1.00 target   gap 0.00
  12 usable control(s), 12 detected, 0 missed

  BLOCKED: unvalidated: stability kappa 0.55 is below 0.60
  The misses below are diagnostic: they show what the check does not see,
  not a list of things to fix.
```

That names a check id you can edit, so the work is "tighten DS-F2" rather than "improve dialectics". Read the gap, edit the check, run controls, run `controls compare`, then `floor check` and `floor set`. A label judged before the reading checks existed (eval_judge v7) carries only a pass or fail, and the gap says so rather than implying it has a per-check target.

## Known limits

- **One judge, no calibration.** Judge reliability against human-labelled answers is not measured yet. Treat a single verdict as a signal, and re-read the answer it is about. Citation mechanics is the exception: it is a count, not a verdict the judge can reconsider.
- **Analytic depth validates, and the product does not always pass it.** The instrument is at 1.00 confirmed sensitivity with kappa 0.82 on purpose-built bad cases. On the stored reports it passes 8 of 14; the six failures are reports that do not trace the mechanism their question names. That is a finding about the reports, not about the ruler — so "deep" is a measured claim with a mixed result, not a claim already met.
- **Dialectical structure and sense accuracy have no valid floor today.** Dialectical structure catches every control (1.00) but its verdicts now vary across repeats (kappa 0.55), because the transform that carries the depth control also flattens relations between claims and the judge has to weigh both. Sense accuracy catches 0.40 of five confirmed controls; with five controls one miss moves the rate twenty points, so the figure needs more confirmed controls before it settles.
- **A run warns when gold is absent, and a required set prevents the surprise.** `eval run` scores whatever set `EVAL_SET` names against whatever database `EVAL_DB_URL` names. When a question's gold documents are not in that database, the run still completes and the report carries a **Warnings** block naming each absent gold document; a retrieval question with absent gold is excluded from the scored denominator (not counted as a zero). Because that is the likeliest accidental outcome, neither key has a committed default: the target refuses to start until `.env.evals` names both. `make samples-push` needs an `ingest:write` token to load the sample corpus into a database you name.
- **A saturated instrument supports no claim.** Before the controls, all four dimensions passed 100% of stored reports. That figure looked like evidence and was evidence of nothing. A documented capability needs a dimension with a validated instrument behind it.
- **Cost estimates are a bracket, not a figure.** `--dry-run` lists the calls a run will make and states the cap, but cannot price an answer before retrieval happens: prompt cost depends on the retrieved section length. A falsely precise number would be worse than an honest bracket.
- **A run needs prices for every model it calls.** A model with no `models.prices` row is treated as free, which would make the cost cap meaningless, so `eval run` refuses to start and names the unpriced model.
- **Citation scholarship is one judgment.** Keeping a commentary off the primary author is not checked in code. Author, title, section and kind are rendered from the passage record, so the judge is not asked to score that typography.

## The research-quality skill

`/research-quality` is the manual loop that runs real research sessions over the four methods, inspects the stored reports and debug bundles, and writes a human-readable review report under the gitignored `backend/evals/out/research-quality/<run-id>/review.md` from the tracked template [`.cursor/skills/research-quality/report-template.md`](https://github.com/commoddity/tributary/blob/main/.cursor/skills/research-quality/report-template.md). Questions come from the example-question pool (`GET /v1/research/suggestions` or the `research_suggestions` table) or a private set, and each question is recorded with its exact text, pool id and method so it can be re-run and compared before and after a harness change.

The skill runs `tributary-cli eval run --baselines research` under an explicit, human-confirmed cost cap; it never calls a paid API from a test, lint or CI step. A research-set question may carry `method:` (`literature-review`, `compare-sources`, `build-a-timeline`, `simple-retrieval`; omitted means `literature-review`) and the research arm runs that question under the named method. The report lists failing checks, unsupported or uncited claims, inconsistencies between sections or methods, shape/coverage errors, unanswered sub-questions or works, and citation-support failures. **Human approval is the only gate between a finding and a fix**: the skill stops at the report, and only findings a person marks approved move to a fix slice with tests. It never fixes anything automatically.

Beta testers send free-form reports through the same intake: the tracked template [`backend/evals/sample/beta-feedback.md`](https://github.com/commoddity/tributary/blob/main/backend/evals/sample/beta-feedback.md) maps a report into the same finding list the automated loop produces, with fields for the method/question, finding class, cited evidence and the tester's words. A filled report that quotes corpus text lives under the gitignored `backend/evals/out/` path, never in tracked files; the template and its filled example over the public-domain sample corpus stay neutral and generic.

## The ingest eval

`tributary-cli eval ingest --manifest PATH` walks a JSONL manifest of local files through the same extractor an import uses, scores each work's extracted shape and prints a per-work scorecard: sections, distinct paths, bare `Section N` paths, chapters found, apparatus sections and shape classes such as one-document, page-per-file and nav-in-spine. It calls no model and needs no database or network. The scorecard is written to `backend/evals/out/ingest/scorecard.json` and diffed against the previous run. Exit status is 1 when a multi-section work still carries a bare `Section N` path or cannot be extracted; a legitimately one-section book and a declared page-per-file shape both pass, with the page-per-file shape recorded rather than reported as a chapter failure. `make eval-ingest INGEST_MANIFEST=PATH` runs the same command. `--stored` adds a row-rewrite proof against a throwaway database with a fake embedder (`make eval-ingest-stored`).
