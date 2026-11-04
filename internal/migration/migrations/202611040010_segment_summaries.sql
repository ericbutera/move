-- +goose Up
-- Standings carry the same ownership and chronology as their generated efforts.
ALTER TABLE segment_standings
 ADD COLUMN activity_id uuid,
 ADD COLUMN recording_id uuid,
 ADD COLUMN segment_id uuid,
 ADD COLUMN user_pid uuid,
 ADD COLUMN started_at timestamptz,
 ADD COLUMN started_at_ns integer NOT NULL DEFAULT 0 CHECK(started_at_ns BETWEEN 0 AND 999),
 ADD COLUMN duration_seconds double precision;
UPDATE segment_standings s SET activity_id=e.activity_id,recording_id=e.recording_id,
 segment_id=e.segment_id,user_pid=e.user_pid,started_at=e.started_at,started_at_ns=e.started_at_ns,
 duration_seconds=e.duration_seconds FROM segment_efforts e WHERE e.id=s.effort_id;
DELETE FROM segment_standings WHERE duration_seconds IS NULL OR
 NOT(duration_seconds>0 AND duration_seconds<'Infinity'::double precision);
ALTER TABLE segment_standings ALTER COLUMN activity_id SET NOT NULL, ALTER COLUMN recording_id SET NOT NULL,
 ALTER COLUMN segment_id SET NOT NULL, ALTER COLUMN user_pid SET NOT NULL, ALTER COLUMN duration_seconds SET NOT NULL;
CREATE INDEX segment_standings_owner_segment ON segment_standings(user_pid,segment_id,started_at,started_at_ns);
CREATE INDEX segment_standings_recording ON segment_standings(recording_id);
CREATE INDEX segment_awards_owner_chronology ON segment_awards(user_pid,segment_id,started_at,started_at_ns);

-- A last-completed publication, written once by the existing standings finalizer.
-- Individual activity changes never lock or update this shared summary.
CREATE TABLE segment_summaries (
 segment_id uuid PRIMARY KEY REFERENCES segments(id) ON DELETE CASCADE,
 user_pid uuid NOT NULL,
 effort_count integer NOT NULL CHECK(effort_count>=0),
 timed_effort_count integer NOT NULL CHECK(timed_effort_count BETWEEN 0 AND effort_count),
 best_seconds double precision CHECK(best_seconds>0 AND best_seconds<'Infinity'::double precision),
 calculated_at timestamptz NOT NULL,
 CHECK((timed_effort_count=0)=(best_seconds IS NULL))
);

-- +goose Down
DROP TABLE segment_summaries;
DROP INDEX segment_awards_owner_chronology;
DROP INDEX segment_standings_recording;
DROP INDEX segment_standings_owner_segment;
ALTER TABLE segment_standings DROP COLUMN activity_id, DROP COLUMN recording_id, DROP COLUMN segment_id,
 DROP COLUMN user_pid, DROP COLUMN started_at, DROP COLUMN started_at_ns, DROP COLUMN duration_seconds;
