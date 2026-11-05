package workflows

import (
	"github.com/ericbutera/move/internal/activity"
	"go.temporal.io/sdk/workflow"
)

// PreviewTaskQueue keeps Chromium work waiting durably without occupying ingestion slots.
const PreviewTaskQueue = "activity-previews"

func previewActivity(ctx workflow.Context, reference activity.Reference) workflow.Future {
	return workflow.ExecuteActivity(workflow.WithTaskQueue(ctx, PreviewTaskQueue), CreatePreviewImage, reference)
}
