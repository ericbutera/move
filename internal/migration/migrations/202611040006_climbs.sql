-- +goose Up
ALTER TABLE activities ADD COLUMN climbs_error text;
CREATE TABLE recording_climb_results (
 recording_id uuid PRIMARY KEY REFERENCES recordings(id) ON DELETE CASCADE,
 available boolean NOT NULL
);
CREATE TABLE recording_climbs (
 id uuid PRIMARY KEY,
 recording_id uuid NOT NULL REFERENCES recording_climb_results(recording_id) ON DELETE CASCADE,
 sequence integer NOT NULL CHECK (sequence > 0),
 first_sample integer NOT NULL CHECK (first_sample >= 0),
 last_sample integer NOT NULL CHECK (last_sample >= first_sample),
 progress_part integer NOT NULL CHECK (progress_part >= 0),
 start_distance_m double precision NOT NULL,
 end_distance_m double precision NOT NULL,
 distance_m double precision NOT NULL CHECK (distance_m > 0),
 duration_seconds double precision NOT NULL CHECK (duration_seconds > 0),
 ascent_m double precision NOT NULL CHECK (ascent_m >= 0),
 gain_m double precision NOT NULL CHECK (gain_m > 0),
 average_grade_percent double precision NOT NULL,
 route_status text NOT NULL CHECK (route_status IN ('ready','empty','unavailable')),
 route_unavailable_reason text NOT NULL CHECK (route_unavailable_reason IN ('','point_limit','part_limit')),
 route geometry(MultiLineString,4326),
 CHECK ((route_status = 'ready') = (route IS NOT NULL)),
 UNIQUE(recording_id,sequence)
);

-- +goose Down
DROP TABLE recording_climbs;
DROP TABLE recording_climb_results;
ALTER TABLE activities DROP COLUMN climbs_error;
