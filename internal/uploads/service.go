// Package uploads wires single uploads to activity ingestion.
package uploads

import (
	"context"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/bucket"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"go.temporal.io/sdk/client"
)

const MaxActivityUploadSize = activity.MaxFileBytes

// Service saves single manual uploads and enqueues their entry workflow.
// The shared ActivityImport workflow owns the subsequent ingestion steps.
type Service struct {
	bucket   *bucket.Bucket
	temporal client.Client
}

// NewService connects manual uploads to object storage and Temporal.
func NewService(bucket *bucket.Bucket, temporal client.Client) *Service {
	return &Service{bucket: bucket, temporal: temporal}
}

// UploadActivity validates the upload type, saves the bytes, then enqueues import.
func (service *Service) UploadActivity(
	ctx context.Context, userID uuid.UUID, filename string, rawActivity []byte,
) (activity.Import, error) {
	extension, err := ManualUploadExtension(filename)
	if err != nil {
		return activity.Import{}, err
	}

	activity, err := service.bucket.WriteRawActivity(ctx, userID, filename, extension, rawActivity)
	if err != nil {
		return activity, err
	}

	return activity, service.Enqueue(ctx, activity)
}

// Enqueue passes the saved file reference to the manual entry workflow.
func (service *Service) Enqueue(ctx context.Context, activity activity.Import) error {
	_, err := service.temporal.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		TaskQueue: workflows.TaskQueue,
	}, workflows.ManualUploadWorkflow, activity)

	return err
}
