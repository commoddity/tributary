# T111 — Recommend a pricing model from measured bills

**Status**: Done
**Feature**: F14
**Parent INDEX**: [INDEX.md](../INDEX.md)
**Depends-on**: T106, T110
**Next**: T112
**Layer**: L6
**Behavior change**: no
**Irreversible**: yes

## Description

Path: the operator reads a pricing recommendation grounded in corrected
per-method turn costs. After the bill is true and the admin view can show
it, F14 remeasures simple-retrieval, literature-review, compare-sources
and timeline turns, plus a clarification, on the shipped flat-rate
`openuncensored` chain. The recommendation chooses subscription, usage, or
hybrid, and says what one credit or one included turn would have to cover.
No payment rail is built.

## Status History

| Timestamp | Event | From | To | Details | User |
| --------- | ----- | ---- | -- | ------- | ---- |
| 2026-12-27 | created | — | Pending | stub from the confirmed F14 intent | |
| 2026-12-29 | measured | Pending | InProgress | four method arms and one clarification; $0.177 of the $5 cap | |
| 2026-12-29 | completed | InProgress | Done | `make verify` green; INDEX ✅ | |

## Requirements

- [x] Pause for an explicit human cost cap before any paid remeasure.
- [x] Remeasure at least one corrected turn of each shipped research
      method, and one clarification, using the T105 bill. Record the
      cost, the token split, and whether the turn used fallback.
      **The reader's chain is flat-rate:** `openuncensored` publishes no
      peak sheet, so there is no peak multiple on a reader turn and the
      time of day does not change its price. Only `deepseek/deepseek-flash`
      declares `off_peak`, and it is the judge — an operator line. Report
      the judge's window only if the judge's cost is quoted at all, and
      say which window it was.
- [x] Compare those figures with the 21–23 Dec ranges recorded in the
      F14 intent, and say how much of the gap is the old double count.
- [x] Write the recommendation in this task file: subscription, usage,
      or hybrid; method-weighted credits if hybrid; what the default
      monthly cap and job budget imply for one user at one literature
      review a day.
- [x] The recommendation uses the admin per-user view as the operator
      surface that would support the chosen model. It does not add
      checkout, invoices or a new limit type.
- [x] Private run artefacts stay under gitignored eval paths. Tracked
      notes use neutral wording and the measured dollar figures only.

## Measurement (2026-12-29)

**Cap:** $5 (operator-granted). **Spent:** $0.177 (balance delta $22.476956 → $22.299900).

One question per shipped method on the restored corpus, `glm-5.3-flash-uncensored` as the
only chat and utility hop, `--baselines research`, each arm its own run so the balance delta
is that arm's bill. Cost is the balance delta; the job's own meter is recorded beside it.

| Method | Balance delta | Job meter | Wall | Uncached in | Cached in | Out | Reasoning | Calls |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| literature-review | **$0.055589** | $0.055147 | 11m 39s | 247,492 | 0 | 25,489 | 36,562 | 58 |
| compare-sources | **$0.079802** | $0.074915 | 15m 07s | 269,911 | 7,986 | 66,059 | 35,596 | 56 |
| build-a-timeline | **$0.040460** | $0.040207 | 10m 06s | 156,194 | 0 | 17,535 | 33,634 | 40 |
| simple-retrieval | **$0.001205** | $0.001130 | 24s | 7,665 | 0 | 638 | 0 | 3 |
| clarification | **$0.002303** | $0.007184 incl. judge | — | 18,131 | 0 | 265 | 422 | 1 |

**No turn used the refusal hop.** Every call in all five arms was `openuncensored` /
`glm-5.3-flash-uncensored` on the primary, so no route reason was recorded and the
fallback path contributed nothing to these figures. A turn that does fail over costs
the uncensored model's own rate, which is the same row here, so the figure does not move.

**The clarification delta and meter disagree by design.** The meter's $0.007184 includes
the DeepSeek judge (3,456 cached input, 31,851 input, 1,018 output at the off-peak sheet =
$0.004880). The reader's answer was $0.002304 on GLM. The balance delta, $0.002303, is the
answer alone: the judge runs on a separate account. That is the operator line F14 keeps
separate, and it is **larger than the reader's turn** — a judge call costs about twice what
the answer it scores costs.

