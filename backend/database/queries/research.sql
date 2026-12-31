-- name: CountOwnedResearchJobsSince :one
SELECT count(*)::bigint AS n
FROM research_jobs
WHERE owner_subject = sqlc.arg(owner_subject)
  AND created_at >= sqlc.arg(since)::timestamptz;

-- name: CountOwnedResearchJobs :one
SELECT count(*)::bigint AS n
FROM research_jobs
WHERE owner_subject = sqlc.arg(owner_subject);

-- name: InsertResearchJob :one
INSERT INTO research_jobs (
  id, owner_subject, question, state, method, budget_usd, request_id, follow_up_of, focus_works, focus_only
) VALUES (
  $1, $2, $3, 'planning', $4, $5, $6, sqlc.narg(follow_up_of)::uuid, sqlc.arg(focus_works)::text[],
  sqlc.arg(focus_only)::boolean
)
RETURNING id, owner_subject, question, state, method, budget_usd, spend_usd,
  review_rounds, evidence_count, error, request_id, lease_until, leased_by,
  created_at, updated_at, follow_up_of, focus_works, focus_only,
  include_journalism, news_mode, kinds, published_after, published_before, range_stated;

-- name: InsertResearchReservation :exec
INSERT INTO usage_reservations (subject, kind, request_id, estimate_usd)
VALUES ($1, 'research', $2, $3);

-- name: DeleteResearchReservation :exec
DELETE FROM usage_reservations WHERE request_id = $1;

-- name: GetResearchJob :one
SELECT id, owner_subject, question, state, method, budget_usd, spend_usd,
  review_rounds, evidence_count, error, request_id, lease_until, leased_by,
  created_at, updated_at, plan, plan_revision, follow_up_of, focus_works, focus_only,
  fallback_pinned, fallback_reason,
  include_journalism, news_mode, kinds, published_after, published_before, range_stated,
  checkpoint
FROM research_jobs
WHERE id = $1;

-- name: SetResearchFallbackPinned :exec
UPDATE research_jobs
SET fallback_pinned = sqlc.arg(fallback_pinned)::boolean,
  fallback_reason = sqlc.arg(fallback_reason)::text,
  updated_at = now()
WHERE id = sqlc.arg(id);

-- name: SetResearchScope :exec
UPDATE research_jobs SET
  include_journalism = sqlc.arg(include_journalism)::boolean,
  news_mode = sqlc.arg(news_mode)::text,
  kinds = sqlc.arg(kinds)::text[],
  published_after = sqlc.narg(published_after)::timestamptz,
  published_before = sqlc.narg(published_before)::timestamptz,
  range_stated = sqlc.arg(range_stated)::boolean,
  updated_at = now()
WHERE id = sqlc.arg(id);

-- name: SetResearchPlan :exec
UPDATE research_jobs
SET plan = sqlc.arg(plan)::jsonb
WHERE id = sqlc.arg(id);

-- name: ListResearchJobs :many
SELECT id, owner_subject, question, state, method, plan, updated_at, conversation_id
FROM research_jobs
WHERE owner_subject = sqlc.arg(owner_subject)
ORDER BY created_at DESC, id
LIMIT sqlc.arg(row_limit)::int;

-- name: UpdateResearchPlanAwaitingReview :one
-- The concurrency guard is the monotonic revision, and it is in SQL so two
-- editors cannot both win.
--
-- It used to compare `plan->>'version'`, which is the plan *prompt's* metadata
-- string and is preserved across every revision — so two callers both passed and
-- the last write won. `plan_revision` is an integer that only ever increases, so
-- the second caller holding the old number is refused.
--
-- `method` is written too, and that is not redundant with the plan's own JSON.
-- The job column is what the API returns as the job's method, so a plan revised
-- to a different method left the column saying the old one: the response, and
-- the next reload, both reported the method the reader had just changed away
-- from, and the picker snapped back.
--
-- RETURNING the new revision means the caller can hand the next edit the number
-- it should hold, without a second read that could race.
UPDATE research_jobs
SET plan = sqlc.arg(plan)::jsonb,
    method = COALESCE(NULLIF(sqlc.arg(method)::text, ''), method),
    plan_revision = plan_revision + 1,
    updated_at = now()
WHERE id = sqlc.arg(id)
  AND state = 'awaiting_review'
  AND plan_revision = sqlc.arg(expected_revision)::int
RETURNING plan_revision;

-- name: ClaimResearchJob :one
UPDATE research_jobs AS j
SET lease_until = now() + make_interval(secs => sqlc.arg(lease_seconds)::int),
    leased_by = sqlc.arg(worker),
    updated_at = now()
