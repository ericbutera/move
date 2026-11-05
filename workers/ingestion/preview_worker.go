package ingestion

import (
	"time"

	"github.com/ericbutera/move/workers/ingestion/workflows"
	sdkactivity "go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

const previewExecutionSlots = 1

// Chromium renders serially. Keep excess previews in Temporal until a slot is available.
// Each import-worker process owns one preview slot; ordinary ingestion keeps its own capacity.
func previewWorker(connection client.Client, steps *Activities, shutdown time.Duration) worker.Worker {
	runner := worker.New(connection, workflows.PreviewTaskQueue, worker.Options{
		WorkerStopTimeout: shutdown, DisableWorkflowWorker: true, MaxConcurrentActivityExecutionSize: previewExecutionSlots,
	})
	runner.RegisterActivityWithOptions(steps.CreatePreviewImage,
		sdkactivity.RegisterOptions{Name: workflows.CreatePreviewImage})

	runner.RegisterActivityWithOptions(steps.RebuildPreviewImage, sdkactivity.RegisterOptions{Name: workflows.RebuildPreviewImage})

	return runner
}