### Against the 21–23 Dec figures

The intent's ranges came from the DeepSeek-primary, double-counting meter. Restating this
run's tokens on that meter, then separating the two causes:

| Method | GLM now | DeepSeek, old meter | DeepSeek, double count removed | Double count | Provider switch |
| --- | ---: | ---: | ---: | ---: | ---: |
| literature-review | $0.05515 | $0.07435 | $0.07435 | $0.00000 | $0.01921 |
| compare-sources | $0.07492 | $0.10150 | $0.10031 | $0.00120 | $0.02539 |
| build-a-timeline | $0.04021 | $0.05413 | $0.05413 | $0.00000 | $0.01392 |
| simple-retrieval | $0.00113 | $0.00153 | $0.00153 | $0.00000 | $0.00040 |

**Almost none of the gap is the old double count.** These turns barely cache: cached input
was 0% of input on three methods and 3.0% on compare-sources, so the double-counted tokens
were worth $0.0012 on one method and nothing on the other three. The intent's illustration
that motivated T105 — a plan-only dump with a large cache hit — was a cache-heavy shape that
research turns do not have. The gap is the provider switch, and it is **$0.014–$0.025 per
turn, roughly 25–35% cheaper on GLM**, which matches T127's finding on the same two models.

The intent's ranges ($0.07–$0.11 literature review, $0.11–$0.14 compare-sources,
$0.07–$0.11 timeline, $0.004–$0.007 simple retrieval) land where this run's old-meter
restatement does, so the historical figures were sound as *bills*; they were simply not the
figure the reader's turn now costs.

### What the spread means

Methods differ by **66×** end to end (compare-sources $0.0749 against simple-retrieval
$0.0011). At one turn a day, one method for a month:

| Method | One a day, 30 days |
| --- | ---: |
| compare-sources | $2.25 |
| literature-review | $1.65 |
| build-a-timeline | $1.21 |
| simple-retrieval | $0.03 |

Against the default `$20` monthly cap, one literature review a day uses **8%** of the cap
and compare-sources **11%**. The default `$0.25` job budget is **4.5×** the dearest
measured turn, so it never binds on these four methods and stays a safety stop rather than a
price.

## Recommendation

**Hybrid: a small subscription floor plus method-weighted credits.** The measurements
support the intent's hypothesis and rule out both flat alternatives.

- **Usage alone does not fit the spread.** A single per-question price is either ~$0.03
  (covering simple retrieval, giving away a $0.075 compare-sources turn) or ~$0.08
  (making a 24-second lookup cost 66× what it costs to serve). One price for "a research
  question" is not one product.
- **Subscription alone wastes the cheapest path.** A flat monthly fee that covers a daily
  compare-sources habit must price at the dearest method, so a reader who only ever asks
  quick lookups pays for reports they never run.
- **Method-weighted credits price the work that was done.** Charge per method, not per
  question: a lookup costs what a lookup costs, a report costs what a report costs.

The shape, stated as a tariff and not as code:

| Piece | Value | Basis |
| --- | --- | --- |
| Monthly floor | about **$3** | covers ~2 literature reviews or ~1.3 compare-sources a month, and every lookup a reader is likely to make |
| Credit unit | **1 credit ≈ $0.005** | 100 credits to the $0.50 mark, so every measured turn is a whole-ish number of credits |
| simple-retrieval | **1 credit** ($0.0011, rounded up) | measured |
| build-a-timeline | **8 credits** ($0.040) | measured |
| literature-review | **11 credits** ($0.055) | measured |
| compare-sources | **15 credits** ($0.075) | measured |
| Clarification | **included in the floor** | $0.0023 a turn is under a credit; metering it would cost more to explain than to serve |

A reader on the floor who runs one literature review a day spends 330 credits a month,
about $1.65 — which is the measured bill, so the tariff is the cost plus nothing. The floor
is what makes the cheap paths feel free without giving away the dear ones.

**Two figures the tariff must not hide.** First, the **judge costs more than the answer**
on a clarification ($0.0049 against $0.0023), so a price built only from reader-turn cost
under-recovers by about 2× on that path. The judge is an operator line and should be priced
into the floor, not into a credit. Second, the **OpenUncensored row is one router price**;
the router bills whichever upstream answered and can reach $0.33/Mtok input rather than
$0.11, so a tariff at these rates carries up to a 3× input-cost risk on a bad routing day.
The committed `costing` strategy (cheapest) is what keeps that bounded; a switch to
`throughput` or `random` should re-run this measurement before the tariff is trusted.

