package segmentviews

import (
	"context"

	"github.com/google/uuid"
)

// CreateStandings persists competition ranks over the owner's current valid timed efforts.
func (repository *Repository) CreateStandings(ctx context.Context, owner, id uuid.UUID) error {
	return repository.replace(ctx, owner, id, []string{
		`DELETE FROM segment_standings WHERE effort_id IN(SELECT e.id FROM segment_efforts e
 JOIN segments s ON s.id=e.segment_id WHERE s.id=$1 AND s.user_pid=$2)`,
		`INSERT INTO segment_standings(effort_id,rank)
 SELECT e.id,rank() OVER(ORDER BY e.duration_seconds)::int FROM segment_efforts e
 JOIN activities a ON a.recording_id=e.recording_id AND a.deleted_at IS NULL
 WHERE e.segment_id=$1 AND a.user_pid=$2 AND e.duration_seconds>0`,
	})
}

// CreateAchievements rebuilds chronological earned awards independently of current ranks.
func (repository *Repository) CreateAchievements(ctx context.Context, owner, id uuid.UUID) error {
	return repository.replace(ctx, owner, id, []string{
		`DELETE FROM segment_awards WHERE effort_id IN(SELECT e.id FROM segment_efforts e
 JOIN segments s ON s.id=e.segment_id WHERE s.id=$1 AND s.user_pid=$2)`,
		`WITH history AS (
 SELECT e.id,e.duration_seconds,min(e.duration_seconds) OVER(ORDER BY a.started_at,e.first_sample,e.id
 ROWS BETWEEN UNBOUNDED PRECEDING AND 1 PRECEDING) previous
 FROM segment_efforts e JOIN activities a ON a.recording_id=e.recording_id AND a.deleted_at IS NULL
 WHERE e.segment_id=$1 AND a.user_pid=$2 AND a.started_at IS NOT NULL AND e.duration_seconds>0)
 INSERT INTO segment_awards(effort_id,kind) SELECT id,CASE WHEN previous IS NULL THEN 'first'
 WHEN duration_seconds<previous THEN 'personal-best' ELSE 'matched-best' END FROM history
 WHERE previous IS NULL OR duration_seconds<=previous`,
	})
}
