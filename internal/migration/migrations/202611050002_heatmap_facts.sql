-- +goose Up
ALTER TABLE heatmap_contributions ALTER COLUMN route DROP NOT NULL;
ALTER TABLE heatmap_contributions
 ADD COLUMN user_pid uuid,
 ADD COLUMN recording_sha256 text CHECK(length(recording_sha256)=64),
 ADD COLUMN sport text,
 ADD COLUMN started_at timestamptz,
 ADD COLUMN eligible boolean,
 ADD COLUMN west double precision,
 ADD COLUMN south double precision,
 ADD COLUMN east double precision,
 ADD COLUMN north double precision;
DELETE FROM heatmap_contributions h WHERE NOT EXISTS(
 SELECT 1 FROM activities a JOIN recordings r ON r.id=a.recording_id AND r.sha256=a.recording_sha256
 JOIN recording_route_displays d ON d.recording_id=r.id
 WHERE a.id=h.activity_id AND a.recording_id=h.recording_id AND a.deleted_at IS NULL
 AND r.user_pid=a.user_pid AND r.stage=4);
UPDATE heatmap_contributions h SET user_pid=a.user_pid,recording_sha256=a.recording_sha256,
 sport=a.sport,started_at=a.started_at,eligible=(
 a.sport IN ('ride','mountain_bike','road_ride','gravel_ride','cyclocross_ride','bmx_ride','track_ride',
 'handcycle','recumbent_ride','velomobile','mixed_surface_ride')
 AND r.indoor IS NOT TRUE AND r.virtual IS NOT TRUE AND d.source_part_count>0)
 FROM activities a JOIN recordings r ON r.id=a.recording_id
 JOIN recording_route_displays d ON d.recording_id=r.id WHERE h.activity_id=a.id;
INSERT INTO heatmap_contributions(activity_id,recording_id,user_pid,recording_sha256,sport,started_at,eligible)
 SELECT a.id,a.recording_id,a.user_pid,a.recording_sha256,a.sport,a.started_at,
 a.sport IN ('ride','mountain_bike','road_ride','gravel_ride','cyclocross_ride','bmx_ride','track_ride',
 'handcycle','recumbent_ride','velomobile','mixed_surface_ride')
 AND r.indoor IS NOT TRUE AND r.virtual IS NOT TRUE AND d.source_part_count>0
 FROM activities a JOIN recordings r ON r.id=a.recording_id AND r.sha256=a.recording_sha256
 JOIN recording_route_displays d ON d.recording_id=r.id
 WHERE a.deleted_at IS NULL AND r.user_pid=a.user_pid AND r.stage=4
 ON CONFLICT(activity_id) DO NOTHING;
UPDATE heatmap_contributions SET route=NULL WHERE NOT eligible;
UPDATE heatmap_contributions SET west=ST_XMin(route),south=ST_YMin(route),east=ST_XMax(route),north=ST_YMax(route);
ALTER TABLE heatmap_contributions
 ALTER COLUMN route TYPE geometry(MultiLineString,3857) USING ST_Transform(route,3857),
 ALTER COLUMN user_pid SET NOT NULL,
 ALTER COLUMN recording_sha256 SET NOT NULL,
 ALTER COLUMN sport SET NOT NULL,
 ALTER COLUMN eligible SET NOT NULL;
CREATE INDEX heatmap_contributions_owner ON heatmap_contributions(user_pid,sport,started_at) WHERE eligible;
-- Existing prepared routes remain prepared. Missing eligible routes remain pending.

-- +goose Down
DROP INDEX heatmap_contributions_owner;
DELETE FROM heatmap_contributions WHERE route IS NULL;
ALTER TABLE heatmap_contributions
 ALTER COLUMN route TYPE geometry(MultiLineString,4326) USING ST_Transform(route,4326),
 ALTER COLUMN route SET NOT NULL,
 DROP COLUMN user_pid,
 DROP COLUMN recording_sha256,
 DROP COLUMN sport,
 DROP COLUMN started_at,
 DROP COLUMN eligible,
 DROP COLUMN west,
 DROP COLUMN south,
 DROP COLUMN east,
 DROP COLUMN north;
