package segmentviews

import (
	"context"

	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/google/uuid"
)

// CreateStandings persists competition ranks over the owner's current valid timed efforts.
func (repository *Repository) CreateStandings(ctx context.Context, owner, id uuid.UUID) error {
	return repository.replace(ctx, owner, id, func(client *ent.Client) error {
		ranks, summary, err := readStandings(ctx, client, owner, id)
		if err != nil {
			return err
		}

		if _, err := client.ExecContext(ctx, "DELETE FROM segment_standings WHERE segment_id=$1 AND user_pid=$2",
			id, owner); err != nil {
			return err
		}

		if err := writeStandings(ctx, client, owner, id, ranks); err != nil {
			return err
		}

		if err := writeYearlyBests(ctx, client, owner, id, yearlyBests(ranks)); err != nil {
			return err
		}

		return writeSummary(ctx, client, owner, id, summary)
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
