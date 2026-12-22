---
name: research-quality
description: >
  Run one or more research-quality passes for any method (literature-review,
  compare-sources, build-a-timeline, simple-retrieval) against questions drawn
  from the example-question pool or a private set under an explicit cost cap,
  write a human-readable review report from the tracked template under a
  gitignored path, and stop for human approval. Also ingests exported beta-tester
  feedback bundles (F09) into the same finding list, and profiles/tunes Go API
  performance (pprof) and Postgres/ParadeDB RAG workload performance under load.
  Never fixes anything automatically. Manual only — /research-quality <methods>
  <questions-per-method> <cost-cap-usd>.
disable-model-invocation: true
allowed-tools: Read, Grep, Glob, Bash, AskQuestion
---

# /research-quality — run research-quality passes, read beta feedback, profile the stack

This skill orchestrates the existing evaluation machinery (`tributary-cli eval
run`, the stored reports and debug bundles, and the example-question pool). It
is not a new CLI command and it adds no runner. It runs real research sessions
over the questions the operator selects, inspects what came back, fills the
tracked report template, writes the report under `backend/evals/out/research-quality/<run-id>/`,
and **stops**. Selecting approved findings is the only route to a fix, and that
fix is a separate, human-approved slice with tests.

## Arguments

```text
/research-quality <methods> <questions-per-method> <cost-cap-usd>
/research-quality literature-review,compare-sources,build-a-timeline,simple-retrieval 2 5.00
```

- `methods`: one or more of `literature-review`, `compare-sources`,
  `build-a-timeline`, `simple-retrieval`. All four are the standard pass.
- `questions-per-method`: how many questions to draw per method from the pool.
- `cost-cap-usd`: the **explicit cap** for the whole pass. It is confirmed with
  the human before any paid call. `research.job_budget_usd: 0.25` still bounds
  each individual job.

## Hard constraints

1. **Never fix anything automatically.** The skill stops at the report and the
   approval gate. No prompt edit, harness change, code change or test may happen
   from a finding until the human marks that finding `approved`.
2. **Explicit cost cap confirmed at run time.** Ask the human to confirm the
   dollar cap via `AskQuestion` before running `eval run` without `--dry-run`.
   The cap is passed to `--max-cost`. Never run a paid pass without it.
3. **Private output only.** Every report and finding derived from the live
   corpus goes under the gitignored `backend/evals/out/research-quality/<run-id>/`.
   Tracked files stay neutral: no corpus text, no corpus names, no private terms.
4. **No paid calls in tests, lint or CI.** Only a live manual pass, under the
   confirmed cap, calls a model provider.
5. **Record the question identity.** Every question row records the exact
   question text, its pool id, and the method, so the same question can be
   re-run later and compared before/after across harness changes.

## Procedure

### 1. Confirm the pass

Ask the human for the methods, questions per method, and the dollar cap with
`AskQuestion`. Do not start without an explicit yes to the cap.

### 2. Draw questions

Questions come from the example-question pool or a private set.

**From the pool (default).** Read the pool either from the running API or from
the database:

```bash
curl -s "$TRIBUTARY_BASE_URL/v1/research/suggestions" | jq '.pools'
```

The API returns `{question, claim, works}` per method with no stored row id, so
the report's pool id is `<method>#<1-based-index>` (for example
`compare-sources#2`). When reading the table directly, use the stored id:

```sql
SELECT id, method, question FROM research_suggestions
WHERE method = '<method>' ORDER BY id;
```

Then the pool id is `<method>:<id>`.

**From a private set (optional).** A private question set outside
`backend/evals/sample/` (for example under `backend/evals/out/` or a configured
path) is recorded as `<set-name>:<question-id>`. Never copy a private set into
tracked files.

Take at most `questions-per-method` per method. Keep the exact question text as
returned, including its identifier and method.

### 3. Write a runnable question set

Write a temporary YAML set under `backend/evals/out/research-quality/<run-id>/set.yaml`
(never tracked). Each question carries `id`, `question`, `kind`, `class`,
`mode: research`, `method` (one of `literature-review`, `compare-sources`,
`build-a-timeline`, `simple-retrieval`; omitted means `literature-review`) and
`content_types` so the eval runner and judge accept it.
Keep the pool id and method on each entry (in `id` or a `notes` line) so the
report can map back exactly.

