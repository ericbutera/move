-- +goose Up
ALTER TABLE activity_samples
 DROP CONSTRAINT activity_samples_continuity_reason_check,
 ADD CONSTRAINT activity_samples_continuity_reason_check CHECK
 (continuity_reason IN ('legacy','start','source-break','time-reversal','missing-gps',
  'speed','distance','time-gap','antimeridian','continuous','supplemental')),
 ADD COLUMN gps_previous_sample integer,
 ADD COLUMN elevation_previous_sample integer,
 ADD COLUMN distance_previous_sample integer,
 ADD COLUMN distance_delta_m double precision CHECK (distance_delta_m >= 0 AND distance_delta_m < 'Infinity'::float8),
 ADD COLUMN distance_delta_source text NOT NULL DEFAULT '',
 ADD COLUMN progress_m double precision CHECK (progress_m >= 0 AND progress_m < 'Infinity'::float8),
 ADD COLUMN progress_part_no integer NOT NULL DEFAULT 0 CHECK (progress_part_no >= 0),
 ADD COLUMN progress_estimated boolean NOT NULL DEFAULT false,
 ADD COLUMN progress_status text NOT NULL DEFAULT 'legacy'
  CHECK (progress_status IN ('legacy','start','continuous','estimated','gap','untimed')),
 ADD CHECK (gps_previous_sample >= 0 AND gps_previous_sample < sample_no),
 ADD CHECK (elevation_previous_sample >= 0 AND elevation_previous_sample < sample_no),
 ADD CHECK (distance_previous_sample >= 0 AND distance_previous_sample < sample_no),
 ADD CHECK (distance_delta_m IS NULL OR distance_previous_sample IS NOT NULL),
 ADD FOREIGN KEY (recording_id,gps_previous_sample) REFERENCES activity_samples(recording_id,sample_no),
 ADD FOREIGN KEY (recording_id,elevation_previous_sample) REFERENCES activity_samples(recording_id,sample_no),
 ADD FOREIGN KEY (recording_id,distance_previous_sample) REFERENCES activity_samples(recording_id,sample_no);

-- +goose Down
-- An incompatible rollback fails rather than silently changing saved decisions.
ALTER TABLE activity_samples
 DROP CONSTRAINT activity_samples_continuity_reason_check,
 ADD CONSTRAINT activity_samples_continuity_reason_check CHECK
 (continuity_reason IN ('legacy','start','source-break','time-reversal','missing-gps',
  'speed','distance','time-gap','antimeridian','continuous'));
ALTER TABLE activity_samples
 DROP COLUMN gps_previous_sample, DROP COLUMN elevation_previous_sample,
 DROP COLUMN distance_previous_sample, DROP COLUMN distance_delta_m, DROP COLUMN distance_delta_source,
 DROP COLUMN progress_m, DROP COLUMN progress_part_no, DROP COLUMN progress_estimated, DROP COLUMN progress_status;
-- Supplemental decisions cannot be represented by a previous policy on rollback.
