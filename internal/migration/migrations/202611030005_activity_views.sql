-- +goose Up
ALTER TABLE recording_laps ADD COLUMN average_speed_mps double precision,
 ADD COLUMN average_heart_rate_bpm double precision, ADD COLUMN max_heart_rate_bpm double precision;
CREATE TABLE recording_views (
 recording_id uuid PRIMARY KEY REFERENCES recordings(id) ON DELETE CASCADE,
 version integer NOT NULL CHECK (version > 0)
);
CREATE TABLE activity_chart_points (
 recording_id uuid NOT NULL REFERENCES recording_views(recording_id) ON DELETE CASCADE,
 point_no integer NOT NULL CHECK (point_no >= 0),
 sample_no integer NOT NULL CHECK (sample_no >= 0),
 elapsed_seconds double precision NOT NULL CHECK (elapsed_seconds >= 0),
 distance_m double precision,
 elevation_m double precision,
 speed_mps double precision,
 heart_rate_bpm double precision,
 cadence_rpm double precision,
 power_w double precision,
 break_before boolean NOT NULL,
 progress_part integer NOT NULL,
 estimated boolean NOT NULL,
 PRIMARY KEY(recording_id,point_no),
 FOREIGN KEY(recording_id,sample_no) REFERENCES activity_samples(recording_id,sample_no)
);
CREATE TABLE segment_efforts (
 id uuid PRIMARY KEY,
 segment_id uuid NOT NULL REFERENCES segments(id) ON DELETE CASCADE,
 recording_id uuid NOT NULL REFERENCES recordings(id) ON DELETE CASCADE,
 matching_version integer NOT NULL CHECK (matching_version > 0),
 first_sample integer NOT NULL,
 last_sample integer NOT NULL CHECK (last_sample > first_sample),
 distance_m double precision NOT NULL CHECK (distance_m >= 0),
 duration_seconds double precision CHECK (duration_seconds > 0),
 UNIQUE(recording_id,segment_id,matching_version,first_sample,last_sample),
 FOREIGN KEY(recording_id,first_sample) REFERENCES activity_samples(recording_id,sample_no),
 FOREIGN KEY(recording_id,last_sample) REFERENCES activity_samples(recording_id,sample_no)
);
CREATE INDEX segment_efforts_recording ON segment_efforts(recording_id,first_sample,id);

-- +goose Down
DROP TABLE segment_efforts;
DROP TABLE activity_chart_points;
DROP TABLE recording_views;
ALTER TABLE recording_laps DROP COLUMN average_speed_mps,
 DROP COLUMN average_heart_rate_bpm, DROP COLUMN max_heart_rate_bpm;