**This is a recommendation, not a product.** No checkout, invoice, subscription record or
new limit type is added. The admin per-user view from T110 is the surface that would report
against this tariff: its `by_method` split is already the credits-by-method table, and its
`by_kind` split separates the reader's turn from utility work.

## Commits

| S | Subject | SHA |
| - | ------- | --- |
| S1 | V0B F14 T111 S1 Record the per-method bills and the pricing recommendation. | 945a89ce |
| S2 | V0B F14 T111 S2 Record close-out for the pricing recommendation. | — |

## Verification

- This task file holds the remeasured table and the recommendation.
- `make verify` green; no paid call ran in tests. The run's only paid calls were the five
  arms, capped at $5 and billed at $0.177.
- Run artefacts stay under `backend/evals/out/` and the question sets under
  `.private/evals/`, both gitignored; the numbers above are the only tracked record.
- Definition of done: `planning/checklists/definition-of-done.md`.

## Learnings

**The double count was a cache-shaped bug, and research turns do not cache.** T105's
motivating example was a plan-only dump with a large cached prefix, which made the
retired meter look about 24% high. On four full research turns the cached share of input
was 0% to 3%, so removing the double count was worth $0.0012 once and nothing three times.
The lesson generalises: a corrected formula's saving is proportional to the shape it
corrects, and a fixture chosen for the shape will overstate it. Measure the real traffic
before quoting a percentage.

**A judge is not a rounding error on a cheap path.** The clarification's reader turn cost
$0.0023 and its judge cost $0.0049. On the dearest methods the judge is a small fraction;
on the cheapest it is 2× the answer. Any tariff derived from reader-turn cost alone must
add the operator lines per *path*, not per turn, or the cheapest product subsidises the
judge.

**A balance delta and a meter answer different questions, and here that was the finding.**
The clarification's meter ($0.0072) exceeded its balance delta ($0.0023) by exactly the
judge's cost, because the judge runs on a separate account. That is why the two figures
are recorded side by side rather than reconciled: the delta is what the reader's turn
cost the operator's router account, and the meter is what the whole turn cost across
accounts. Neither is wrong; mixing them would be.

**A router price row is a floor, not a price.** The committed `openuncensored` row records
the cheapest upstream meeting the speed floor, and the same model can bill up to 3× on
input when the router sends the call elsewhere. A tariff built on the row is correct only
while the cheapest strategy is in force, so the strategy and the tariff have to be
revisited together.

## Manual test

1. Confirm the shipped chain is flat-rate, so a turn has one price:
   `rg -n "off_peak" -A 5 tributary.template.yaml`
   Success: the only `off_peak` block sits under `provider: deepseek`, and the
   `openuncensored` rows have none.
2. Confirm the cap that bounded this run: the task's **Measurement** section records
   $0.177 spent against $5.00, with the starting and final balances.
3. Read the per-method table in **Measurement**.
   Success: four methods plus a clarification, each with a balance delta, a meter figure,
   a token split and a call count, and no method used the refusal hop.
4. Open the admin console's Spend section, **Who spent what**.
   Success: the `by_method` column is the same split the recommendation's credit table
   is built from, and `by_kind` separates the reader's turn from utility work.
5. `curl -s -H "Authorization: Bearer $ADMIN_TOKEN" localhost:8080/v1/admin/pricing | jq '.users[] | {email, by_method}'`
   Success: each user's cost per research method, which is the table a credit tariff
   would report against.

## Notes

- The earlier hybrid-plus-credits sketch is a hypothesis to test
  against the corrected bills.
- F13 book-study is out of scope until that method ships; say so if
  it is still unbuilt at remeasure time.
- Eval judge cost stays an operator line, separate from the reader's
  turn cost. This run measured it: $0.0049 against a $0.0023 answer.
- The reader's chain is flat-rate (`openuncensored` publishes no peak
  sheet), so a turn has one price. A peak multiple exists only on the
  DeepSeek judge.
