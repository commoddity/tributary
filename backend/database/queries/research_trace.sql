-- name: InsertResearchTrace :exec
INSERT INTO research_trace (
  job_id, started_at, finished_at, duration_ms, stage, sub_question_id, turn, kind, payload
)
VALUES (
  sqlc.arg(job_id), sqlc.arg(started_at), sqlc.arg(finished_at), sqlc.arg(duration_ms),
  sqlc.arg(stage), sqlc.arg(sub_question_id), sqlc.arg(turn), sqlc.arg(kind), sqlc.arg(payload)::jsonb
);

-- name: ListResearchTrace :many
SELECT id, at, started_at, finished_at, duration_ms, stage, sub_question_id, turn, kind, payload
FROM research_trace
WHERE job_id = $1
ORDER BY id;
