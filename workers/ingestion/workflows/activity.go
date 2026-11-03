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
	TaskQueue             = "activity-ingestion"
	ImportWorkflow        = "activity.import"
	ManualUploadWorkflow  = "upload.manual"
	LoadFITActivity       = "activity.load-fit"
	LoadGPXActivity       = "activity.load-gpx"
	LoadTCXActivity       = "activity.load-tcx"
	LoadJSONActivity      = "activity.load-json"
	SaveActivity          = "activity.save"
	CreateActivitySamples = "activity.create-samples"
	CreateActivityDetail  = "activity.create-detail"
	CreateActivitySummary = "activity.create-summary"
	CreateActivityRoute   = "activity.create-route"
	ResolveLocation       = "activity.resolve-location"
)

// ManualUpload is the entry workflow for a single manual upload.
// It enqueues the same ActivityImport DAG used by the other import entry workflows.
func ManualUpload(ctx workflow.Context, activityImport activity.Import) (string, error) {
	if workflow.GetVersion(ctx, "manual-upload-history", workflow.DefaultVersion, 1) == workflow.DefaultVersion {
		return importManual(ctx, activityImport)
	}

	return trackedUpload(ctx, activityImport)
}

// ActivityImport is the shared DAG for manual, extracted bulk and Strava activities.
// It creates samples, detail, summary and route outputs before selecting the completed activity.
// File I/O and parsing belong in Temporal Activities, never in the workflow.
func ActivityImport(ctx workflow.Context, activityImport activity.Import) (string, error) {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{StartToCloseTimeout: 5 * time.Minute})

	var recordingID string

	var err error
	if workflow.GetVersion(ctx, "recording-output-stages", workflow.DefaultVersion, 1) == workflow.DefaultVersion {
		recordingID, err = loadLegacy(ctx, activityImport)
	} else {
		recordingID, err = saveOutputs(ctx, activityImport)
	}

	if err != nil {
		return "", err
	}

	var reference activity.Reference

	err = workflow.ExecuteActivity(ctx, SaveActivity, activityImport, recordingID).Get(ctx, &reference)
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

// loadLegacy preserves command history for executions that began before output staging.
func loadLegacy(ctx workflow.Context, activityImport activity.Import) (string, error) {
	var recordingID string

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

	if err := loaded.Get(ctx, &recordingID); err != nil {
		return "", err
	}

	return recordingID, nil
}

func saveOutputs(ctx workflow.Context, source activity.Import) (string, error) {
	var id string
	if err := workflow.ExecuteActivity(ctx, CreateActivitySamples, source).Get(ctx, &id); err != nil {
		return "", err
	}

	for _, stage := range []string{CreateActivityDetail, CreateActivitySummary, CreateActivityRoute} {
		if err := workflow.ExecuteActivity(ctx, stage, source, id).Get(ctx, nil); err != nil {
			return "", err
		}
	}

	return id, nil
}