### 4. Dry run, then the capped run

```bash
tributary-cli eval run \
  --set backend/evals/out/research-quality/<run-id>/set.yaml \
  --out backend/evals/out/research-quality/<run-id>/ \
  --baselines research \
  --max-cost <cost-cap-usd> --dry-run
```

Read the printed plan and estimate. Confirm it stays within the cap the human
approved, then run the same command without `--dry-run`. Every run is manual and
paid; there is no CI invocation. When the cap is hit, the runner records skipped
questions in `report.json`; do not silently drop them from the report.

**API mode (profiling).** To generate live API load for `pprof` while scoring the
same set, pass the live API coordinates (or rely on `identity.eval_client_id` and
`TRIBUTARY_IDENTITY__EVAL_CLIENT_SECRET` in the config/env):

```bash
tributary-cli eval run \
  --set backend/evals/out/research-quality/<run-id>/set.yaml \
  --out backend/evals/out/research-quality/<run-id>/ \
  --baselines research \
  --max-cost <cost-cap-usd> \
  --api-url http://127.0.0.1:8080 \
  --api-client-id tributary-eval \
  --api-client-secret "$TRIBUTARY_IDENTITY__EVAL_CLIENT_SECRET"
```

The CLI drives each job over HTTP (`POST /v1/research`, poll `GET /v1/research/{id}`,
auto-approve at `awaiting_review`) while report judging, spend and debug bundles
stay on direct Postgres reads. The API server's background worker runs the job
steps, and a `timing.json` under the output directory records per-job wall-clock
and state transitions for profiling. Keep API mode sequential and under the same
confirmed cap.

When the host CLI opens Postgres directly (judging, spend, report and bundle
reads), it pings `TRIBUTARY_DB__URL` before any paid work. If that URL names the
Compose service host `db` and it does not resolve on the host, the CLI retries
the same URL with `127.0.0.1` on the published port, so a `.env` written for
containers works unchanged from the host.

### 5. Inspect the reports and bundles

Read `report.json` and the per-question bundles under
`backend/evals/out/research-quality/<run-id>/bundles/`. Extract findings into the
six classes below. For each question, inspect:

- the judged dimensions and any failed verdicts (`failing_check`);
- claim-level verdicts and whether sentences carry citation markers
  (`unsupported_claim`, `uncited_claim`);
- contradictions across a report's sections, or between two methods answering
  the same claim (`inconsistency`);
- missing sections, empty synthesis, missing works, or partial reports
  (`shape_coverage_error`);
- `report.Report.Unanswered` entries where harvest found no evidence
  (`unanswered_subquestion_or_work`);
- whether the cited passage actually supports its sentence
  (`citation_support_failure`);
- timing: whether any stage, kind, idle gap, or write turn is disproportionately
  slow (`slow_stage`), measured from the trace timestamps and the timing
  rollup in the debug bundle.

### 5b. Profile turn duration

Each debug bundle includes explicit trace `started_at`, `finished_at` and
`duration_ms` spans plus a `meta.timing` / `jobs[].timing` rollup with stage
totals, kind totals, slowest spans, idle gaps and critical-path duration.

```bash
python3 .cursor/skills/research-quality/scripts/timing_report.py \
  backend/evals/out/research-quality/<run-id>/bundles/<job-id>.json
```

Explain the gap between wall-clock time and useful work. Classify each
disproportionate span, idle gap, or repeated expensive phase as `slow_stage`
with the measured milliseconds and the stage/kind that owned it. Do not
propose a fix here; record the finding for the approval gate.

### 6. Fill the tracked template and write the report

Copy `.cursor/skills/research-quality/report-template.md` to
`backend/evals/out/research-quality/<run-id>/review.md` and replace every
placeholder with the real values. The question table records exact question
text, pool id and method. Every finding records the class, the question it
belongs to, the evidence, and its approval status (`pending`, `approved`,
`rejected`). When the same question has run before (same pool id and method),
fill the **Before/after comparison** section with the prior run's record and the
current one.

