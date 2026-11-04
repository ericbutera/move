-- +goose Up
ALTER TABLE segment_efforts
 ADD COLUMN activity_id uuid,
 ADD COLUMN user_pid uuid,
 ADD COLUMN started_at timestamptz,
 ADD COLUMN started_at_ns integer NOT NULL DEFAULT 0 CHECK(started_at_ns BETWEEN 0 AND 999);

-- Only current selected efforts may participate in future publications.
-- Retained recordings and observations are never removed by this output migration.
DELETE FROM segment_efforts e WHERE NOT EXISTS (
 SELECT 1 FROM activities a JOIN recordings r ON r.id=a.recording_id AND r.sha256=a.recording_sha256
 WHERE a.recording_id=e.recording_id AND a.deleted_at IS NULL
);
UPDATE segment_efforts e SET activity_id=a.id,user_pid=a.user_pid
 FROM activities a WHERE a.recording_id=e.recording_id AND a.deleted_at IS NULL;
UPDATE segment_efforts e SET started_at=p.recorded_at,started_at_ns=p.recorded_at_ns
 FROM activity_samples p WHERE p.recording_id=e.recording_id AND p.sample_no=e.first_sample;
ALTER TABLE segment_efforts ALTER COLUMN activity_id SET NOT NULL, ALTER COLUMN user_pid SET NOT NULL;
CREATE INDEX segment_efforts_owner_chronology
 ON segment_efforts(segment_id,user_pid,started_at,started_at_ns,id);
CREATE INDEX segment_efforts_activity ON segment_efforts(activity_id);

-- Award facts are self-contained outputs; the existing effort FK remains their
-- lifetime owner and cascades replacement, deletion and rematching locally.
ALTER TABLE segment_awards
 ADD COLUMN activity_id uuid,
 ADD COLUMN recording_id uuid,
 ADD COLUMN segment_id uuid,
 ADD COLUMN user_pid uuid,
 ADD COLUMN started_at timestamptz,
 ADD COLUMN started_at_ns integer NOT NULL DEFAULT 0 CHECK(started_at_ns BETWEEN 0 AND 999),
 ADD COLUMN duration_seconds double precision;
UPDATE segment_awards w SET activity_id=e.activity_id,recording_id=e.recording_id,
 segment_id=e.segment_id,user_pid=e.user_pid,started_at=e.started_at,started_at_ns=e.started_at_ns,
 duration_seconds=e.duration_seconds FROM segment_efforts e WHERE e.id=w.effort_id;
DELETE FROM segment_awards WHERE started_at IS NULL OR duration_seconds IS NULL OR duration_seconds<=0;
ALTER TABLE segment_awards ALTER COLUMN activity_id SET NOT NULL, ALTER COLUMN recording_id SET NOT NULL,
 ALTER COLUMN segment_id SET NOT NULL, ALTER COLUMN user_pid SET NOT NULL, ALTER COLUMN started_at SET NOT NULL,
 ALTER COLUMN duration_seconds SET NOT NULL;
CREATE INDEX segment_awards_activity ON segment_awards(activity_id,started_at,started_at_ns,effort_id);
CREATE INDEX segment_awards_recording ON segment_awards(recording_id);
CREATE INDEX segment_awards_owner_segment ON segment_awards(user_pid,segment_id);

-- +goose Down
DROP INDEX segment_awards_owner_segment;
DROP INDEX segment_awards_recording;
DROP INDEX segment_awards_activity;
ALTER TABLE segment_awards DROP COLUMN activity_id, DROP COLUMN recording_id, DROP COLUMN segment_id,
 DROP COLUMN user_pid, DROP COLUMN started_at, DROP COLUMN started_at_ns, DROP COLUMN duration_seconds;
DROP INDEX segment_efforts_activity;
DROP INDEX segment_efforts_owner_chronology;
ALTER TABLE segment_efforts DROP COLUMN activity_id, DROP COLUMN user_pid,
 DROP COLUMN started_at, DROP COLUMN started_at_ns;
