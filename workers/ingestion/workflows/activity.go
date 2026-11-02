// Package workflows defines activity ingestion DAGs.
package workflows

import (
	"path"
	"time"

	"github.com/ericbutera/move/internal/activity"
	sdktemporal "go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	TaskQueue            = "activity-ingestion"
	ImportWorkflow       = "activity.import"
	ManualUploadWorkflow = "upload.manual"
	LoadFITActivity      = "activity.load-fit"
	LoadGPXActivity      = "activity.load-gpx"
	LoadTCXActivity      = "activity.load-tcx"
	LoadJSONActivity     = "activity.load-json"
	SaveActivity         = "activity.save"
	ResolveLocation      = "activity.resolve-location"
)

// ManualUpload is the entry workflow for a single manual upload.
// It enqueues the same ActivityImport DAG used by the other import entry workflows.
func ManualUpload(ctx workflow.Context, activityImport activity.Import) (string, error) {
	var recordingID string

	err := workflow.ExecuteChildWorkflow(ctx, ImportWorkflow, activityImport).Get(ctx, &recordingID)

	return recordingID, err
}

// ActivityImport is the shared DAG for manual, extracted bulk and Strava activities.
// It selects a format-specific load step, then runs the shared save step.
// File I/O and parsing belong in Temporal Activities, never in the workflow.
func ActivityImport(ctx workflow.Context, activityImport activity.Import) (string, error) {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{StartToCloseTimeout: 5 * time.Minute})

	var loaded workflow.Future

	switch path.Ext(activityImport.RawActivity) {
	case activity.ExtensionFIT:
		loaded = workflow.ExecuteActivity(ctx, LoadFITActivity, activityImport)
	case activity.ExtensionGPX:
		loaded = workflow.ExecuteActivity(ctx, LoadGPXActivity, activityImport)
	case activity.ExtensionTCX:
		loaded = workflow.ExecuteActivity(ctx, LoadTCXActivity, activityImport)
	case activity.ExtensionJSON:
		loaded = workflow.ExecuteActivity(ctx, LoadJSONActivity, activityImport)
	default:
		return "", sdktemporal.NewNonRetryableApplicationError("unsupported recording format", "InvalidRecording", nil)
	}

	var recordingID string

	if err := loaded.Get(ctx, &recordingID); err != nil {
		return "", err
	}

	var reference activity.Reference

	err := workflow.ExecuteActivity(ctx, SaveActivity, activityImport, recordingID).Get(ctx, &reference)
	if err != nil {
		return "", err
	}

	locationContext := workflow.WithActivityOptions(ctx,
		workflow.ActivityOptions{
			StartToCloseTimeout: 30 * time.Second,
			RetryPolicy:         &sdktemporal.RetryPolicy{MaximumAttempts: 3},
		})
	if err := workflow.ExecuteActivity(locationContext,
		ResolveLocation,
		activityImport,
		reference).
		Get(ctx,
			nil); err != nil {
		workflow.GetLogger(ctx).
			Info("Activity saved; place resolution unavailable",
				"activity_id",
				reference.ID.String(),
				"error",
				err)
	}

	return recordingID, err
}