**Regression confirmation is part of every subsequent run.** A dimension that
passed in the prior run and fails now is a **new finding** with class
`regression` (not a repeat of the old finding), and a finding whose check now
passes is recorded as confirmed fixed. State both explicitly in the
Before/after comparison:
- for each previously fixed question, list the dimensions that passed last run
  and whether they still pass now;
- for each currently passing question, confirm zero regressions against the
  prior run for that question;
- if no prior answer exists (a job failed before scoring last run), say the
  prior finding is **unconfirmed**, not fixed.

### 7. Stop at the approval gate

Present the report path and the finding table to the human. Mark every finding
`pending`. Do not change any code or prompt. The loop ends here.

### 8. Approved findings → fix slice

Only after a human marks specific findings `approved` does the skill help draft
and apply fixes. For each approved finding:

1. Restate the finding and the evidence from the report.
2. Draft the smallest harness/prompt/code fix with a test that fails before the
   change and passes after. Planned, not applied while status is `pending`.
3. Wait for the human's explicit go-ahead before changing files.
4. Re-run the same question(s) under a new confirmed cap and fill the
   **Before/after comparison** section.

Rejected findings are recorded as `rejected` and are not worked on.

### 9. Beta-tester feedback intake (F09)

When exported beta-feedback bundles exist under `backend/evals/out/beta-feedback/`
(one self-contained JSONL line per submitted response: frozen conversation snapshot,
report survey, citation ratings, debug bundle, and an `unavailable` list for data
that could not be captured), read them into the **same finding list shape** as the
eval pass. Do not take a tester's word on trust:

1. **Read the bundle, not the database.** Each line carries the report sentence and
   paragraph a citation was rated on, the cited claim, quote, locator, deep link,
   and passage context, plus the producing method, model, prompt version and rubric
   version.
2. **Check each tester claim against the cited passage and evidence.** Label each
   point:
   - `confirmed` — the passage/report supports the tester's complaint (for example
     `claim_not_supported` or `quote_off_topic` where the cited passage text does
     not state the claim);
   - `debatable` — the passage partly supports it, or the disagreement is about
     judgement/scope rather than fact;
   - `unsupported` — the bundle shows the cited passage does state the claim and the
     complaint is mistaken.
3. **Cluster repeated patterns separately from one-off opinions.** A rating reason,
   method, or sentence pattern that recurs across several responses is a pattern;
   a single response is an opinion. Report both, labelled, never pooled.
4. **Map to the finding classes below** with a `finding_source` of `beta_feedback`
   and evidence quoting the bundle id and citation rating. `citation_support_failure`
   and `regression` are the common classes; a survey score or free text is evidence,
   not by itself a confirmed bug.
5. **Human approval is still the only gate.** Proposed fixes wait for `approved`.
   A beta-feedback finding never triggers an automatic prompt or harness change.

### 10. Profiling and tuning Go + Postgres under load

**Every pass runs a Postgres optimization analysis. A pass in API mode also runs
a Go (pprof) analysis.** Neither is optional and neither waits for a separate
invitation: the report template's **Performance evidence** section is filled
for every run, with `Status` set to what the analysis found (applied, proposed,
or `none — no bottleneck found`), and each view names the concrete evidence and
the before/after measurement.

The same loop tunes performance, not only research quality. Profile read-only
first; make only evidence-backed changes. Every concrete host value (paths,
container/stack names, memory limits, measured numbers) stays on the operator's
machine, never in tracked files. Read the six tuning references below before
changing any GUC, index, query or relevance setting:
- https://www.paradedb.com/docs/operate/performance-tuning/overview
- https://www.paradedb.com/docs/reference/full-text/relevance-tuning
- https://deepwiki.com/paradedb/paradedb/7.5-configuration-and-tuning
- https://deepwiki.com/paradedb/sqlalchemy-paradedb/5.3-faceted-search-and-rag
- https://medium.com/@firmanbrilian/indexing-and-data-modeling-strategies-in-paradedb-for-scalable-query-performance-ee9cbf022df6
- https://dev.to/wonderlab/rag-series-3-tuning-these-4-parameters-to-go-from-it-works-to-it-works-well-2kp6

