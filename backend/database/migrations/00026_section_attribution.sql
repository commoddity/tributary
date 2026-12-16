-- +goose Up
-- A section may reproduce another work; the attribution follows it onto chunks
-- and evidence so readers and writers keep the container and source apart.
ALTER TABLE sections
  ADD COLUMN reproduced_work text NOT NULL DEFAULT '',
  ADD COLUMN reproduced_authors text[] NOT NULL DEFAULT '{}';
ALTER TABLE chunks
  ADD COLUMN reproduced_work text NOT NULL DEFAULT '',
  ADD COLUMN reproduced_authors text[] NOT NULL DEFAULT '{}';
ALTER TABLE research_evidence
  ADD COLUMN reproduced_work text NOT NULL DEFAULT '',
  ADD COLUMN reproduced_authors text[] NOT NULL DEFAULT '{}';
ALTER TABLE message_citations
  ADD COLUMN reproduced_work text NOT NULL DEFAULT '',
  ADD COLUMN reproduced_authors text[] NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE message_citations
  DROP COLUMN reproduced_work,
  DROP COLUMN reproduced_authors;
ALTER TABLE research_evidence
  DROP COLUMN reproduced_work,
  DROP COLUMN reproduced_authors;
ALTER TABLE chunks
  DROP COLUMN reproduced_work,
  DROP COLUMN reproduced_authors;
ALTER TABLE sections
  DROP COLUMN reproduced_work,
  DROP COLUMN reproduced_authors;
