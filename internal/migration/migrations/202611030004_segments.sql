-- +goose Up
CREATE TABLE segments (
 id uuid PRIMARY KEY,
 user_pid uuid NOT NULL REFERENCES users(pid),
 sha256 text NOT NULL CHECK (length(sha256) = 64),
 source_uri text NOT NULL,
 original_filename text NOT NULL,
 format text NOT NULL CHECK (format IN ('gpx','tcx')),
 title text NOT NULL CHECK (length(title) BETWEEN 1 AND 255),
 mode text NOT NULL DEFAULT 'xc' CHECK (mode IN ('xc','dh')),
 starred boolean NOT NULL DEFAULT false,
 distance_meters double precision NOT NULL CHECK (distance_meters > 0),
 created_at timestamptz NOT NULL DEFAULT now(),
 UNIQUE (user_pid,sha256)
);
CREATE INDEX segments_owner_created ON segments (user_pid,created_at DESC,id DESC);

CREATE TABLE segment_points (
 segment_id uuid NOT NULL REFERENCES segments(id) ON DELETE CASCADE,
 point_no integer NOT NULL CHECK (point_no >= 0),
 latitude double precision NOT NULL CHECK (latitude BETWEEN -90 AND 90),
 longitude double precision NOT NULL CHECK (longitude BETWEEN -180 AND 180),
 elevation_m double precision,
 PRIMARY KEY (segment_id,point_no)
);

-- +goose Down
DROP TABLE segment_points;
DROP TABLE segments;
