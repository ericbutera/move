package workflows

import (
	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
	"go.temporal.io/sdk/workflow"
)

// Each history page publishes personal results for its actual riders in stable order.
func publishSegmentPage(ctx workflow.Context, id uuid.UUID, references []activity.Reference) error {
	owners := make([]uuid.UUID, 0, len(references))

	byOwner := make(map[uuid.UUID][]activity.Reference)
	for _, reference := range references {
		if len(byOwner[reference.UserID]) == 0 {
			owners = append(owners, reference.UserID)
		}

		byOwner[reference.UserID] = append(byOwner[reference.UserID], reference)
	}

	for _, owner := range owners {
		if err := publishPersonalSegment(ctx, owner, id); err != nil {
			return err
		}

		if err := workflow.ExecuteActivity(ctx, CreateActivityAchievements, byOwner[owner]).Get(ctx, nil); err != nil {
			return err
		}
	}

	return nil
}
