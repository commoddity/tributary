-- +goose Up
CREATE UNIQUE INDEX embedding_sets_model_endpoint ON embedding_sets (model_id, endpoint_label);

-- +goose Down
DROP INDEX IF EXISTS embedding_sets_model_endpoint;
