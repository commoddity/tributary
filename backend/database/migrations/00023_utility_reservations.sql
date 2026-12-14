-- +goose Up
-- A background generation reserves against the cap like any other model call. The
-- reservation table predates that path and admitted only the two reader kinds, so an
-- unmetered refresher could spend past the cap the settings row advertises.
ALTER TABLE usage_reservations
  DROP CONSTRAINT usage_reservations_kind_check,
  ADD CONSTRAINT usage_reservations_kind_check
    CHECK (kind IN ('quick', 'research', 'utility'));

-- +goose Down
DELETE FROM usage_reservations WHERE kind = 'utility';
ALTER TABLE usage_reservations
  DROP CONSTRAINT usage_reservations_kind_check,
  ADD CONSTRAINT usage_reservations_kind_check
    CHECK (kind IN ('quick', 'research'));
