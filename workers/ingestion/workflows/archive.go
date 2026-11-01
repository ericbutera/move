package workflows

import (
	"time"

	"github.com/ericbutera/move/internal/activity"
	"go.temporal.io/sdk/workflow"
)

const BulkUploadWorkflow = "upload.bulk"

// BulkUpload enqueues the archive workflow chosen by the parent.
// Bulk upload must stream archives to object storage; do not buffer them for WriteAll.
func BulkUpload(ctx workflow.Context, activityImport activity.Import, archiveWorkflow string) error {
	return workflow.ExecuteChildWorkflow(ctx, archiveWorkflow, activityImport).Get(ctx, nil)
}

// ExtractActivities enqueues shared ingestion once for each extracted RawActivity.
func ExtractActivities(ctx workflow.Context, activityImport activity.Import, extractionActivity string) error {
	ctx = workflow.WithActivityOptions(ctx, workflow.ActivityOptions{StartToCloseTimeout: 30 * time.Minute})

	var imports []activity.Import

	if err := workflow.ExecuteActivity(ctx, extractionActivity, activityImport).Get(ctx, &imports); err != nil {
		return err
	}

	for _, extracted := range imports {
		if err := workflow.ExecuteChildWorkflow(ctx, ImportWorkflow, extracted).Get(ctx, nil); err != nil {
			return err
		}
	}

	return nil
}
