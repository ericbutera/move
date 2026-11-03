-- +goose Up
ALTER TABLE activities DROP COLUMN schema_version, DROP COLUMN parser_version;
ALTER TABLE recordings
 DROP COLUMN schema_version, DROP COLUMN parser_version, DROP COLUMN continuity_version,
 DROP CONSTRAINT recordings_user_pid_source_sha256_sha256_key,
 ADD CONSTRAINT recordings_owner_source UNIQUE(user_pid,source_sha256);
ALTER TABLE recording_views DROP COLUMN version;
ALTER TABLE segment_efforts DROP COLUMN matching_version,
 ADD UNIQUE(recording_id,segment_id,first_sample,last_sample);

-- +goose Down
-- Removed counters had no tracked meaning and cannot be reconstructed honestly.
-- +goose StatementBegin
DO $$ BEGIN
 RAISE EXCEPTION 'removed pipeline version counters cannot be restored';
END $$;
-- +goose StatementEnd
