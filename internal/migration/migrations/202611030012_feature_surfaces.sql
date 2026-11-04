-- +goose Up
CREATE TABLE segment_effort_views (
 effort_id uuid PRIMARY KEY REFERENCES segment_efforts(id) ON DELETE CASCADE
);
CREATE TABLE segment_effort_points (
 effort_id uuid NOT NULL REFERENCES segment_effort_views(effort_id) ON DELETE CASCADE,
 point_no integer NOT NULL CHECK(point_no BETWEEN 0 AND 1999),
 progress double precision NOT NULL CHECK(progress BETWEEN 0 AND 1),
 elapsed_seconds double precision NOT NULL CHECK(elapsed_seconds>=0),
 latitude double precision NOT NULL CHECK(latitude BETWEEN -90 AND 90),
 longitude double precision NOT NULL CHECK(longitude BETWEEN -180 AND 180),
 elevation_m double precision,
 heart_rate_bpm double precision,
 power_w double precision,
 speed_mps double precision,
 PRIMARY KEY(effort_id,point_no)
);
CREATE TABLE segment_standings (
 effort_id uuid PRIMARY KEY REFERENCES segment_efforts(id) ON DELETE CASCADE,
 rank integer NOT NULL CHECK(rank>0)
);
CREATE TABLE segment_awards (
 effort_id uuid PRIMARY KEY REFERENCES segment_efforts(id) ON DELETE CASCADE,
 kind text NOT NULL CHECK(kind IN ('first','personal-best','matched-best'))
);
CREATE INDEX segment_efforts_segment_duration ON segment_efforts(segment_id,duration_seconds,id);
CREATE TABLE activity_map_images (
 activity_id uuid NOT NULL REFERENCES activities(id) ON DELETE CASCADE,
 recording_id uuid NOT NULL REFERENCES recordings(id) ON DELETE CASCADE,
 theme text NOT NULL CHECK(theme IN ('light','dark')),
 png bytea NOT NULL CHECK(octet_length(png) BETWEEN 8 AND 2000000),
 PRIMARY KEY(activity_id,theme)
);
CREATE TABLE heatmap_contributions (
 activity_id uuid PRIMARY KEY REFERENCES activities(id) ON DELETE CASCADE,
 recording_id uuid NOT NULL REFERENCES recordings(id) ON DELETE CASCADE,
 route geometry(MultiLineString,4326) NOT NULL
);
CREATE INDEX heatmap_contributions_route ON heatmap_contributions USING gist(route);
-- +goose Down
DROP TABLE heatmap_contributions;
DROP TABLE activity_map_images;
DROP TABLE segment_awards;
DROP TABLE segment_standings;
DROP TABLE segment_effort_points;
DROP TABLE segment_effort_views;
DROP INDEX segment_efforts_segment_duration;
