-- +goose Up
ALTER TABLE research_suggestions
  DROP CONSTRAINT research_suggestions_method,
  ADD CONSTRAINT research_suggestions_method
    CHECK (method IN ('literature-review', 'compare-sources', 'build-a-timeline', 'simple-retrieval'));

-- +goose Down
DELETE FROM research_suggestions WHERE method = 'simple-retrieval';
ALTER TABLE research_suggestions
  DROP CONSTRAINT research_suggestions_method,
  ADD CONSTRAINT research_suggestions_method
    CHECK (method IN ('literature-review', 'compare-sources', 'build-a-timeline'));
