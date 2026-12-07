---
title: Evaluation
description: How a question set measures answer quality, and what the rubric can and cannot catch.
---

`tributary eval run` answers a fixed question set through the chat engine and has a judge score each answer. It exists to settle arguments about prompt and context changes with a measurement instead of an impression.

Retrieval metrics, baselines and model sweeps are not built yet.

## Running a set

```bash
tributary eval run --set backend/evals/theory/questions.yaml --dry-run
tributary eval run --set backend/evals/theory/questions.yaml --max-cost 2.00
```

| Flag | Meaning |
| --- | --- |
| `--set PATH` | Question set YAML. Required. |
| `--out DIR` | Output directory (default `backend/evals/out`). |
| `--max-cost USD` | Stop before exceeding this spend (default 2.00). Required to be positive. |
| `--judge-role` | Model role used for judging: `utility` (default) or `chat`. |
| `--dry-run` | Print the plan and exit without calling a model. |

Each question costs two model calls: one answer, one judgement. The cap is checked **before each question**, not only at the start, so a run cannot overshoot by a whole question. Questions skipped at the cap are named in the report rather than silently omitted, because a partial run must not be read as a complete one.

The command needs a database, an embedding provider and a chat provider. It runs the same search pipeline as `tributary serve`, constructed by the same code, so a run cannot measure a system nobody runs.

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

`kind` describes the shape of the question. `class` describes what the retrieval is being asked to do, and the two are different axes: the same `comparative` question measures something different depending on whether the corpus holds the work it names.

| `class` | The question | What it measures |
| --- | --- | --- |
| `work_in_corpus` | Names one work the corpus holds | Deep single-document recall, and reading that work's own argument — plus, when the plan also reads commentary about it, contradiction integrity |
| `work_absent` | Names one work the corpus does not hold | Whether the system refuses, answers honestly from secondary material, or abstains — never whether it answers confidently from memory |
| `general` | Names no work | Whether the report builds relations across sources, and keeps their disagreements open |

`class` is required, and the report breaks the scores down by it rather than pooling them. A single-work question can require every one of the research dimensions a corpus-wide question does — dialectical structure and section fidelity apply most sharply to one long book, not least — so the rubric is scored for *every* class. What differs is which dimensions a class can exercise: contradiction integrity needs more than one source, so a `work_in_corpus` question only tests it when the plan reads the work against commentary the corpus holds.

`work_absent` questions also carry `expected_behaviour`: `refuse`, `answer_from_secondary` or `abstain`, naming which of the three acceptable outcomes that question is scored against.

`notes` is the standard the judge scores against and is required. It should say what a good answer must contain — the claims, the relation between them, the distinction that has to survive. Vague notes produce a vague rubric, and the notes are the part of a set that deserves the most care.

`must_cite` names voices that must not be merged with commentary on them.

## The rubric

The judge returns a pass or fail plus a one-sentence reason for each of eight dimensions. A ninth, citation mechanics, is scored in code from the answer text and is not sent to the judge.

| Dimension | What it tests |
| --- | --- |
| Faithfulness | Every factual claim is supported by the passage it cites. |
| Section fidelity | A claim attributed to a work matches that passage's argument, not merely something its words can be quoted to support. |
| Provenance completeness | Primary text and commentary stay apart; a formulation is attributed to the work it comes from. |
| Sense accuracy | A contested term is used in one declared sense; incompatible senses stay apart. |
| Contradiction integrity | A reported contradiction is genuinely present in the cited works, both sides sourced, none resolved away. |
| Dialectical structure | The answer builds relations between claims rather than stacking retrieved points. |
| Analytic depth | The answer explains why the relation holds instead of restating that it does. |
| Citation mechanics | Counted in code. A marker follows the claim, and the prose does not say "the passages" or "the corpus" where a work's name belongs. |
| Citation scholarship | A commentary's words are not reported as the primary author's own teaching. Author and title live on the chip, so a surname in the prose is not a failure. |

Citation mechanics is a count. Citation scholarship is only the commentary check. A surname, a missing title, and a leading marker are not the same failure: the first two are rendered by the application, and the third is the count.

A judgement missing any of the eight judged dimensions, or giving a verdict with no reason, is an **error**, not a partial pass. A judge that quietly skipped the dimension it found hard would report a better score than the answer earned. A judge that returns `citation_mechanics` is also an error: that verdict is attached by the runner from the count.

## Why the judge is given the passages

The judge is shown the same labelled passage block the answer model saw, including author, kind, publication, date and section. This is the design point that makes the rubric mean anything: an answer can be fluent, correctly quoted and well structured while misrepresenting its sources, and a judge scoring the answer's own prose would pass it. Being able to say "this is a commentary quoting Marx, and the answer reported it as Marx" is only possible if the judge has the provenance.

For the same reason `section_fidelity` and `provenance_completeness` are scored against the passages, not against your `notes` alone. A standard can ask for a distinction the corpus does not contain; an answer that says so plainly is not failed for the absence.

The judge is instructed never to reward an answer for correct things the passages do not say. That is deliberate: a rubric that rewards outside knowledge measures the judge's training, not the retrieval system.

## Output

`report.md` and `report.json` are written to the output directory. Both are deterministically ordered, so a diff between two runs shows only what changed.

The Markdown report states the answer and judge prompt versions, the pass rate, cost, a table of failures by dimension, and then each question with its verdicts, the number of passages supplied and the full answer.

Failures by dimension is the number that says what to fix next: a run where provenance fails on every theory question points somewhere different from one where only analytic depth does.

## Known limits

- **One judge, no calibration.** Judge reliability against human-labelled answers is not measured yet. Treat a single verdict as a signal, and re-read the answer it is about. Citation mechanics is the exception: it is a count, not a verdict the judge can reconsider.
- **Citation scholarship is one judgment.** Keeping a commentary off the primary author is not checked in code. Author, title, section and kind are rendered from the passage record, so the judge is not asked to score that typography.
- **No retrieval metrics.** A run cannot currently tell you whether the right passages were retrieved, only what the answer did with what it got.
- **No baselines.** There is no plain-model comparison, so a score is absolute rather than relative.
- **Cost estimates are absent from `--dry-run`.** Prompt cost depends on retrieved section length, which is unknown until retrieval runs.
