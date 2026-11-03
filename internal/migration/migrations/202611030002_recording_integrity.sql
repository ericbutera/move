-- +goose Up
ALTER TABLE recordings
 ADD COLUMN native_started_at timestamptz,
 ADD COLUMN native_ended_at timestamptz,
 ADD COLUMN started_at_source text,
 ADD COLUMN ended_at_source text,
 ADD COLUMN timing_bounds_conflict boolean NOT NULL DEFAULT false,
 ADD COLUMN timing_elapsed_conflict boolean NOT NULL DEFAULT false,
 ADD COLUMN continuity_version integer NOT NULL DEFAULT 0 CHECK (continuity_version >= 0);
ALTER TABLE activity_samples
 ADD COLUMN gps_accepted boolean NOT NULL DEFAULT true,
 ADD COLUMN metrics_continuous boolean NOT NULL DEFAULT true,
 ADD COLUMN continuity_reason text NOT NULL DEFAULT 'legacy'
 CHECK (continuity_reason IN ('legacy','start','source-break','time-reversal','missing-gps',
  'speed','distance','time-gap','antimeridian','continuous'));
-- The recording owns the source descriptor. Keep activities' owner/source key,
-- composite recording FK and publication checksum/version copies as guards.
ALTER TABLE activities DROP COLUMN source_uri, DROP COLUMN original_filename;

-- +goose Down
ALTER TABLE activities ADD COLUMN source_uri text, ADD COLUMN original_filename text;
UPDATE activities a SET source_uri=r.source_uri, original_filename=r.original_filename
 FROM recordings r WHERE r.id=a.recording_id;
ALTER TABLE activities ALTER COLUMN source_uri SET NOT NULL,
 ADD CONSTRAINT activities_source_uri_check CHECK (source_uri <> '');
ALTER TABLE activity_samples DROP COLUMN gps_accepted, DROP COLUMN metrics_continuous,
 DROP COLUMN continuity_reason;
ALTER TABLE recordings DROP COLUMN native_started_at, DROP COLUMN native_ended_at,
 DROP COLUMN started_at_source, DROP COLUMN ended_at_source,
 DROP COLUMN timing_bounds_conflict, DROP COLUMN timing_elapsed_conflict,
 DROP COLUMN continuity_version;
