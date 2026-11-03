package workflows

import (
	"github.com/ericbutera/move/internal/activity"
	ingestion "github.com/ericbutera/move/workers/ingestion/workflows"
	"go.temporal.io/sdk/workflow"
)

const (
	BulkUploadWorkflow  = "upload.bulk.strava"
	ReadArchiveActivity = "strava.read-archive-batch"
)

func BulkUpload(ctx workflow.Context, activityImport activity.Import, workspace activity.ArchiveWorkspace,
	cursor activity.ArchiveCursor,
) (activity.ArchiveResult, error) {
	return ingestion.ImportArchive(ctx, activityImport, workspace, cursor, activity.ProviderStrava, ReadArchiveActivity)
}
