-- +goose Up
-- Activity-owned publication; matching and definition award refreshes do not
-- cascade another activity's last completed highlight selection.
CREATE TABLE activity_achievements (
 activity_id uuid PRIMARY KEY REFERENCES activities(id) ON DELETE CASCADE,
 recording_id uuid NOT NULL,
 recording_sha256 text NOT NULL CHECK(length(recording_sha256)=64),
 user_pid uuid NOT NULL,
 award_count integer NOT NULL CHECK(award_count>=0),
 calculated_at timestamptz NOT NULL
);
CREATE INDEX activity_achievements_recording ON activity_achievements(recording_id);

-- These are chosen references, retained with their publication rather than
-- coupled to the lifetime of a regenerated effort or award.
CREATE TABLE activity_achievement_highlights (
 activity_id uuid NOT NULL REFERENCES activity_achievements(activity_id) ON DELETE CASCADE,
 position smallint NOT NULL CHECK(position>=0 AND position<10),
 effort_id uuid NOT NULL,
 segment_id uuid NOT NULL,
 kind text NOT NULL,
 PRIMARY KEY(activity_id,position)
);

-- +goose Down
DROP TABLE activity_achievement_highlights;
DROP TABLE activity_achievements;
