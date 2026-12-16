-- name: InsertResearchReport :exec
INSERT INTO research_reports (
  job_id, revision, summary, sections, synthesis, contradictions,
  open_questions, sources, markdown, partial, prompt_write, prompt_review
) VALUES (
  sqlc.arg(job_id), sqlc.arg(revision), sqlc.arg(summary),
  sqlc.arg(sections)::jsonb, sqlc.arg(synthesis)::jsonb,
  sqlc.arg(contradictions)::jsonb, sqlc.arg(open_questions)::jsonb,
  sqlc.arg(sources)::jsonb, sqlc.arg(markdown), sqlc.arg(partial),
  sqlc.arg(prompt_write), sqlc.arg(prompt_review)
)
ON CONFLICT (job_id, revision) DO UPDATE SET
  summary = EXCLUDED.summary,
  sections = EXCLUDED.sections,
  synthesis = EXCLUDED.synthesis,
  contradictions = EXCLUDED.contradictions,
  open_questions = EXCLUDED.open_questions,
  sources = EXCLUDED.sources,
  markdown = EXCLUDED.markdown,
  partial = EXCLUDED.partial,
  prompt_write = EXCLUDED.prompt_write,
  prompt_review = EXCLUDED.prompt_review;

-- name: LatestResearchReport :one
-- The final report for a job: the one citing the most evidence, then the newest. A review
-- round can write a narrower report than the pass before it, and shipping that one threw
-- away evidence the job had already read — one run's third revision cited 30 sources where
-- its second cited 44.
SELECT revision, summary, sections, synthesis, contradictions, open_questions,
  sources, markdown, partial, created_at
FROM research_reports
WHERE job_id = $1
ORDER BY jsonb_array_length(sources) DESC, revision DESC
LIMIT 1;

-- name: SetResearchReportReviewVersion :exec
UPDATE research_reports
SET prompt_review = sqlc.arg(prompt_review)
WHERE job_id = sqlc.arg(job_id) AND revision = sqlc.arg(revision);
