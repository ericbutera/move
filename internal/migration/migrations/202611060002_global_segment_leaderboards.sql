-- +goose Up
-- Global projections are independent of private effort history and playback.
CREATE TABLE segment_global_matches (
 recording_id uuid NOT NULL REFERENCES recordings(id) ON DELETE CASCADE,
 segment_id uuid NOT NULL REFERENCES segments(id) ON DELETE CASCADE,
 activity_id uuid NOT NULL REFERENCES activities(id) ON DELETE CASCADE,
 PRIMARY KEY(recording_id,segment_id)
);
CREATE INDEX segment_global_matches_activity ON segment_global_matches(activity_id);
CREATE INDEX segment_global_matches_segment ON segment_global_matches(segment_id);
CREATE TABLE segment_global_efforts (
 effort_id uuid PRIMARY KEY,
 segment_id uuid NOT NULL,
 recording_id uuid NOT NULL,
 activity_id uuid NOT NULL REFERENCES activities(id) ON DELETE CASCADE,
 user_pid uuid NOT NULL REFERENCES users(pid) ON DELETE CASCADE,
 started_at timestamptz NOT NULL,
 started_at_ns integer NOT NULL CHECK(started_at_ns BETWEEN 0 AND 999),
 duration_seconds double precision NOT NULL CHECK(duration_seconds>0 AND duration_seconds<'Infinity'),
 FOREIGN KEY(recording_id,segment_id) REFERENCES segment_global_matches(recording_id,segment_id) ON DELETE CASCADE
);
CREATE INDEX segment_global_efforts_rider_best ON segment_global_efforts(segment_id,user_pid,duration_seconds,started_at,started_at_ns,effort_id);
CREATE INDEX segment_global_efforts_activity ON segment_global_efforts(activity_id);
CREATE INDEX segment_global_efforts_recording ON segment_global_efforts(recording_id);
CREATE TABLE segment_overall_standings (
 segment_id uuid NOT NULL REFERENCES segments(id) ON DELETE CASCADE,
 user_pid uuid NOT NULL REFERENCES users(pid) ON DELETE CASCADE,
 effort_id uuid NOT NULL UNIQUE REFERENCES segment_global_efforts(effort_id) ON DELETE CASCADE,
 rank smallint NOT NULL CHECK(rank BETWEEN 1 AND 10),
 PRIMARY KEY(segment_id,user_pid)
);
CREATE INDEX segment_overall_standings_rank ON segment_overall_standings(segment_id,rank,effort_id);
-- No effort foreign key: rematching and leaderboard replacement cannot erase earned history.
CREATE TABLE segment_overall_awards (
 effort_id uuid PRIMARY KEY,
 segment_id uuid NOT NULL,
 segment_title text NOT NULL,
 user_pid uuid NOT NULL REFERENCES users(pid) ON DELETE CASCADE,
 activity_id uuid NOT NULL REFERENCES activities(id) ON DELETE CASCADE,
 recording_id uuid NOT NULL REFERENCES recordings(id) ON DELETE CASCADE,
 rank smallint NOT NULL CHECK(rank BETWEEN 1 AND 10),
 started_at timestamptz NOT NULL,
 started_at_ns integer NOT NULL CHECK(started_at_ns BETWEEN 0 AND 999),
 duration_seconds double precision NOT NULL CHECK(duration_seconds>0 AND duration_seconds<'Infinity')
);
CREATE INDEX segment_overall_awards_activity ON segment_overall_awards(user_pid,activity_id,started_at,started_at_ns,effort_id);
CREATE INDEX segment_overall_awards_recording ON segment_overall_awards(recording_id);
CREATE INDEX segment_overall_awards_segment ON segment_overall_awards(segment_id);
ALTER TABLE activity_achievement_highlights ALTER COLUMN personal_rank DROP NOT NULL;
ALTER TABLE activity_achievement_highlights ADD COLUMN earned_segment_title text;
ALTER TABLE activity_achievement_highlights ADD COLUMN overall_rank smallint CHECK(overall_rank BETWEEN 1 AND 10);
ALTER TABLE activity_achievement_highlights ADD CONSTRAINT activity_achievement_highlights_population
 CHECK((personal_rank IS NULL) <> (overall_rank IS NULL));
-- Existing source data is preserved. Matching and publication are explicitly requested.
-- +goose Down
-- Refuse to discard earned global achievements during a downgrade.
ALTER TABLE activity_achievement_highlights ALTER COLUMN personal_rank SET NOT NULL;
ALTER TABLE activity_achievement_highlights DROP CONSTRAINT activity_achievement_highlights_population;
ALTER TABLE activity_achievement_highlights DROP COLUMN overall_rank, DROP COLUMN earned_segment_title;
DROP TABLE segment_overall_awards,segment_overall_standings,segment_global_efforts,segment_global_matches;
