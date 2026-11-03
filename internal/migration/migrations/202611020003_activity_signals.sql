-- +goose Up
ALTER TABLE recordings
 ADD COLUMN average_speed_mps double precision CHECK (average_speed_mps >= 0),
 ADD COLUMN average_speed_source text,
 ADD COLUMN max_speed_mps double precision CHECK (max_speed_mps >= 0),
 ADD COLUMN max_speed_source text,
 ADD COLUMN average_heart_rate_bpm double precision CHECK (average_heart_rate_bpm >= 0),
 ADD COLUMN average_heart_rate_source text,
 ADD COLUMN max_heart_rate_bpm double precision CHECK (max_heart_rate_bpm >= 0),
 ADD COLUMN max_heart_rate_source text,
 ADD COLUMN average_cadence_rpm double precision CHECK (average_cadence_rpm >= 0),
 ADD COLUMN average_cadence_source text,
 ADD COLUMN max_cadence_rpm double precision CHECK (max_cadence_rpm >= 0),
 ADD COLUMN max_cadence_source text,
 ADD COLUMN average_power_w double precision CHECK (average_power_w >= 0),
 ADD COLUMN average_power_source text,
 ADD COLUMN max_power_w double precision CHECK (max_power_w >= 0),
 ADD COLUMN max_power_source text;

-- +goose Down
ALTER TABLE recordings
 DROP COLUMN average_speed_mps,
 DROP COLUMN average_speed_source,
 DROP COLUMN max_speed_mps,
 DROP COLUMN max_speed_source,
 DROP COLUMN average_heart_rate_bpm,
 DROP COLUMN average_heart_rate_source,
 DROP COLUMN max_heart_rate_bpm,
 DROP COLUMN max_heart_rate_source,
 DROP COLUMN average_cadence_rpm,
 DROP COLUMN average_cadence_source,
 DROP COLUMN max_cadence_rpm,
 DROP COLUMN max_cadence_source,
 DROP COLUMN average_power_w,
 DROP COLUMN average_power_source,
 DROP COLUMN max_power_w,
 DROP COLUMN max_power_source;
