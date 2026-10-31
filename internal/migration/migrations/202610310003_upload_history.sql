-- +goose Up
ALTER TABLE activity_imports
    ALTER COLUMN start_at DROP NOT NULL,
    ALTER COLUMN end_at DROP NOT NULL,
    ALTER COLUMN metadata DROP NOT NULL,
    ADD COLUMN error text NOT NULL DEFAULT '';
CREATE INDEX activityimport_user_pid_created_at_id ON activity_imports (user_pid, created_at, id);

-- +goose Down
-- Processing/failed attempts have no parsed metadata and cannot exist in the old schema.
DELETE FROM activity_imports WHERE metadata IS NULL;
DROP INDEX activityimport_user_pid_created_at_id;
ALTER TABLE activity_imports
    ALTER COLUMN start_at SET NOT NULL,
    ALTER COLUMN end_at SET NOT NULL,
    ALTER COLUMN metadata SET NOT NULL,
    DROP COLUMN error;
