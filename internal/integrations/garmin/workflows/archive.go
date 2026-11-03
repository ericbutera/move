// Package workflows defines Garmin activity ingestion DAGs.
package workflows

import (
	"github.com/ericbutera/move/internal/activity"
	ingestion "github.com/ericbutera/move/workers/ingestion/workflows"
	"go.temporal.io/sdk/workflow"
)

const (
	BulkUploadWorkflow  = "upload.bulk.garmin"
	ReadArchiveActivity = "garmin.read-archive-batch"
)

func BulkUpload(ctx workflow.Context, activityImport activity.Import, workspace activity.ArchiveWorkspace,
	cursor activity.ArchiveCursor,
) (activity.ArchiveResult, error) {
	return ingestion.ImportArchive(ctx, activityImport, workspace, cursor, activity.ProviderGarmin, ReadArchiveActivity)
}
