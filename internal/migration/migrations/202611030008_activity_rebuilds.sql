-- +goose Up
ALTER TABLE recordings DROP CONSTRAINT recordings_owner_source;
CREATE INDEX recordings_owner_source ON recordings(user_pid,source_sha256);
ALTER TABLE activities ADD COLUMN matching_error text, ADD COLUMN views_error text, ADD COLUMN fitness_error text;

-- +goose Down
ALTER TABLE activities DROP COLUMN matching_error, DROP COLUMN views_error, DROP COLUMN fitness_error;
DROP INDEX recordings_owner_source;
-- Existing retained replacement snapshots cannot be discarded by rollback.
ALTER TABLE recordings ADD CONSTRAINT recordings_owner_source UNIQUE(user_pid,source_sha256);
