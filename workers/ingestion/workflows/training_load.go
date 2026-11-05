package workflows

import (
	"errors"

	"github.com/ericbutera/move/internal/activity"
	fitnessflows "github.com/ericbutera/move/workers/fitness/workflows"
	"go.temporal.io/sdk/workflow"
)

// Zone facts settle before load estimation; optional rendering never blocks this dependency.
func activityTrainingLoad(ctx workflow.Context, reference activity.Reference) error {
	zoneErr := workflow.ExecuteActivity(ctx, CreateHeartRateZones, reference).Get(ctx, nil)

	statusErr := recordFailure(ctx, RecordHeartRateZoneFailure, reference, zoneErr)
	if zoneErr != nil || statusErr != nil {
		return errors.Join(zoneErr, statusErr)
	}

	return workflow.ExecuteActivity(ctx, fitnessflows.CreateActivityLoad, reference).Get(ctx, nil)
}
