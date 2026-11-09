-- +goose Up
ALTER TABLE segment_summaries ADD COLUMN progress_calculated_at timestamptz;
CREATE TABLE segment_period_bests (
    id uuid PRIMARY KEY,
    segment_id uuid NOT NULL REFERENCES segments(id) ON DELETE CASCADE,
    user_pid uuid NOT NULL,
    grain text NOT NULL CHECK (grain IN ('month', 'week')),
    period_start timestamptz NOT NULL,
    effort_id uuid NOT NULL REFERENCES segment_efforts(id) ON DELETE CASCADE,
    activity_id uuid NOT NULL,
    recording_id uuid NOT NULL,
    started_at timestamptz NOT NULL,
    started_at_ns integer NOT NULL DEFAULT 0 CHECK (started_at_ns BETWEEN 0 AND 999),
    duration_seconds double precision NOT NULL CHECK (duration_seconds > 0 AND duration_seconds < 'Infinity'::double precision),
    improvement_previous_seconds double precision,
    improvement_first_seconds double precision NOT NULL,
    UNIQUE (segment_id, user_pid, grain, period_start)
);
CREATE INDEX segment_period_bests_effort ON segment_period_bests(effort_id);
CREATE INDEX segment_period_bests_activity ON segment_period_bests(activity_id);
CREATE INDEX segment_period_bests_recording ON segment_period_bests(recording_id);
-- +goose Down
DROP TABLE segment_period_bests;
ALTER TABLE segment_summaries DROP COLUMN progress_calculated_at;
