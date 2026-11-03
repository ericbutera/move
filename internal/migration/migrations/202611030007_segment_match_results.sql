-- +goose Up
-- A result exists even when matching produced no efforts. Each pair names
-- immutable saved observations and an immutable segment route.
CREATE TABLE segment_match_results (
 recording_id uuid NOT NULL REFERENCES recordings(id) ON DELETE CASCADE,
 segment_id uuid NOT NULL REFERENCES segments(id) ON DELETE CASCADE,
 PRIMARY KEY(recording_id,segment_id)
);
INSERT INTO segment_match_results(recording_id,segment_id)
 SELECT DISTINCT recording_id,segment_id FROM segment_efforts;
ALTER TABLE segment_efforts ADD CONSTRAINT segment_efforts_result
 FOREIGN KEY(recording_id,segment_id) REFERENCES segment_match_results(recording_id,segment_id) ON DELETE CASCADE;

-- +goose Down
ALTER TABLE segment_efforts DROP CONSTRAINT segment_efforts_result;
DROP TABLE segment_match_results;
