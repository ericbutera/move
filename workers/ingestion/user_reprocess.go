package ingestion

import (
	"context"
	"errors"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
	"go.temporal.io/sdk/temporal"
)

type UserReprocessHistory interface {
	UserReprocessPage(context.Context, activity.UserReprocessScope, uuid.UUID) ([]activity.Reference, error)
}

func (steps *Activities) ListUserReprocessActivities(ctx context.Context, scope activity.UserReprocessScope,
	after uuid.UUID,
) ([]activity.Reference, error) {
	return steps.ReprocessHistory.UserReprocessPage(ctx, scope, after)
}

// PrepareUserReprocess preserves the selected source fence and allocates the replacement once before decoding.
func (steps *Activities) PrepareUserReprocess(ctx context.Context, reference activity.Reference) (activity.Replacement, error) {
	replacement, err := steps.Replacements.ReplacementSource(ctx, reference.UserID, reference.ID)
	if errors.Is(err, activity.ErrNotFound) || (err == nil && replacement.Expected != reference) {
		return activity.Replacement{}, temporal.NewNonRetryableApplicationError("Activity was deleted or its source changed", "UserReprocessSkipped", nil)
	}

	if err != nil {
		return activity.Replacement{}, contentError(err)
	}

	if replacement.Source.UserID != reference.UserID {
		return activity.Replacement{}, contentError(activity.ErrInvalidReference)
	}

	replacement.RecordingID = uuid.New()

	return replacement, nil
}
