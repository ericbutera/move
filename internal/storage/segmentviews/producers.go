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
 WHERE e.segment_id=$1 AND e.user_pid=$2)`,
			`INSERT INTO segment_standings(effort_id,rank)
 SELECT e.id,rank() OVER(ORDER BY e.duration_seconds)::int FROM segment_efforts e
 WHERE e.segment_id=$1 AND e.user_pid=$2 AND e.duration_seconds>0`,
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

		if _, err := client.ExecContext(ctx, `DELETE FROM segment_awards WHERE segment_id=$1 AND user_pid=$2`,
			id, owner); err != nil {
			return err
		}

		return writeHistoricalAwards(ctx, client, owner, id, awards)
	})
}
