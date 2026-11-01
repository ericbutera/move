// Package workflows defines activity ingestion DAGs.
package workflows

import (
	"path"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/core/temporal"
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
)

// ManualUpload is the entry workflow for a single manual upload.
// It enqueues the same ActivityImport DAG used by the other import entry workflows.
func ManualUpload(ctx workflow.Context, activityImport activity.Import) (string, error) {
	var storageURI string

	err := workflow.ExecuteChildWorkflow(ctx, ImportWorkflow, activityImport).Get(ctx, &storageURI)

	return storageURI, err
}

// ActivityImport is the shared DAG for manual, extracted bulk and Strava activities.
// It selects a format-specific load step, then runs the shared save step.
// File I/O and parsing belong in Temporal Activities, never in the workflow.
func ActivityImport(ctx workflow.Context, activityImport activity.Import) (string, error) {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{StartToCloseTimeout: 5 * time.Minute})

	var loaded workflow.Future

	switch path.Ext(activityImport.RawActivity) {
	case ".fit":
		loaded = workflow.ExecuteActivity(ctx, LoadFITActivity, activityImport)
	case ".gpx":
		loaded = workflow.ExecuteActivity(ctx, LoadGPXActivity, activityImport)
	case ".tcx":
		loaded = workflow.ExecuteActivity(ctx, LoadTCXActivity, activityImport)
	case ".json":
		loaded = workflow.ExecuteActivity(ctx, LoadJSONActivity, activityImport)
	default:
		// TODO: implement
		return "", temporal.Unimplemented()
	}

	var storageURI string

	if err := loaded.Get(ctx, &storageURI); err != nil {
		return "", err
	}

	err := workflow.ExecuteActivity(ctx, SaveActivity, activityImport, storageURI).Get(ctx, nil)

	return storageURI, err
}
