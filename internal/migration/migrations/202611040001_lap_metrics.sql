-- +goose Up
ALTER TABLE recordings
 ADD COLUMN energy_j double precision CHECK (energy_j >= 0),
 ADD COLUMN energy_source text;

ALTER TABLE recording_laps
 ADD COLUMN energy_j double precision CHECK (energy_j >= 0),
 ADD COLUMN max_speed_mps double precision CHECK (max_speed_mps >= 0),
 ADD COLUMN average_cadence_rpm double precision CHECK (average_cadence_rpm >= 0),
 ADD COLUMN max_cadence_rpm double precision CHECK (max_cadence_rpm >= 0),
 ADD COLUMN average_power_w double precision CHECK (average_power_w >= 0),
 ADD COLUMN max_power_w double precision CHECK (max_power_w >= 0),
 ADD COLUMN average_speed_source text,
 ADD COLUMN average_heart_rate_source text,
 ADD COLUMN max_heart_rate_source text,
 ADD COLUMN energy_source text,
 ADD COLUMN max_speed_source text,
 ADD COLUMN average_cadence_source text,
 ADD COLUMN max_cadence_source text,
 ADD COLUMN average_power_source text,
 ADD COLUMN max_power_source text;

-- +goose Down
ALTER TABLE recording_laps
 DROP COLUMN energy_j,
 DROP COLUMN max_speed_mps,
 DROP COLUMN average_cadence_rpm,
 DROP COLUMN max_cadence_rpm,
 DROP COLUMN average_power_w,
 DROP COLUMN max_power_w,
 DROP COLUMN average_speed_source,
 DROP COLUMN average_heart_rate_source,
 DROP COLUMN max_heart_rate_source,
 DROP COLUMN energy_source,
 DROP COLUMN max_speed_source,
 DROP COLUMN average_cadence_source,
 DROP COLUMN max_cadence_source,
 DROP COLUMN average_power_source,
 DROP COLUMN max_power_source;

ALTER TABLE recordings DROP COLUMN energy_j, DROP COLUMN energy_source;
