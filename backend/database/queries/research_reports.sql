-- name: InsertResearchReport :exec
INSERT INTO research_reports (
  job_id, revision, summary, sections, synthesis, contradictions,
  glossary, open_questions, sources, markdown, partial, prompt_write, prompt_review,
  search_trail, open_questions_edited, open_questions_dismissed,
  relation_dispositions, relations_omitted
) VALUES (
  sqlc.arg(job_id), sqlc.arg(revision), sqlc.arg(summary),
  sqlc.arg(sections)::jsonb, sqlc.arg(synthesis)::jsonb,
  sqlc.arg(contradictions)::jsonb, sqlc.arg(glossary)::jsonb,
  sqlc.arg(open_questions)::jsonb,
  sqlc.arg(sources)::jsonb, sqlc.arg(markdown), sqlc.arg(partial),
  sqlc.arg(prompt_write), sqlc.arg(prompt_review),
  sqlc.arg(search_trail)::jsonb,
  sqlc.arg(open_questions_edited)::jsonb, sqlc.arg(open_questions_dismissed)::jsonb,
  sqlc.arg(relation_dispositions)::jsonb, sqlc.arg(relations_omitted)
)
ON CONFLICT (job_id, revision) DO UPDATE SET
  summary = EXCLUDED.summary,
  sections = EXCLUDED.sections,
  synthesis = EXCLUDED.synthesis,
  contradictions = EXCLUDED.contradictions,
  glossary = EXCLUDED.glossary,
  open_questions = EXCLUDED.open_questions,
  sources = EXCLUDED.sources,
  markdown = EXCLUDED.markdown,
  partial = EXCLUDED.partial,
  prompt_write = EXCLUDED.prompt_write,
  prompt_review = EXCLUDED.prompt_review,
  search_trail = EXCLUDED.search_trail,
  open_questions_edited = EXCLUDED.open_questions_edited,
  open_questions_dismissed = EXCLUDED.open_questions_dismissed,
  relation_dispositions = EXCLUDED.relation_dispositions,
  relations_omitted = EXCLUDED.relations_omitted;

-- name: LatestResearchReport :one
-- The job's newest report revision. A review round's rewrite corrects the draft it
-- replaces, and choosing by cited-source count can ship an older, uncorrected pass.
SELECT revision, summary, sections, synthesis, contradictions, glossary, open_questions,
  sources, markdown, partial, search_trail, open_questions_edited, open_questions_dismissed,
  relation_dispositions, relations_omitted, created_at
FROM research_reports
WHERE job_id = $1
ORDER BY revision DESC
LIMIT 1;

-- name: SetResearchReportReviewVersion :exec
UPDATE research_reports
SET prompt_review = sqlc.arg(prompt_review)
WHERE job_id = sqlc.arg(job_id) AND revision = sqlc.arg(revision);

-- name: SetResearchReportOpenQuestions :exec
UPDATE research_reports AS r
SET open_questions_edited = sqlc.arg(open_questions_edited)::jsonb,
    open_questions_dismissed = sqlc.arg(open_questions_dismissed)::jsonb
WHERE r.job_id = sqlc.arg(job_id)
  AND r.revision = (SELECT max(inner_report.revision) FROM research_reports AS inner_report WHERE inner_report.job_id = sqlc.arg(job_id));
