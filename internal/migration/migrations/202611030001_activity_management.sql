-- +goose Up
ALTER TABLE activities
 ADD COLUMN edited_sport text,
 ADD COLUMN activity_type text NOT NULL DEFAULT 'training' CHECK (activity_type IN ('training','race')),
 ADD COLUMN description text NOT NULL DEFAULT '',
 ADD COLUMN private_notes text NOT NULL DEFAULT '',
 ADD COLUMN gear_name text NOT NULL DEFAULT '',
 ADD COLUMN deleted_at timestamptz;
CREATE INDEX activities_visible_owner_started ON activities (user_pid,started_at DESC NULLS LAST,id DESC)
 WHERE deleted_at IS NULL;

-- +goose Down
DROP INDEX activities_visible_owner_started;
ALTER TABLE activities DROP COLUMN edited_sport, DROP COLUMN activity_type,
 DROP COLUMN description, DROP COLUMN private_notes, DROP COLUMN gear_name, DROP COLUMN deleted_at;