WHERE j.id = (
  SELECT id FROM research_jobs
  WHERE state IN ('planning', 'harvesting', 'writing', 'reviewing')
    AND (lease_until IS NULL OR lease_until < now())
  ORDER BY created_at, id
  FOR UPDATE SKIP LOCKED
  LIMIT 1
)
RETURNING id, owner_subject, question, state, method, budget_usd, spend_usd,
  review_rounds, evidence_count, error, request_id, lease_until, leased_by,
  created_at, updated_at, plan, follow_up_of, focus_works, focus_only,
  fallback_pinned, fallback_reason, include_journalism, news_mode, kinds, published_after, published_before, range_stated, checkpoint;

-- name: ClaimResearchJobByID :one
UPDATE research_jobs AS j
SET lease_until = now() + make_interval(secs => sqlc.arg(lease_seconds)::int),
    leased_by = sqlc.arg(worker),
    updated_at = now()
WHERE j.id = sqlc.arg(id)
  AND j.state IN ('planning', 'harvesting', 'writing', 'reviewing')
  AND (j.lease_until IS NULL OR j.lease_until < now())
RETURNING id, owner_subject, question, state, method, budget_usd, spend_usd,
  review_rounds, evidence_count, error, request_id, lease_until, leased_by,
  created_at, updated_at, plan, follow_up_of, focus_works, focus_only,
  fallback_pinned, fallback_reason, include_journalism, news_mode, kinds, published_after, published_before, range_stated, checkpoint;

-- name: ReleaseResearchLease :exec
UPDATE research_jobs
SET lease_until = NULL, leased_by = '', updated_at = now()
WHERE id = $1 AND leased_by = $2;

-- name: RenewResearchLease :execrows
-- A step that outlives the lease would be reclaimed and restarted while it is
-- still working. The worker extends its own lease while the step runs.
UPDATE research_jobs
SET lease_until = now() + make_interval(secs => sqlc.arg(lease_seconds)::int)
WHERE id = sqlc.arg(id)
  AND leased_by = sqlc.arg(worker)
  AND state = sqlc.arg(state);

-- name: FinishResearchJob :execrows
UPDATE research_jobs
SET state = sqlc.arg(next_state),
    spend_usd = sqlc.arg(spend_usd),
    evidence_count = sqlc.arg(evidence_count),
    review_rounds = sqlc.arg(review_rounds),
    error = sqlc.arg(error),
    checkpoint = sqlc.arg(checkpoint)::text,
    lease_until = NULL,
    leased_by = '',
    updated_at = now()
WHERE id = sqlc.arg(id)
  AND state = sqlc.arg(from_state)
  AND leased_by = sqlc.arg(worker);

-- name: NextResearchEventSequence :one
SELECT (COALESCE(max(sequence), 0) + 1)::int AS sequence
FROM research_events
WHERE job_id = $1;

-- name: InsertResearchEvent :exec
INSERT INTO research_events (job_id, sequence, from_state, to_state, actor, details)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: InsertResearchEffect :exec
INSERT INTO research_effects (job_id, state, sequence) VALUES ($1, $2, $3);

-- name: CountResearchEffects :one
SELECT count(*)::bigint AS n FROM research_effects WHERE job_id = $1;

-- name: CountResearchEvents :one
SELECT count(*)::bigint AS n FROM research_events WHERE job_id = $1;

-- name: ApproveResearchJob :execrows
UPDATE research_jobs
SET state = CASE
        WHEN checkpoint = 'post_harvest' THEN 'writing'
        WHEN plan IS NULL OR plan::text = '' THEN 'planning'
        ELSE 'harvesting'
    END,
    checkpoint = '',
    updated_at = now()
WHERE id = $1 AND state = 'awaiting_review';

-- name: CancelResearchJob :execrows
UPDATE research_jobs
SET state = 'cancelled', lease_until = NULL, leased_by = '', updated_at = now()
WHERE id = $1 AND state NOT IN ('done', 'failed', 'cancelled');

-- name: StopResearchJob :execrows
-- A stop is the human's pause, not an ending: the plan goes back to review so the
-- reader can change it and resume. Completed harvests, evidence, evidence count and
-- review rounds are preserved so an unchanged plan picks up where it left off.
UPDATE research_jobs
SET state = 'awaiting_review', checkpoint = '', lease_until = NULL, leased_by = '',
    error = '', attempts = 0, attempt_state = '', updated_at = now()
WHERE id = sqlc.arg(id)
  AND state IN ('planning', 'harvesting', 'writing', 'reviewing');

-- name: ClearResearchHarvest :exec
-- A stop discards what the harvest had read, because the plan it read for is about
-- to be editable: keeping a finished sub-question would let a rewritten line be
-- skipped and the report cite evidence for the line the reader replaced.
DELETE FROM research_harvests WHERE job_id = sqlc.arg(job_id);