**Go API (pprof), API mode only.** A pass is in API mode when it drives jobs
through the live API (`--api-url`). The API exposes an opt-in profiling surface,
off by default, enabled only by explicit startup flag (`tributary serve --pprof`
or dedicated flag/config; no always-on route, no env override), bound to a
loopback-only listener by default and kept outside auth/OpenAPI. In API mode,
always capture `cpu`, `heap`, `goroutine`, `block` and `mutex` profiles under the
eval's load and read them with `go tool pprof`; report any allocations, goroutine
leaks, lock contention or serialization, or state explicitly that no bottleneck
was found. Never log secrets or document text in profiling output. A direct
(non-API) pass skips Go profiling but still runs the Postgres analysis below.

**Postgres / ParadeDB, every pass.** Run this analysis on every pass and record
it in the report. Before profiling: size the container to its memory limit
(not host RAM), keep swap disabled, verify cgroup current/peak below the limit and
zero OOM events, and set explicit persistent overrides (`shared_buffers`,
`work_mem`, `maintenance_work_mem`, `effective_cache_size`, parallel worker limits,
`temp_buffers`, `shm_size`) so the image auto-tuner cannot overwrite them. Then
profile read-only:
- `pg_stat_statements` top queries by total/max time, calls, rows and shared block
  hits/reads;
- `pg_stat_database` temp files/bytes and deadlocks;
- `pg_stat_user_tables` sequential/index scans and dead tuples;
- `pg_stat_user_indexes` unused indexes; relation/index sizes; autovacuum and bloat;
- `pg_cron` jobs and recent runs for periodic spikes.
Run `VACUUM (ANALYZE)` where appropriate, then `EXPLAIN (ANALYZE, BUFFERS)` on the
hot retrieval shapes: BM25 top-K (confirm the BM25 Top K scan), vector ANN with
`embedding_set_id` and per-query `hnsw.ef_search`/`iterative_scan`, filtered
BM25/vector variants (kind, dates, topics, language, provider, document ids,
prose-only), RRF candidate fetch and locator joins. Validate `paradedb.schema`,
`paradedb.index_fields`, `paradedb.layer_sizes`, `paradedb.explain_score`, the
custom-scan/join-scan/segmented-top-K toggles, merge policy, `mutable_segment_rows`
and the HNSW build parameters (`m=16`, `ef_construction=64`) before changing them.
Measure recall vs latency (`paradedb.vector_cluster_max_probe`/adaptive probing,
exact vs indexed with `paradedb.enable_custom_scan` off) before tuning vector
search. Change indexes only where scans/spills/sizes justify it; use concurrent
builds for live swaps and raised session maintenance memory for rebuilds. Tune
relevance (`pdb.boost`, `pdb.const`, fuzzy/regex, BM25 parameters) and RAG
parameters (chunk size ~512 with 10–20% overlap as a starting point, top-K, embedding
choice) only with controlled retrieval evals, never ad hoc.

## Finding classes

| Class | Means |
| --- | --- |
| `failing_check` | A judged rubric dimension failed on the report. |
| `regression` | A dimension or check that passed in the previous run of the same question now fails. |
| `unsupported_claim` | A claim has no passage in its evidence that states it. |
| `uncited_claim` | A factual sentence carries no citation marker. |
| `inconsistency` | Sections, or methods answering the same claim, contradict each other. |
| `shape_coverage_error` | Missing/empty sections, missing synthesis, missing works, or a partial report. |
| `unanswered_subquestion_or_work` | A sub-question or work went unanswered by harvest. |
| `citation_support_failure` | A citation points at a passage that does not support its sentence. |
| `beta_feedback` | An exported beta-tester response (survey, citation rating, note) confirmed against the cited passage; carries `source: beta_feedback` and `confirmed`/`debatable`/`unsupported` label. |
| `performance_regression` | A measured latency, query plan, memory/OOM, spill or allocation regression under load; carries the profile or `EXPLAIN ANALYZE` evidence. |

## Do not

- Fix a finding automatically, or edit a prompt or harness file from a report
  before human approval.
- Run `eval run` without `--dry-run` before the human confirms the dollar cap.
- Write a report, set, or bundle outside the gitignored output path.
- Commit corpus text, private question text, or `.private/` contents.
- Create a new CLI command or change the eval runner to own this workflow.
- Treat a beta tester's rating as confirmed without checking the cited passage and evidence.
- Pool one-off opinions with clustered repeated patterns, or pool preference pairs with rubric grades.
- Change a GUC, index, query, relevance or RAG parameter without a profile or `EXPLAIN ANALYZE` showing the bottleneck, or run a paid ingest during tuning.
- Bind `pprof` to a public/non-loopback listener by default or expose it without the explicit opt-in flag.

