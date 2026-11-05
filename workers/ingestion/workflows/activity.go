// Package workflows defines activity ingestion DAGs.
package workflows

import (
	"time"

	"github.com/ericbutera/move/internal/activity"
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
	id, err := trackedUpload(ctx, activityImport)
	if err != nil {
		return id, err
	}

	return id, StartImportFinalization(ctx, activityImport.UserID)
}

// ActivityImport is the shared DAG for manual, provider and archive activities.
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

	reference, err = applyMetadata(ctx, activityImport, reference)
	if err != nil {
		return "", err
	}

	if err := analyzeActivity(ctx, activityImport, reference); err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}

		workflow.GetLogger(ctx).Info("Activity saved; some analysis failed", "activity_id", reference.ID, "error", err)
	}

	return reference.RecordingID.String(), nil
}

func saveOutputs(ctx workflow.Context, source activity.Import) (string, error) {
	var id string

	if err := workflow.ExecuteActivity(ctx, CreateActivitySamples, source).Get(ctx, &id); err != nil {
		return "", err
	}

	if err := completeOutputs(ctx, source, id); err != nil {
		return "", err
	}

	return id, nil
}

func completeOutputs(ctx workflow.Context, source activity.Import, id string) error {
	for _, stage := range []string{CreateActivityDetail, CreateActivitySummary, CreateActivityRoute} {
		if err := workflow.ExecuteActivity(ctx, stage, source, id).Get(ctx, nil); err != nil {
			return err
		}
	}

	return nil
}
