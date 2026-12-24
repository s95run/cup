-- +goose Up
ALTER TABLE seasons ADD COLUMN schedule_version BIGINT NOT NULL DEFAULT 1;

-- +goose Down
ALTER TABLE seasons DROP COLUMN schedule_version;