-- name: ClearResearchEvidence :exec
DELETE FROM research_evidence WHERE job_id = sqlc.arg(job_id);

-- name: ClearResearchCheckpoint :exec
DELETE FROM research_harvests WHERE job_id = sqlc.arg(job_id);
DELETE FROM research_evidence WHERE job_id = sqlc.arg(job_id);
UPDATE research_jobs
SET evidence_count = 0, review_rounds = 0, checkpoint = '', updated_at = now()
WHERE id = sqlc.arg(job_id);

-- name: SetResearchCheckpoint :exec
UPDATE research_jobs
SET checkpoint = sqlc.arg(checkpoint)::text, updated_at = now()
WHERE id = sqlc.arg(id);

-- name: ResolveDocumentByTitle :one
-- Turns a titled work the question names into the one document the corpus
-- holds, so a sub-question about a book can be scoped to that book instead of
-- competing with every article written about it. Deliberately an exact
-- case-insensitive match: a fuzzy match would silently scope a question to the
-- wrong work, which is worse than not scoping at all.
--
-- Authors and the publication year come back too: the plan's "works" section
-- names the sources a job is grounded in, and the corpus record is the only
-- place that knows when a work was published. The model's own guess at a year
-- is not a citation.
SELECT d.id, d.title, d.authors, EXTRACT(YEAR FROM d.published_at)::int AS published_year,
  d.kind,
  COALESCE(d.canonical_url, '')::text AS canonical_url,
  COALESCE(d.media_url, '')::text AS media_url
FROM documents d
WHERE lower(d.title) = lower(sqlc.arg(title))
ORDER BY d.id
LIMIT 1;

-- name: MatchDocumentByTitleSubstring :many
-- Candidate documents for a title the plan named loosely.
--
-- The plan is written by a model that has never seen this corpus, so it shortens
-- a title to the part a person says out loud: "Collected Essays" for
-- "Collected Essays: A Selection". Exact resolution
-- missed it, the work was neither scoped nor shown, and the report cited one
-- source while the plan promised two.
--
-- This returns every candidate rather than one row, because the caller must
-- decide. A substring can match several works, and picking one here would be the
-- silent wrong scope that ResolveDocumentByTitle deliberately avoids; the store
-- accepts the match only when exactly one document matches.
SELECT d.id, d.title, d.authors, EXTRACT(YEAR FROM d.published_at)::int AS published_year,
  d.kind,
  COALESCE(d.canonical_url, '')::text AS canonical_url,
  COALESCE(d.media_url, '')::text AS media_url
FROM documents d
WHERE d.title ILIKE '%' || sqlc.arg(title)::text || '%'
ORDER BY d.id
LIMIT sqlc.arg(row_limit)::int;

-- name: RecordResearchStepFailure :one
-- Counts one failed step and moves the job to failed when the budget is spent.
--
-- Both in one statement, so the count can never be recorded without the
-- matching decision. The previous behaviour - release the lease and commit
-- nothing - retried a deterministic failure forever.
--
-- The count resets when the failing state differs from the one already counted,
-- which is what makes it "consecutive failures in this state". The review loop
-- re-enters writing, and that second pass gets its own budget.
UPDATE research_jobs
SET attempts = CASE WHEN attempt_state = sqlc.arg(state)::text THEN attempts + 1 ELSE 1 END,
    attempt_state = sqlc.arg(state)::text,
    state = CASE
      WHEN (CASE WHEN attempt_state = sqlc.arg(state)::text THEN attempts + 1 ELSE 1 END)
           >= sqlc.arg(max_attempts)::int
        THEN 'failed'
      ELSE state
    END,
    error = CASE
      WHEN (CASE WHEN attempt_state = sqlc.arg(state)::text THEN attempts + 1 ELSE 1 END)
           >= sqlc.arg(max_attempts)::int
        THEN sqlc.arg(reason)::text
      ELSE error
    END,
    lease_until = NULL,
    leased_by = '',
    updated_at = now()
WHERE id = sqlc.arg(id)
  AND state = sqlc.arg(state)::text
  AND leased_by = sqlc.arg(worker)::text
RETURNING state, attempts, error;

-- name: ClearResearchStepAttempts :exec
-- A step that committed a transition starts a fresh budget, so a later state
-- that fails is not judged by an earlier state's mistakes.
UPDATE research_jobs
SET attempts = 0, attempt_state = ''
WHERE id = sqlc.arg(id);

