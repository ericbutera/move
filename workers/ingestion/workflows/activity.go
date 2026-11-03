// Package workflows defines activity ingestion DAGs.
package workflows

import (
	"time"

	"github.com/ericbutera/move/internal/activity"
	sdktemporal "go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

const (
	TaskQueue             = "activity-ingestion"
	ImportWorkflow        = "activity.import"
	ManualUploadWorkflow  = "upload.manual"
	SaveActivity          = "activity.save"
	CreateActivitySamples = "activity.create-samples"
	CreateActivityDetail  = "activity.create-detail"
	CreateActivitySummary = "activity.create-summary"
	CreateActivityRoute   = "activity.create-route"
	CreateActivityViews   = "activity.create-views"
	ResolveLocation       = "activity.resolve-location"
)

// ManualUpload is the entry workflow for a single manual upload.
// It enqueues the same ActivityImport DAG used by the other import entry workflows.
func ManualUpload(ctx workflow.Context, activityImport activity.Import) (string, error) {
	return trackedUpload(ctx, activityImport)
}

// ActivityImport is the shared DAG for manual, extracted bulk and Strava activities.
// It creates samples, detail, summary and route outputs before selecting the completed activity.
// File I/O and parsing belong in Temporal Activities, never in the workflow.
func ActivityImport(ctx workflow.Context, activityImport activity.Import) (string, error) {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{StartToCloseTimeout: 5 * time.Minute})

	recordingID, err := saveOutputs(ctx, activityImport)
	if err != nil {
		return "", err
	}

	var reference activity.Reference

	err = workflow.ExecuteActivity(ctx, SaveActivity, activityImport, recordingID).Get(ctx, &reference)
	if err != nil {
		return "", err
	}

	if err := workflow.ExecuteActivity(ctx, MatchActivitySegments, reference).Get(ctx, nil); err != nil {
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

func saveOutputs(ctx workflow.Context, source activity.Import) (string, error) {
	var id string

	if err := workflow.ExecuteActivity(ctx, CreateActivitySamples, source).Get(ctx, &id); err != nil {
		return "", err
	}

	for _, stage := range []string{CreateActivityDetail, CreateActivitySummary, CreateActivityRoute, CreateActivityViews} {
		if err := workflow.ExecuteActivity(ctx, stage, source, id).Get(ctx, nil); err != nil {
			return "", err
		}
	}

	return id, nil
}
