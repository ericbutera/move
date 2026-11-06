-- +goose Up
-- Equality scope first; directions, null placement and the stable ID match page ordering.
CREATE INDEX segment_efforts_owner_recent ON segment_efforts
 (segment_id,user_pid,started_at DESC NULLS LAST,started_at_ns DESC,id);
CREATE INDEX segment_standings_owner_fastest ON segment_standings
 (segment_id,user_pid,rank,started_at,started_at_ns,effort_id);
CREATE INDEX segment_awards_owner_recent ON segment_awards
 (segment_id,user_pid,started_at DESC NULLS LAST,started_at_ns DESC,effort_id);
-- Overall already has (segment_id,rank,effort_id); its tie sort is bounded to ten riders.
-- +goose Down
DROP INDEX segment_awards_owner_recent;
DROP INDEX segment_standings_owner_fastest;
DROP INDEX segment_efforts_owner_recent;
