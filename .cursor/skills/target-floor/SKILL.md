---
name: target-floor
description: >
  Raise a measured floor for one or more of the four key evaluation dimensions
  (dialectic, sense, depth, citation) by a concrete target, using the controls
  and floor machinery built in F09. Manual only — /target-floor dialectic+depth
  0.90.
disable-model-invocation: true
allowed-tools: Bash, Read, Grep, Glob, Edit, Write
---

# /target-floor — Raise a floor by a measured amount

Raising a dimension's floor means making its instrument detect defects it
currently misses. It is **not** editing `floor.yaml`: that file follows a
measurement and refuses to match a wish. The work is finding which control a
dimension passes that it should fail, and tightening what sees it.

## Arguments

```text
/target-floor <dimensions> <target>
/target-floor depth 0.90
/target-floor dialectic+depth 0.95
```

Dimension keys: `dialectic`, `sense`, `depth`, `citation`. Target: a
sensitivity a floor may move to, above today's. Several dimensions may be
named; each is planned separately because each fails differently.

## Hard constraints

1. **Never soften a check to make a control pass.** That converts a finding
   into a flattering number. It has already happened once in this codebase.
2. **A control that cannot fail is not a control.** Before blaming the judge,
   prove the control carries the defect: measure it. Ten of fourteen
   `label_only` rewrites once deleted **no sentence at all** while the judge was
   accused of blindness.
3. **A dimension with no controls has no floor, and saying so is correct.**
   Absence is an honest state, not a gap to fill with a number.
4. **A person confirms a model-written control before its verdict counts.**
   By-construction controls need no confirmation; code introduced the defect.
5. **One dimension per measurement label.** A label is one instrument; mixing
   two prompt versions in one label makes the comparison meaningless.
6. **`make build-binary` before any CLI run.** A stale `dist/tributary` produces
   `config: unknown key` errors or prices a run at the wrong sheet. This has
   cost three debugging cycles.
7. **Dry run first, then an explicit cost cap.** Every paid run prints its
   estimate before the first call.

## Procedure

### 1. Read the current floor

```bash
make build-binary
./dist/tributary eval floor show
```

Note each named dimension's **sensitivity**, **kappa**, **off-target** and
**status**. A dimension that is `validated` has a floor; one that is not has
`none`, and no target applies to it until it validates.

Refuse to start when the requested target is at or below the current figure —
that is a goal already met, and `floor set` rejects it as one.

### 2. Find what the dimension misses

```bash
./dist/tributary eval floor gap \
  --controls backend/evals/out/controls/baseline-set --label split \
  --dimension analytic_depth
```

The gap report names the controls the judge **passed that it should have
failed**, by transformation and by the check id each was built to trigger. That
list is the plan. A target without it is a wish with a number attached.

### 3. Classify each miss before changing anything

Every miss is one of four things, and they need different fixes. Getting this
wrong is the most expensive mistake available here.

| Miss | Test | Fix |
| --- | --- | --- |
| **The control carries no defect** | Measure it: sentence count, length ratio, whether the term actually changed sense | Fix the transform or its instruction, then regenerate |
| **The check cannot see it** | Read the check text against the control's actual diff | Narrow the check to something a quote can settle |
| **The target is unanswerable** | Is the target a causal chain? Does the question ask for it? | Rewrite the target in the question's own vocabulary |
| **The judge is inconsistent** | Kappa below 0.6, or the same item passing and failing across repeats | Not a floor problem: it is noise, and tightening will not help |

Work in that order. In F09, three of four causes were in the first three rows
and none was the judge being lenient.

### 4. Prefer a check a quote can settle

A rubric phrased as a virtue — "does it explain why?" — invites agreement with
fluent prose. A rubric phrased as a fault and answered with a quotation is
falsifiable: *"quote the sentence that names the mechanism without tracing
it"* can be checked, and an invented quote is dropped by code.

When a check cannot be made falsifiable, the honest move is to record the
dimension as unvalidated rather than to keep a check that always passes.

### 5. Re-measure on the dimensions that matter

```bash
./dist/tributary eval controls judge \
  --controls backend/evals/out/controls/baseline-set --label depth-2 \
  --reps 3 --max-cost 6 --dimension analytic_depth \
  --sample-per-dimension 12 --concurrency 8 \
  --set backend/evals/sample/questions.yaml \
  --set backend/evals/out/research-rubric-questions.yaml --dry-run
```

- **`--reps 3` minimum.** One repeat cannot produce a kappa, so it cannot
  validate anything. It is a detection check only.
- **Sample deep enough.** The sampler draws controls in id order with a
  per-dimension cap, so a confirmation only counts if the run samples that far.
  `ValidationMinControls` is **5**; sample 12 to leave room for rejections.
- **`--dimension` accepts reading dimensions only.** Citation mechanics is
  counted by code on every item, so it is never filtered — see step 7.
- **Off-peak halves the bill.** Peak is 01:00–04:00 and 06:00–10:00 UTC on
  weekdays.

### 6. Apply confirmations, then read the verdict

```bash
./dist/tributary eval controls summarise \
  --controls backend/evals/out/controls/baseline-set --label depth-2
grep 'Analytic depth' backend/evals/out/controls/baseline-set/depth-2/controls.md
```

`summarise` reads `confirmations.yaml`. A judge run records no confirmation of
its own, so skipping this prints `0 confirmed` and
`unvalidated: no variation across repeats` — the figures look wrong when the
step is simply missing.

