-- +goose Up
ALTER TABLE activities ADD CONSTRAINT activity_id_owner UNIQUE(id,user_pid);
CREATE TABLE activity_uploads (
 id uuid PRIMARY KEY,
 user_pid uuid NOT NULL REFERENCES users(pid),
 filename text NOT NULL,
 size_bytes bigint NOT NULL CHECK (size_bytes >= 0),
 created_at timestamptz NOT NULL,
 status text NOT NULL CHECK (status IN ('queued', 'processing', 'completed', 'failed', 'cancelled')),
 message text,
 activity_id uuid,
 FOREIGN KEY (activity_id,user_pid) REFERENCES activities(id,user_pid) ON DELETE SET NULL (activity_id)
);
CREATE INDEX activity_uploads_owner_created ON activity_uploads (user_pid, created_at DESC, id DESC);

-- +goose Down
DROP TABLE activity_uploads;
ALTER TABLE activities DROP CONSTRAINT activity_id_owner;
