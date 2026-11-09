-- +goose Up
ALTER TABLE segment_standings ADD COLUMN percentile double precision CHECK (percentile BETWEEN 0 AND 100);
ALTER TABLE segment_yearly_bests ADD COLUMN percentile double precision CHECK (percentile BETWEEN 0 AND 100);
ALTER TABLE segment_period_bests ADD COLUMN percentile double precision CHECK (percentile BETWEEN 0 AND 100);
ALTER TABLE segment_summaries ADD COLUMN progress_context_calculated_at timestamptz;
ALTER TABLE segment_period_bests DROP CONSTRAINT segment_period_bests_grain_check;
ALTER TABLE segment_period_bests ADD CONSTRAINT segment_period_bests_grain_check CHECK (grain IN ('month', 'week', 'day'));
-- +goose Down
DELETE FROM segment_period_bests WHERE grain = 'day';
ALTER TABLE segment_period_bests DROP CONSTRAINT segment_period_bests_grain_check;
ALTER TABLE segment_period_bests ADD CONSTRAINT segment_period_bests_grain_check CHECK (grain IN ('month', 'week'));
ALTER TABLE segment_summaries DROP COLUMN progress_context_calculated_at;
ALTER TABLE segment_period_bests DROP COLUMN percentile;
ALTER TABLE segment_yearly_bests DROP COLUMN percentile;
ALTER TABLE segment_standings DROP COLUMN percentile;
