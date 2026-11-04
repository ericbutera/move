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
	ArchiveImportWorkflow = "activity.import-archive-entry"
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

// ActivityImport is the shared DAG for individual manual and provider activities.
// It creates samples, detail, summary and route outputs before selecting the completed activity.
// File I/O and parsing belong in Temporal Activities, never in the workflow.
func ActivityImport(ctx workflow.Context, activityImport activity.Import) (string, error) {
	return importActivity(ctx, activityImport, PostImportWorkflow)
}

// ArchiveActivityImport saves an archive entry without publishing fitness history per file.
func ArchiveActivityImport(ctx workflow.Context, source activity.Import) (string, error) {
	return importActivity(ctx, source, RebuildAnalysisWorkflow)
}

func importActivity(ctx workflow.Context, activityImport activity.Import, analysis string) (string, error) {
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

	if err := startAnalysis(ctx, analysis, activityImport, reference); err != nil {
		return "", err
	}

	return recordingID, nil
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