-- name: SearchDocuments :many
-- Finds works for the plan checkpoint's Sources control.
--
-- Distinct from ResolveDocumentByTitle, and deliberately so. That one is an
-- exact case-insensitive match used to scope a sub-question to a work the
-- question named; a fuzzy match there would silently scope a question to the
-- wrong book. Here the reader is choosing from a list, so a substring match is
-- what they expect, and a wrong hit is visible and rejected.
--
-- A reader types what they remember, which is as often an author or a subject as
-- a title, so all three are searched. Topics are matched through EXISTS rather
-- than a join so one work with two matching subjects is listed once.
--
-- `documents` has no index, so this is a sequential scan. On a local corpus of a
-- few thousand rows that is well under a millisecond; it is the right trade
-- against an index that would need maintaining for every title write. Revisit if
-- a deployment carries six figures of works.
--
-- The kind and year are returned so a picker can disambiguate two works sharing a
-- title, which a bare title list cannot.
--
-- An empty kinds array searches the whole library: a picker with no filter
-- selected must still find works. COALESCE is load-bearing: a caller that passes no
-- kinds at all gives cardinality a NULL, and `NULL = 0` is not true, so without it
-- every search with an unfiltered picker returned nothing.
SELECT d.id,
  d.title,
  d.authors,
  EXTRACT(YEAR FROM d.published_at)::int AS published_year,
  d.kind,
  COALESCE(s.name, '')::text AS source_name,
  COALESCE(d.canonical_url, '')::text AS canonical_url,
  COALESCE(d.media_url, '')::text AS media_url
FROM documents d
LEFT JOIN sources s ON s.id = d.source_id
WHERE (
    d.title ILIKE '%' || sqlc.arg(q)::text || '%'
    OR array_to_string(d.authors, ' ') ILIKE '%' || sqlc.arg(q)::text || '%'
    OR COALESCE(s.name, '') ILIKE '%' || sqlc.arg(q)::text || '%'
    OR EXISTS (
      SELECT 1
      FROM document_topics dt
      JOIN topics t ON t.id = dt.topic_id
      WHERE dt.document_id = d.id
        AND (t.name ILIKE '%' || sqlc.arg(q)::text || '%'
             OR t.slug ILIKE '%' || sqlc.arg(q)::text || '%')
    )
  )
  AND (COALESCE(cardinality(sqlc.arg(kinds)::text[]), 0) = 0 OR d.kind = ANY(sqlc.arg(kinds)::text[]))
  AND NOT EXISTS (
    SELECT 1 FROM unnest(COALESCE(sqlc.arg(excluded)::text[], '{}'::text[])) AS ex(title)
    WHERE lower(ex.title) = lower(d.title)
  )
ORDER BY (d.title ILIKE '%' || sqlc.arg(q)::text || '%') DESC, d.title, d.id
LIMIT sqlc.arg(row_limit)::int OFFSET sqlc.arg(row_offset)::int;

-- name: CountSourceMatches :one
-- Counts the works a SearchDocuments page is drawn from, so a picker can say "1-20
-- of 3,053" rather than implying its first page is the whole library.
--
-- Matched is counted before the excluded titles are removed. Without it a picker whose
-- every match was already chosen would report no match at all, which is the same lie
-- the unfiltered list used to tell: the work exists, the reader already has it.
--
-- The predicate must stay in step with SearchDocuments: a count that disagreed with
-- the rows would make the last page wrong, which is worse than not paging at all.
WITH matches AS (
  SELECT d.title,
    EXISTS (
      SELECT 1 FROM unnest(COALESCE(sqlc.arg(excluded)::text[], '{}'::text[])) AS ex(title)
      WHERE lower(ex.title) = lower(d.title)
    ) AS chosen
  FROM documents d
  LEFT JOIN sources s ON s.id = d.source_id
  WHERE (
      d.title ILIKE '%' || sqlc.arg(q)::text || '%'
      OR array_to_string(d.authors, ' ') ILIKE '%' || sqlc.arg(q)::text || '%'
      OR COALESCE(s.name, '') ILIKE '%' || sqlc.arg(q)::text || '%'
      OR EXISTS (
        SELECT 1
        FROM document_topics dt
        JOIN topics t ON t.id = dt.topic_id
        WHERE dt.document_id = d.id
          AND (t.name ILIKE '%' || sqlc.arg(q)::text || '%'
               OR t.slug ILIKE '%' || sqlc.arg(q)::text || '%')
      )
    )
    AND (COALESCE(cardinality(sqlc.arg(kinds)::text[]), 0) = 0 OR d.kind = ANY(sqlc.arg(kinds)::text[]))
)
SELECT count(*) FILTER (WHERE NOT chosen)::bigint AS total,
  count(*)::bigint AS matched
FROM matches;
