package segmentviews

import (
	"context"

	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

// CreateStandings persists competition ranks over the owner's current valid timed efforts.
func (repository *Repository) CreateStandings(ctx context.Context, owner, id uuid.UUID) error {
	return repository.replace(ctx, owner, id, func(client *ent.Client) error {
		for _, query := range []string{
			`DELETE FROM segment_standings WHERE effort_id IN(SELECT e.id FROM segment_efforts e
 JOIN segments s ON s.id=e.segment_id WHERE s.id=$1 AND s.user_pid=$2)`,
			`INSERT INTO segment_standings(effort_id,rank)
 SELECT e.id,rank() OVER(ORDER BY e.duration_seconds)::int FROM segment_efforts e
 JOIN activities a ON a.recording_id=e.recording_id AND a.deleted_at IS NULL
 JOIN recordings r ON r.id=e.recording_id AND r.sha256=a.recording_sha256
 WHERE e.segment_id=$1 AND a.user_pid=$2 AND e.duration_seconds>0`,
		} {
			if _, err := client.ExecContext(ctx, query, id, owner); err != nil {
				return err
			}
		}

		return nil
	})
}

// CreateAchievements uses exact saved effort chronology, not the activity's start or current ranks.
func (repository *Repository) CreateAchievements(ctx context.Context, owner, id uuid.UUID) error {
	return repository.replace(ctx, owner, id, func(client *ent.Client) error {
		awards, err := readHistoricalAwards(ctx, client, owner, id)
		if err != nil {
			return err
		}

		if _, err := client.ExecContext(ctx, `DELETE FROM segment_awards WHERE effort_id IN
 (SELECT id FROM segment_efforts WHERE segment_id=$1)`, id); err != nil {
			return err
		}

		return writeHistoricalAwards(ctx, client, awards)
	})
}
