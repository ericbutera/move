-- +goose Up
CREATE TABLE recording_match_summaries (
 recording_id uuid PRIMARY KEY REFERENCES recordings(id) ON DELETE CASCADE,
 activity_id uuid NOT NULL REFERENCES activities(id) ON DELETE CASCADE,
 user_pid uuid NOT NULL,
 recording_sha256 text NOT NULL CHECK(length(recording_sha256)=64),
 effort_count integer NOT NULL CHECK(effort_count>=0),
 matching_complete boolean NOT NULL,
 playback_complete boolean NOT NULL,
 playback_populated boolean NOT NULL,
 calculated_at timestamptz NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX recording_match_summaries_owner ON recording_match_summaries(user_pid);
CREATE INDEX recording_match_summaries_activity ON recording_match_summaries(activity_id);
-- Existing history is published explicitly from saved match/view facts.
-- +goose Down
DROP TABLE recording_match_summaries;
