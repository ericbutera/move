-- +goose Up
ALTER TABLE segment_efforts
    ADD COLUMN earned_award text,
    ADD COLUMN earned_personal_rank smallint CHECK (earned_personal_rank BETWEEN 1 AND 10);

ALTER TABLE segment_awards
    ADD COLUMN personal_rank smallint NOT NULL DEFAULT 1 CHECK (personal_rank BETWEEN 1 AND 10),
    DROP CONSTRAINT segment_awards_kind_check;
ALTER TABLE segment_awards ADD CONSTRAINT segment_awards_kind_check
    CHECK (kind IN ('first', 'personal-best', 'matched-best', 'second-best', 'third-best', 'top-ten'));
ALTER TABLE segment_efforts ADD CONSTRAINT segment_efforts_earned_award_check
    CHECK (earned_award IN ('first', 'personal-best', 'matched-best', 'second-best', 'third-best', 'top-ten'));

-- Preserve published awards without reranking history. User repair is explicit.
UPDATE segment_efforts e SET earned_award=w.kind, earned_personal_rank=w.personal_rank
FROM segment_awards w WHERE w.effort_id=e.id;

ALTER TABLE activity_achievement_highlights DROP CONSTRAINT activity_achievement_highlights_personal_rank_check;
ALTER TABLE activity_achievement_highlights ADD CONSTRAINT activity_achievement_highlights_personal_rank_check
    CHECK (personal_rank BETWEEN 1 AND 10);

-- +goose Down
-- Native constraint validation refuses a lossy downgrade when newer award kinds exist.
ALTER TABLE segment_awards DROP CONSTRAINT segment_awards_kind_check;
ALTER TABLE segment_awards ADD CONSTRAINT segment_awards_kind_check
    CHECK (kind IN ('first', 'personal-best', 'matched-best'));
ALTER TABLE activity_achievement_highlights DROP CONSTRAINT activity_achievement_highlights_personal_rank_check;
ALTER TABLE activity_achievement_highlights ADD CONSTRAINT activity_achievement_highlights_personal_rank_check
    CHECK (personal_rank BETWEEN 1 AND 3);
ALTER TABLE segment_awards DROP COLUMN personal_rank;
ALTER TABLE segment_efforts DROP COLUMN earned_award, DROP COLUMN earned_personal_rank;
