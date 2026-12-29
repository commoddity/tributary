-- +goose Up
-- Why a call was rerouted off the primary hop: a trigger hit, a real refusal, a pin
-- already in force, or a provider error. Empty means the primary answered.
ALTER TABLE usage_events ADD COLUMN route_reason text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE usage_events DROP COLUMN IF EXISTS route_reason;
