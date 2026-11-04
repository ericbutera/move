package ingestion

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
)

type ClimbOutputs interface {
	CreateClimbs(context.Context, activity.Reference) error
}

func (steps *Activities) CreateClimbs(ctx context.Context, reference activity.Reference) error {
	return contentError(steps.Climbs.CreateClimbs(ctx, reference))
}
