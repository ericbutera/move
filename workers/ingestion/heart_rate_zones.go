package ingestion

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
)

type HeartRateZoneOutputs interface {
	CreateHeartRateZones(context.Context, activity.Reference) error
}

func (steps *Activities) CreateHeartRateZones(ctx context.Context, reference activity.Reference) error {
	return contentError(steps.HeartRateZones.CreateHeartRateZones(ctx, reference))
}