## Common rationalizations

| Excuse | Required action |
| ------ | --------------- |
| "The finding is obvious and small, I'll just fix it now." | Stop. Mark it `pending` and wait for explicit human approval. |
| "The cap is roughly $5, I'll start without asking." | Confirm the exact cap via `AskQuestion` before the paid run. |
| "The pool question is fine, I'll reword it for the eval set." | Keep the exact question text; rewording breaks the before/after comparison. |
| "I'll put the report in `docs/` so it's easy to read." | Reports over the live corpus live only under `backend/evals/out/`. |
| "The test can hit the real model once." | No test calls a paid API. Use neutral fixtures. |
| "Last run passed, I only need to look for new failures." | Confirm no regression on every previously passing dimension of each re-run question and record it. |
| "The beta tester said it's wrong, so it's a bug." | Check the bundle's cited passage and evidence; label confirmed, debatable or unsupported before proposing anything. |
| "One tester disliked this, let's change the prompt." | Cluster repeated patterns separately from one-off opinions; report both, then wait for approval. |
| "Let's bump `shared_buffers`/`work_mem` or add an index first." | Profile read-only first; change only what `pg_stat_statements`, spill stats or `EXPLAIN ANALYZE` justify, and measure before/after. |
| "Turn pprof on and expose it on the API port." | Keep it opt-in, loopback-only by default, outside auth/OpenAPI; no env override. |
| "Tune relevance and chunk size alongside the GUCs." | Operational tuning first; relevance/RAG parameter changes only with controlled retrieval evals. |

## Red flags

- A code, prompt or harness edit before any finding is `approved`
- A paid `eval run` with no confirmed cap
- A report or question set outside `backend/evals/out/`
- A question row missing its exact text, pool id, or method
- A finding with no class or no evidence
- A subsequent run with no explicit regression check against the prior run
- A tracked file carrying live corpus text or a private term
- A beta-feedback finding marked `confirmed` without the bundle's cited passage/evidence checked
- A GUC, index or query change with no profile/plan evidence, or a `pprof` listener reachable beyond loopback by default
- Host-specific values (container/stack names, memory limits, measured numbers) written into tracked files

## Under pressure

- "We know what's broken, skip the report and patch the prompt." → The report
  and approval gate are the feature. Write the report and stop.
- "Just re-run the same cap, we're close." → Any additional paid run needs a
  fresh confirmed cap.
- "Publish the findings table to the docs site." → Tracked files stay neutral;
  the findings live under the gitignored output path.

## Verification

- [ ] Methods, questions per method and dollar cap were confirmed before the paid run
- [ ] Questions were drawn from the pool or a private set, with exact text, pool id and method recorded
- [ ] `report.json` and bundles were inspected for all six finding classes
- [ ] On a re-run, prior fixes were confirmed fixed, previously passing dimensions were checked for regressions, and any regression was recorded as a new finding
- [ ] The report was written from `report-template.md` under `backend/evals/out/research-quality/<run-id>/review.md`
- [ ] Every finding has a class, evidence and `pending` status
- [ ] No code, prompt or harness file was changed without an approved finding
- [ ] No tracked file carries private material
- [ ] Beta-feedback findings were checked against each bundle's cited passage and evidence, clustered apart from one-offs, and labelled confirmed/debatable/unsupported
- [ ] Performance profiling ran read-only first; every GUC/index/query change cites its `pg_stat_statements`, spill or `EXPLAIN ANALYZE` evidence, and Go profiles used the opt-in loopback-only `pprof` surface
- [ ] The Postgres optimization analysis ran on this pass and is recorded in the report's Performance evidence section (apply, propose, or state no bottleneck)
- [ ] In API mode, the Go (pprof) analysis ran under the eval's load and is recorded in the report (apply, propose, or state no bottleneck)
- [ ] Relevance/RAG parameter changes were validated with controlled retrieval evals; host-specific values stayed local
