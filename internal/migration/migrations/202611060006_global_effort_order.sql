-- +goose Up
-- Ordered fact pages supply deterministic candidates to the Go leaderboard policy.
CREATE INDEX segment_global_efforts_order ON segment_global_efforts
 (segment_id,duration_seconds,started_at,started_at_ns,effort_id);
-- +goose Down
DROP INDEX segment_global_efforts_order;
