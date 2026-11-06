package activities

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/ent"
)

// CreateAchievementSummaries publishes only current source selections, one small
// page at a time. Callers pass the existing selected-history references.
func (repository *Repository) CreateAchievementSummaries(ctx context.Context, references []activity.Reference) error {
	if len(references) == 0 {
		return nil
	}

	if len(references) > 25 {
		return activity.ErrInvalidReference
	}

	tx, err := repository.client.Tx(ctx)
	if err != nil {
		return err
	}

	if err := publishAchievements(ctx, tx.Client(), references); err != nil {
		return errors.Join(err, tx.Rollback())
	}

	return tx.Commit()
}

func publishAchievements(ctx context.Context, client *ent.Client, references []activity.Reference) error {
	current, err := lockSelectedReferences(ctx, client, references)
	if err != nil || len(current) == 0 {
		return err
	}

	selections, err := readAchievementSelections(ctx, client, current)
	if err != nil {
		return err
	}

	current, err = changedAchievementSummaries(ctx, client, current, selections)
	if err != nil || len(current) == 0 {
		return err
	}

	if err := writeAchievementSummaries(ctx, client, current, selections); err != nil {
		return err
	}

	return replaceAchievementHighlights(ctx, client, current, selections)
}
