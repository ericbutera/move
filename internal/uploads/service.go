// Package uploads wires single uploads to activity ingestion.
package uploads

import (
	"context"
	"errors"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/bucket"
	"github.com/ericbutera/move/workers/ingestion/workflows"
	"github.com/google/uuid"
	"go.temporal.io/sdk/client"
)

const MaxActivityUploadSize = activity.MaxFileBytes

type History interface {
	Create(context.Context, uuid.UUID, activity.Upload) error
	Update(context.Context, activity.UploadOutcome) error
	FindPage(context.Context, uuid.UUID, models.UploadListRequest) ([]activity.Upload, error)
}

// Service retains originals and receipts before starting their import workflow.
type Service struct {
	bucket   *bucket.Bucket
	temporal client.Client
	history  History
	indexed  bool
}

func NewService(bucket *bucket.Bucket, temporal client.Client, history History) *Service {
	return &Service{bucket: bucket, temporal: temporal, history: history}
}

func (service *Service) UploadActivity(ctx context.Context, owner uuid.UUID, filename string, data []byte,
) (activity.Upload, error) {
	extension, err := ManualUploadExtension(filename)
	if err != nil {
		return activity.Upload{}, err
	}

	source, err := service.bucket.WriteRawActivity(ctx, owner, filename, extension, data)
	if err != nil {
		return activity.Upload{}, err
	}

	upload := activity.Upload{
		ID:        uuid.New(),
		Filename:  source.OriginalFilename,
		SizeBytes: int64(len(data)),
		CreatedAt: time.Now().UTC(),
		Status:    "queued",
	}
	if err := service.history.Create(ctx, owner, upload); err != nil {
		return activity.Upload{}, err
	}

	_, err = service.temporal.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID: upload.ID.String(), TaskQueue: workflows.TaskQueue,
	}, workflows.ManualUploadWorkflow, source)
	if err == nil {
		return upload, nil
	}

	message := "The file was saved, but processing could not be started. Upload it again."
	upload.Status, upload.Message = "failed", &message
	// Report the retained receipt even when enqueueing fails so the user sees what happened.
	updateErr := service.history.Update(context.WithoutCancel(ctx), activity.UploadOutcome{
		Owner: owner, ID: upload.ID, Status: upload.Status, Message: upload.Message,
	})
	if updateErr != nil {
		return activity.Upload{}, errors.Join(err, updateErr)
	}

	return upload, nil
}

func (service *Service) WithWorkflowMetadata(indexed bool) *Service {
	service.indexed = indexed

	return service
}
