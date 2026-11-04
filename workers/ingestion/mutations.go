package ingestion

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"go.temporal.io/sdk/temporal"
)

type ActivityMutations interface {
	Update(context.Context, uuid.UUID, models.UpdateActivityRequest) (models.ActivityDetails, error)
	Delete(context.Context, uuid.UUID, uuid.UUID) error
	ReplacementSource(context.Context, uuid.UUID, uuid.UUID) (activity.Replacement, error)
}

func (steps *Activities) ApplyActivityEdit(ctx context.Context, owner uuid.UUID,
	request models.UpdateActivityRequest,
) (activity.Replacement, error) {
	if _, err := steps.Mutations.Update(ctx, owner, request); err != nil {
		return activity.Replacement{}, mutationError(err)
	}

	replacement, err := steps.Mutations.ReplacementSource(ctx, owner, request.ID)

	return replacement, mutationError(err)
}

func (steps *Activities) ApplyActivityDeletion(ctx context.Context, owner, id uuid.UUID) error {
	return mutationError(steps.Mutations.Delete(ctx, owner, id))
}

func mutationError(err error) error {
	if errors.Is(err, activity.ErrNotFound) {
		return temporal.NewNonRetryableApplicationError(activity.ErrNotFound.Error(), workflows.ActivityNotFoundError, nil)
	}

	return err
}
