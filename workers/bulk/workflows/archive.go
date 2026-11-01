// Package workflows wires full-account archive intake without extracting archives yet.
package workflows

import (
	"time"

	"github.com/ericbutera/move/contracts/activityimport"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	Workflow              = "upload.bulk"
	GarminWorkflow        = "upload.bulk.garmin"
	StravaWorkflow        = "upload.bulk.strava"
	GarminExtractActivity = "bulk.garmin.extract"
	StravaExtractActivity = "bulk.strava.extract"
)

// Input references a full account export ZIP, never the archive bytes.
type Input struct {
	Archive  activityimport.Input
	Provider string
}

func BulkUpload(ctx workflow.Context, input Input) error {
	var providerWorkflow string

	switch input.Provider {
	case "garmin":
		providerWorkflow = GarminWorkflow
	case "strava":
		providerWorkflow = StravaWorkflow
	default:
		return temporal.NewNonRetryableApplicationError("unsupported archive provider", "unsupported-provider", nil)
	}

	return workflow.ExecuteChildWorkflow(ctx, providerWorkflow, input.Archive).Get(ctx, nil)
}

func Garmin(ctx workflow.Context, archive activityimport.Input) error {
	return importArchive(ctx, archive, GarminExtractActivity)
}

func Strava(ctx workflow.Context, archive activityimport.Input) error {
	return importArchive(ctx, archive, StravaExtractActivity)
}

func importArchive(ctx workflow.Context, archive activityimport.Input, extractor string) error {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{StartToCloseTimeout: 30 * time.Minute})

	var files []activityimport.Input
	if err := workflow.ExecuteActivity(ctx, extractor, archive).Get(ctx, &files); err != nil {
		return err
	}

	for _, file := range files {
		if err := workflow.ExecuteChildWorkflow(ctx, activityimport.Workflow, file).Get(ctx, nil); err != nil {
			return err
		}
	}

	return nil
}
