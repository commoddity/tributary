-- +goose Up
-- The shared subject a comparison's two works both address, in plain declarative form.
--
-- Stored rather than derived: it is what proves the question belongs to its pair, and a
-- later reader checking a pool has no other way to see why two works were set together.
-- Nullable, because a survey or a timeline has no pair and an existing row has no claim.
ALTER TABLE research_suggestions ADD COLUMN claim text;

-- +goose Down
ALTER TABLE research_suggestions DROP COLUMN claim;