A dimension validates when it clears **all** of: at least 5 controls of one
class, sensitivity ≥ 0.80 by construction or ≥ 0.60 confirmed, kappa ≥ 0.60,
and off-target ≤ 0.20.

### 7. Citation mechanics needs no judge at all

It counts two mechanical faults in the prose, so paying a judge to produce a
number the same code computes is paying for a second opinion nobody needs:

```bash
./dist/tributary eval controls score \
  --controls backend/evals/out/controls/baseline-set --label citation-code
```

**$0.00**, 3 repeats, kappa 1.00 because a deterministic count cannot disagree
with itself. Use this for any dimension that is counted rather than judged.

### 8. Record the floor only when it rose

```bash
./dist/tributary eval floor set \
  --controls backend/evals/out/controls/baseline-set --label depth-2 \
  --yes --target analytic_depth=0.90
```

`floor set` refuses a record that lowers a floor without `--allow-lower`,
omits a key dimension, or sets a target below its floor. The record needs **all
four** key dimensions in one label, so a one-dimension run cannot update it: it
would drop the other three to `none`. Plan the label to carry all four, or
accept that the target is tracked and the floor waits.

### 9. Commit

Subject: `V0B Fnn Tnn Sn Tighten analytic depth to catch a stripped causal chain.`
One sentence naming what the diff does, not the number.

## Cost and time, measured

| | |
| --- | --- |
| Reading dimension, one call per item | ~$0.016 per call at sample depth |
| One `--dimension` run, 3 reps, sample 12 | 168 calls, **~$2.30**, ~40 min |
| All four dimensions, 3 reps, sample 12 | 888 calls, **~$12.17**, **56 min** |
| Citation mechanics, any depth | **$0.00** |

**Wall clock is 57s per call.** The provider limiter in `tributary.yaml`
(`models.limits.<provider>.concurrency`) caps effective concurrency regardless
of `--concurrency`, so raising the flag alone buys nothing. A cost estimate is
not a time estimate.

Expect **+12%** over the estimate: a retried call is a second full call, and
`judge gave no reason for "<dimension>"` is the common retry.

## What a dimension's number is, and is not

**Instrument** is the share of deliberately broken reports the judge fails.
**Product** is the share of real reports that passed. They are not
interchangeable, and a high instrument figure next to a low product figure is
the instrument working.

Two rules that follow:

- **A saturated instrument supports no claim.** Before controls, all four
  dimensions passed 100% of stored reports. That figure looked like evidence
  and was evidence of nothing.
- **A validated instrument that condemns the product is not a failure.** If a
  floor rises and the product pass rate falls, the instrument got sharper.

## Common rationalizations

| Excuse | Required action |
| ------ | --------------- |
| "The judge is lenient, tighten the check." | Measure the control first. Ten of fourteen `label_only` rewrites once deleted no sentence while the judge was accused of blindness. |
| "The target is 0.95, so set the floor to 0.95." | The floor is the figure just measured. A floor above it is a wish, and `floor set` refuses one. |
| "It validates at five controls, ship it." | Five is the minimum that means anything. One miss moves the rate twenty points, so report the count beside the rate. |
| "The check fires on the control, so it works." | A check that fires on everything measures nothing. Read the off-target rate before calling a dimension validated. |
| "Edit `floor.yaml` so the CI check passes." | The file follows a measurement. Change the measurement. |
| "One repeat is enough to see if it fires." | A 1-rep run cannot produce a kappa, so it cannot validate anything. It is a detection check only. |

## Red flags

- A control accepted without measuring whether it carries the defect
- `--reps 1` presented as validation
- A floor moved by hand, or `--allow-lower` used without a reason in the commit
- A dimension called validated while its off-target rate is above 0.20
- A confirmation carried onto control text that changed underneath it
- A check narrowed until the control passes
- Changing a transform without rebuilding the set, then reporting the old figures

## Under pressure

- "We need this dimension green for the release." → A floor that follows a wish measures nothing. Report it unvalidated, or do the check work.
- "Just widen the regex until it catches the control." → Measure what the widen catches on the originals. A pattern that fires on ordinary prose is not a control either.
- "Skip the confirmations, the rewrites look fine." → A model-written control is an opinion until a person has read the pair. Ship the figure unvalidated instead.

## Verification

- [ ] The current floor was read, and the target is above it
- [ ] `floor gap` named the missed controls before any check was edited
- [ ] Each miss was classified as control, check, target or noise
- [ ] The control was measured against its original before the check was blamed
- [ ] `--reps 3` or more, and the sample was deep enough for five confirmed controls
- [ ] `summarise` applied the confirmations, and the status line was read
- [ ] Off-target was checked, not only sensitivity
- [ ] The floor was recorded only after the instrument validated, or the reason it was not is stated
- [ ] The commit subject is one sentence naming what the diff does

## Do not

- Edit `floor.yaml` by hand
- Soften a check to make a control pass
- Run `--reps 1` and call it validation
- Trust a control the operator has not confirmed
- Blame the judge before measuring the control
- Regenerate a control set without checking `confirmations.yaml` survived

## Output

```text
## Floor target — <dimension> → <target>

### Baseline
- sensitivity / kappa / off-target / status: …

### Gap
- missed controls: <transformation> × <check id>
- cause per miss: control / check / target / noise

### Change
- <file>: <what the check now asks>

### Measured
- <label>: sensitivity … kappa … off-target … status
- cost: $… · wall clock: … min

### Floor
- recorded: <dimension> <old> → <new> | not recorded: <why>

### Next
- <the remaining gap, or nothing>
```
