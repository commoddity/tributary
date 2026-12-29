-- name: MonthPricingRows :many
-- One row per subject, usage kind, research method, provider, model and route reason,
-- so the admin screen folds a month's bill without one query per user. `method` comes
-- from the job a row belongs to; a utility row has no job and lands under an empty
-- method rather than being dropped.
SELECT
  e.subject,
  e.kind,
  COALESCE(j.method, '')::text AS method,
  e.provider,
  e.model,
  e.route_reason,
  COALESCE(sum(e.input_tokens), 0)::bigint AS input_tokens,
  COALESCE(sum(e.cached_input_tokens), 0)::bigint AS cached_input_tokens,
  COALESCE(sum(e.output_tokens), 0)::bigint AS output_tokens,
  COALESCE(sum(e.reasoning_tokens), 0)::bigint AS reasoning_tokens,
  COALESCE(sum(e.cost_usd), 0)::float8 AS cost_usd
FROM usage_events e
LEFT JOIN research_jobs j ON j.id::text = e.job_id
WHERE e.created_at >= sqlc.arg(since)::timestamptz
GROUP BY e.subject, e.kind, COALESCE(j.method, ''), e.provider, e.model, e.route_reason
ORDER BY e.subject, e.kind, method, e.provider, e.model, e.route_reason;

-- name: MonthJobsForSubject :many
-- One user's research jobs for the month. The question is deliberately not selected:
-- the admin pricing view shows a job's method and bill, never what the reader asked.
SELECT id, method, spend_usd::float8 AS spend_usd, state, fallback_pinned, fallback_reason,
  created_at
FROM research_jobs
WHERE owner_subject = sqlc.arg(owner_subject)
  AND created_at >= sqlc.arg(since)::timestamptz
ORDER BY created_at DESC;
