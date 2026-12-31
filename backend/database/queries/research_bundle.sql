-- name: ListConversationResearchJobs :many
SELECT id, owner_subject, question, state, method, plan, plan_revision, error,
  budget_usd, spend_usd, review_rounds, evidence_count, follow_up_of,
  focus_works, focus_only, fallback_pinned, created_at, updated_at
FROM research_jobs
WHERE conversation_id = sqlc.arg(conversation_id)
ORDER BY created_at, id;

-- name: ListResearchReports :many
SELECT revision, summary, sections, synthesis, contradictions, open_questions,
  sources, markdown, partial, prompt_write, prompt_review, search_trail,
  relation_dispositions, relations_omitted, created_at
FROM research_reports
WHERE job_id = $1
ORDER BY revision;

-- name: ListResearchEvents :many
SELECT sequence, from_state, to_state, actor, at, details
FROM research_events
WHERE job_id = $1
ORDER BY sequence;
