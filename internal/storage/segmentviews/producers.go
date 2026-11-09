package segmentviews

import (
	"context"

	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/ent"
	"github.com/ericbutera/move/internal/storage/ent/segmentstanding"
	"github.com/google/uuid"
)

// CreateStandings persists competition ranks over the owner's current valid timed efforts.
func (repository *Repository) CreateStandings(ctx context.Context, owner, id uuid.UUID) error {
	return repository.replace(ctx, owner, id, func(client *ent.Client) error {
		ranks, summary, err := readStandings(ctx, client, owner, id)
		if err != nil {
			return err
		}

		if _, err := client.SegmentStanding.Delete().Where(segmentstanding.SegmentIDEQ(id), segmentstanding.UserPidEQ(owner)).Exec(ctx); err != nil {
			return err
		}

		if err := writeStandings(ctx, client, owner, id, ranks); err != nil {
			return err
		}

		candidates := timedCandidates(ranks)

		if err := writeYearlyBests(ctx, client, owner, id, yearlyBests(candidates)); err != nil {
			return err
		}

		if err := writePeriodBests(ctx, client, owner, id, segment.PeriodBests(candidates)); err != nil {
			return err
		}

		return writeSummary(ctx, client, owner, id, summary)
	})
}

// CreateAchievements publishes immutable import-time awards without replaying history.
func (repository *Repository) CreateAchievements(ctx context.Context, owner, id uuid.UUID) error {
	return repository.replace(ctx, owner, id, func(client *ent.Client) error {
		return publishEarnedAwards(ctx, client, owner, id)
	})
}
