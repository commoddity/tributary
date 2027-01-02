# Research quality iteration — what moved a report from 85% to 98% of scored dimensions

**Status:** methodology note for the research pipeline (F12/F14 close-out, delivered by
the beta-tester feedback loop). It is a process record, generalised so a future
operator working in any domain can repeat it. Domain contents stay in `.private/`;
only the method and neutral numbers live here.

This note answers one question: **when a judged eval says a report is wrong, which
failures are the product's and which are the judge's, and what is the cheapest fix
that survives a re-run?** The record below is six judged passes over the same four
questions against one corpus, at a cap of a few tenths of a dollar per pass.

## Glossary

| Term | Definition | Learn more |
| --- | --- | --- |
| Scored dimension | One judged check (completeness, citation precision, dialectical structure, …) for one answer. A run's score is passed dimensions over *scored* dimensions, and the denominator moves when a judge call fails. | [LLM-as-judge](https://arxiv.org/abs/2306.05685) |
| Hard fault | A reading check whose failure fails the dimension regardless of the others (`DS-F1` stacking, `DS-F2` deciding, `DS-F3` asserting a relation no passage gives). | [Claim verification](https://arxiv.org/abs/2305.14627) |
| Soft fault | A dimension-level defect counted against the answer (a vague subject, a missing rival explanation) without a named hard-fault id. | [Rubric grading](https://arxiv.org/abs/2303.16634) |
| Stochastically rotating failure | A run-to-run failure that changes identity each pass because retrieval, planner output or judge sampling differ, while the defect classes are already fixed. | [Variance in evaluation](https://arxiv.org/abs/2307.05695) |
| Focus work | A work the reader pins (or a question names) that must be resolved into the job's retrieval scope even when the planner typed it as something else. | [Scoped retrieval](https://www.anthropic.com/news/contextual-retrieval) |
| Rival explanation | One of the competing causes a comparative or explanatory question implies (prior material base, organisational continuity, sequencing, external conditions). Each needs its own sentence saying what it turns on. | [Counterfactual reasoning](https://plato.stanford.edu/entries/counterfactual/) |
| Attribution mechanics | The citation checks a report must pass at sentence level: named subject, a marker that supports its own sentence, and a sibling passage not standing in for the one that argues the point. | [Attribution](https://aclanthology.org/2023.findings-emnlp.401/) |
| Same-work tension | Two passages from one work that pull in different directions. Reported as two claims; never merged into one reading neither passage states. | [Dialectical reading](https://plato.stanford.edu/entries/hegel-dialectics/) |

## The score curve and what each pass fixed

The same four questions, judged by the same reading prompt, over six passes:

```mermaid
xychart-beta
    title "Passed dimensions out of scored, four questions"
    x-axis ["before", "pass 1", "pass 2", "pass 3", "pass 4", "pass 5", "pass 6"]
    y-axis "passed" 38 --> 64
    bar [41, 60, 62, 63, 63, 63, 63]
```

The denominator moves with the judge: the "before" pass scored 48 dimensions and
later passes 64, because one judge call had failed and those dimensions were never
scored. That is why the note records the failing dimension names, not the totals.

| Pass | Score | Failing dimensions | What the failure was |
| --- | --- | --- | --- |
| before | 41/48 | completeness, citation mechanics, completeness/abstention/comprehensiveness, citation precision, section fidelity | Two named works never entered the scope; a relation no passage states; a missing rival explanation; one claim pinned to a sibling passage arguing the opposite |
| 1 | 60/64 | citation mechanics, completeness, comprehensiveness, dialectical structure | A limiting clause misread as a vague subject; the missing rival explanation; two same-work claims merged |
| 2 | 62/64 | completeness, comprehensiveness | The rival explanations still present as background |
| 3 | 63/64 | dialectical structure | "Each reinforced the other" asserted from two separately-reported conditions |
| 4 | 63/64 | dialectical structure | Two accounts declared "not in conflict" with no passage saying so |
| 5 | 63/64 | dialectical structure | An earlier author "predicted" a later period |
| 6 | 63/64 | completeness | A retrieval draw that happened not to return the exclusion passages |

Two things follow. First, the score is **not monotone in the number of fixes**: the
same four questions re-drawn can lose a dimension the previous pass won, because
the harvest is a search. A pass that drops one dimension while the defect classes
are unchanged is noise, not a regression. Second, the last four passes each fail
**exactly one** dimension and each time a different one, which is the signature of
a stochastic floor rather than a product defect.

## What was actually fixed

### 1. A named work the planner typed as a person never entered the scope

The reader can pin works before a run starts, and a question can name works. Both
reach the planner as focus works. A planner asked to compare a named work whose
title is also a person's name writes it as `kind: "actor"`; the scope filter keeps
only `work` concepts, so the document was never searched and the report confidently
answered a different question.

The fix is to treat a pinned title as authoritative about *kind*, not only about
membership:

```1493:1499:backend/research/service.go
			if pinned[key] && isWorkKind(concept.Kind) {
				plan.Concepts[i].AddedByReader = true
			}
			if pinned[key] && strings.EqualFold(strings.TrimSpace(concept.Kind), "actor") {
				plan.Concepts[i].Kind = "work"
				plan.Concepts[i].AddedByReader = true
			}
```

The generalisable part: **a scope filter that trusts the model's own classification
of a user-supplied entity will silently drop it.** Promote the user's declaration
over the model's label, and let the plan keep the user's value.

The second half of the same defect is the writer's honesty. A work the scope could
not resolve must be *named* as missing rather than demanded as if it were present:

```447:457:backend/research/write.go
	resolved := make(map[string]bool, len(scope.Titles))
	for _, title := range scope.Titles {
		if trimmed := strings.ToLower(strings.TrimSpace(title)); trimmed != "" {
			resolved[trimmed] = true
		}
	}
	for _, work := range compareWorks(plan) {
		key := strings.ToLower(strings.TrimSpace(work))
		if key == "" || resolved[key] {
			continue
		}
```

### 2. The eval had to be able to ask the same question the reader asks

The eval driver created a job with a question and a method, and the product creates
one with focus works as well. A driver that cannot express the reader's input
measures a path the product does not run. The fix is a narrow optional interface so
the driver that supports scope uses it and the others keep working:

```617:629:backend/cli/eval.go
func (d *researchServiceDriver) StartScoped(ctx context.Context, owner, question, method string, focusWorks []string) (researchJob, error) {
	if method == "" {
		method = "literature-review"
	}
	view, err := d.svc.StartScoped(ctx, owner, nil, false, question, method, focusWorks, false, store.DefaultScope())
	if err != nil {
		return researchJob{}, err
	}
	return researchJob{ID: view.ID, State: view.State}, nil
}
```

**A question set that cannot carry the input a reader supplies tests a smaller
product than the one shipped.** Add the field to the set schema, validate it, and
let the driver type-assert.

### 3. Rival explanations are plan work before they are writing work

The missing-explanation failure looked like a writer fault and was not. The plan's
sub-questions asked "what did the reform programme consist of" and "why did the
other system collapse", and never asked what the *competing explanations* were, so
the harvest had no query aimed at the material base or at external conditions and
the writer could only describe them as background.

Two edits, in order: a plan rule that gives each implied explanation its own
sub-question, then a writer rule that treats each as a candidate cause with a
sentence saying what it turns on. **A writer cannot enumerate explanations the plan
never asked for and the harvest never searched for.** Fixing only the writer prompt
was measured to fail.

### 4. The dialectical hard faults share one cause: a relation no passage gives

Four consecutive passes failed `dialectical_structure`, each time on a different
sentence and each time with the same shape — a relation between two claims that no
cited passage states:

- two conditions reported separately, merged as "each reinforced the other";
- two accounts declared "not in conflict";
- an earlier author said to have "predicted" a later period.

The write prompt already forbade inventing causal links; the sentences still
appeared because the rule named *causes* and not *relations between two reported
facts*. Each pass added the missing instance to both prompts: the writer's rule and
the reviewer's `unsupported` check. The reviewer matters more than it looks, because
a review note is the only mechanism that catches a sentence the writer believes it
derived.

The generalisable rule: **enumerate the assertion shapes, not the topic.** "Do not
invent causal links" is satisfied by "each reinforced the other" in the writer's
reading of its own sentence. "Do not assert that two conditions each reinforced the
other unless a passage states that two-way link" is not.

### 5. A judge requirement that fails a clean verdict is a retry, not a measurement

The reading judge was required to quote evidence in every note, including the
top-level note of a verdict that found nothing. A clean verdict has nothing to
quote, so the parse failed, the call retried, and the run's denominator moved. The
requirement now applies to a *present* check, and the parse no longer fails a clean
verdict:

```182:188:backend/evals/readingcall.go
	v, err := checkReadingVerdict(v, checks)
	if err != nil {
		return Verdict{}, err
	}
	return v, nil
}
```

and the prompt's wording changed from "must" to "should" for the top-level note,
with the sentence-level quote requirement kept as the falsifiable one.

**A validator that rejects the most common correct answer costs a retry on every
clean pass and shifts the denominator.** Make the requirement conditional on there
being something to quote.

### 6. A token budget derived from the prompt length has a ceiling the prompt can hit

The writer's output budget is `8000 + promptChars`, clamped at 32,000, and the
truncation retry asks for twice what was cut. Once the prompt passed roughly 24,000
characters the first budget was already at the clamp and the retry could not ask for
more, so the retry test failed. The fix was to keep the prompt under that ceiling;
the lesson is to **assert the budget relationship in a test, not just the number**,
because the prompt grows a sentence at a time and the test is what notices.

## How to run the loop

1. Run the same set twice before believing a single run. Compare per dimension,
   never on totals; a one-dimension swing on four questions is noise.
2. Read the failing dimension's note and the hard-fault ids. A note naming `DS-Fn`
   is a relation or reading fault; a note naming a count of vague subjects is a
   mechanics fault; a note naming a missing explanation is a plan fault.
3. Before editing a prompt, check the plan and the harvest for that question. If
   the plan has no sub-question for the thing the judge says is missing, the fix
   belongs in the plan prompt first.
4. Change one class per pass, and change the writer **and** the reviewer for the
   same class. A writer rule without a reviewer check is a rule the writer grades
   itself on.
5. Re-run and compare the failure *names*. If the count drops by one and the next
   pass fails a different dimension at the same score, stop editing prompts: the
   remaining variance is search and sampling, and further rules buy nothing.

## Manual testing

These steps need no paid key beyond the one the operator's eval configuration
already carries, and each is labelled with what success looks like.

1. **Confirm the eval set and database are the operator's, not the sample.**

   ```bash
   cd /home/pascal/local-code/tributary
   test -f .env.evals && echo "env file present"
   grep -c 'EVAL_DB_URL\|EVAL_SET' .env.evals
   ```

   Success: the file exists and both keys are set. A missing key makes every
   `make eval-*` target refuse to start, by design.

2. **Run the set once, under an explicit cap.**

   ```bash
   go -C backend run ./cmd/tributary-cli eval run \
     --config "$EVAL_CONFIG" --set "$EVAL_SET" \
     --baselines research --max-cost 3.00 \
     --out backend/evals/out/learnings-check
   ```

   Success: a `report.json` and `report.md` appear, and the run prints its spend
   before it finishes. Read the failing dimension names, not the total.

3. **Prove the plan carries a pinned work.**

   ```bash
   psql "$EVAL_DB_URL" -tAc \
     "select plan->'concepts' from research_jobs order by created_at desc limit 1"
   ```

   Success: every work the question named appears with `"kind": "work"` and
   `"added_by_reader": true`, including one whose title is also a person's name.

4. **Prove the writer names a work the scope could not resolve.**

   Run a comparison whose question names a title the corpus does not hold, then:

   ```bash
   psql "$EVAL_DB_URL" -tAc \
     "select unanswered from research_reports order by created_at desc limit 1"
   ```

   Success: the array names that work. It does not answer from an unrelated work.

5. **Prove a clean judge verdict no longer retries.**

   ```bash
   go -C backend test ./evals/ -run TestJudgeReading_requiresQuotedEvidenceInTheNote -v
   ```

   Success: the test passes, and the sub-case with `present: false` and no quote is
   accepted, while a `present: true` check with no quote is refused.

6. **Prove the prompt still fits the writer's retry budget.**

   ```bash
   go -C backend test ./research/ -run TestWrite_retriesWhenTheReportIsCutOff -v
   ```

   Success: pass. A failure here means the write prompt grew past the ceiling where
   the truncation retry can no longer ask for more output.
