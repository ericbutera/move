// Package workflows defines Garmin activity ingestion DAGs.
package workflows

import (
	"github.com/ericbutera/move/internal/activity"
	ingestion "github.com/ericbutera/move/workers/ingestion/workflows"
	"go.temporal.io/sdk/workflow"
)

const (
	BulkUploadWorkflow        = "upload.bulk.garmin"
	ExtractActivitiesActivity = "garmin.extract-activities"
)

func BulkUpload(ctx workflow.Context, activityImport activity.Import, cursor activity.ArchiveCursor,
) (activity.ArchiveResult, error) {
	return ingestion.ExtractActivities(ctx, activityImport, cursor, ExtractActivitiesActivity)
}
