-- name: GetUsageSettings :one
SELECT id, daily_quick, daily_research, monthly_cap_usd, updated_at
FROM usage_settings
WHERE id;

-- name: UpdateUsageSettings :exec
UPDATE usage_settings
SET daily_quick = sqlc.arg(daily_quick),
  daily_research = sqlc.arg(daily_research),
  monthly_cap_usd = sqlc.arg(monthly_cap_usd),
  updated_at = now()
WHERE id;

-- name: InsertUsageEvent :exec
INSERT INTO usage_events (
  subject, kind, request_id, conversation_id, job_id, provider, model,
  input_tokens, output_tokens, reasoning_tokens, cached_input_tokens, cost_usd,
  route_reason
)
VALUES (
  sqlc.arg(subject), sqlc.arg(kind), sqlc.arg(request_id),
  sqlc.narg(conversation_id), sqlc.narg(job_id),
  sqlc.arg(provider), sqlc.arg(model),
  sqlc.arg(input_tokens), sqlc.arg(output_tokens),
  sqlc.arg(reasoning_tokens), sqlc.arg(cached_input_tokens),
  sqlc.arg(cost_usd), sqlc.arg(route_reason)
);

-- name: DeleteUsageReservation :exec
DELETE FROM usage_reservations WHERE request_id = sqlc.arg(request_id);

-- name: CountDailyQuickRequests :one
-- One answered question counts once, however many model calls it made.
SELECT count(DISTINCT request_id)::bigint AS daily_count
FROM usage_events
WHERE subject = sqlc.arg(subject)
  AND kind = 'quick'
  AND created_at >= sqlc.arg(since)::timestamptz;

-- name: SumMonthlySpend :one
SELECT COALESCE(sum(cost_usd), 0)::numeric AS spend_usd
FROM usage_events
WHERE subject = sqlc.arg(subject)
  AND created_at >= sqlc.arg(since)::timestamptz;

-- name: SumOutstandingReservations :one
-- Reservations that may still belong to a request in flight.
--
-- A reservation is created before a request runs and deleted when it settles or
-- is cancelled. A request that dies without settling — a crash, or a job row
-- deleted by hand — leaves its reservation behind forever, and the sum is
-- compared against the monthly cap, so a handful of orphans make every later
-- request fail with "limit reached: cap" against a cap nobody spent.
--
-- The window is the longest a request can plausibly live: a research job is
-- capped at fifteen minutes of wall time and the client gives up after that.
-- Anything older is a leak, and counting it protects nothing.
SELECT COALESCE(sum(estimate_usd), 0)::numeric AS outstanding_usd
FROM usage_reservations
WHERE subject = sqlc.arg(subject)
  AND created_at >= sqlc.arg(since)::timestamptz
  AND created_at >= now() - make_interval(secs => sqlc.arg(max_age_seconds)::int);

-- name: ReserveUsage :one
-- The guard is evaluated in the same statement as the insert, so a concurrent
-- request cannot slip past a check made a moment earlier.
WITH guard AS (
  SELECT
    (SELECT count(DISTINCT request_id)
     FROM usage_events
     WHERE subject = sqlc.arg(subject)
       AND kind = 'quick'
       AND created_at >= sqlc.arg(day_start)::timestamptz) AS daily_count,
    (SELECT COALESCE(sum(cost_usd), 0)
     FROM usage_events
     WHERE subject = sqlc.arg(subject)
       AND created_at >= sqlc.arg(month_start)::timestamptz) AS spend_usd,
    (SELECT COALESCE(sum(estimate_usd), 0)
     FROM usage_reservations
     WHERE subject = sqlc.arg(subject)
       AND created_at >= sqlc.arg(month_start)::timestamptz) AS outstanding_usd
)
-- A non-positive limit is unlimited, so an exempt caller can pass zero for
-- either the daily count or the monthly cap.
INSERT INTO usage_reservations (subject, kind, request_id, estimate_usd)
SELECT sqlc.arg(subject), sqlc.arg(kind), sqlc.arg(request_id), sqlc.arg(estimate_usd)::numeric
FROM guard
WHERE (sqlc.arg(daily_limit)::bigint <= 0 OR guard.daily_count < sqlc.arg(daily_limit)::bigint)
  AND (sqlc.arg(monthly_cap)::numeric <= 0
       OR (guard.spend_usd + guard.outstanding_usd < sqlc.arg(monthly_cap)::numeric
           AND guard.spend_usd + guard.outstanding_usd + sqlc.arg(estimate_usd)::numeric <= sqlc.arg(monthly_cap)::numeric))
RETURNING id, subject, kind, request_id, estimate_usd, created_at;

-- name: ListUsageByJob :many
-- One job's ledger rows, so a debug bundle can show the token split that produced
-- its spend rather than a single figure a reader has to take on trust.
SELECT id, kind, provider, model, input_tokens, output_tokens,
  reasoning_tokens, cached_input_tokens, cost_usd::float8 AS cost_usd,
  route_reason, created_at
FROM usage_events
WHERE job_id = sqlc.arg(job_id)
ORDER BY id;
