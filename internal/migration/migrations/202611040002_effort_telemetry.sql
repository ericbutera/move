-- +goose Up
ALTER TABLE segment_effort_points
 ADD COLUMN sample_no integer CHECK (sample_no >= 0),
 ADD COLUMN cadence_rpm double precision,
 ADD COLUMN break_before boolean NOT NULL DEFAULT false;

-- +goose Down
ALTER TABLE segment_effort_points
 DROP COLUMN sample_no,
 DROP COLUMN cadence_rpm,
 DROP COLUMN break_before;
