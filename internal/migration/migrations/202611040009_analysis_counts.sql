-- +goose Up
ALTER TABLE recordings ADD COLUMN lap_count integer NOT NULL DEFAULT 0 CHECK(lap_count>=0);
UPDATE recordings r SET lap_count=(SELECT count(*) FROM recording_laps l WHERE l.recording_id=r.id);

ALTER TABLE segment_match_results ADD COLUMN effort_count integer NOT NULL DEFAULT 0 CHECK(effort_count>=0);
UPDATE segment_match_results m SET effort_count=(
 SELECT count(*) FROM segment_efforts e WHERE e.recording_id=m.recording_id AND e.segment_id=m.segment_id
);

ALTER TABLE recording_climb_results ADD COLUMN climb_count integer NOT NULL DEFAULT 0 CHECK(climb_count>=0);
UPDATE recording_climb_results c SET climb_count=(SELECT count(*) FROM recording_climbs x WHERE x.recording_id=c.recording_id);

ALTER TABLE segment_effort_views
 ADD COLUMN recording_id uuid,
 ADD COLUMN point_count integer NOT NULL DEFAULT 0 CHECK(point_count BETWEEN 0 AND 2000);
UPDATE segment_effort_views v SET recording_id=e.recording_id FROM segment_efforts e WHERE e.id=v.effort_id;
UPDATE segment_effort_views v SET point_count=(SELECT count(*) FROM segment_effort_points p WHERE p.effort_id=v.effort_id);
ALTER TABLE segment_effort_views ALTER COLUMN recording_id SET NOT NULL;
CREATE INDEX segment_effort_views_recording ON segment_effort_views(recording_id);

-- +goose Down
DROP INDEX segment_effort_views_recording;
ALTER TABLE segment_effort_views DROP COLUMN recording_id, DROP COLUMN point_count;
ALTER TABLE recording_climb_results DROP COLUMN climb_count;
ALTER TABLE segment_match_results DROP COLUMN effort_count;
ALTER TABLE recordings DROP COLUMN lap_count;
