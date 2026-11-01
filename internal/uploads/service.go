// Package uploads accepts a single original and enqueues its import.
package uploads

import (
	"context"
	"errors"
	"path"
	"strings"

	"github.com/ericbutera/move/contracts/activityimport"
	"github.com/google/uuid"
	"go.temporal.io/sdk/client"
	"gocloud.dev/blob"
)

const MaxActivityUploadSize = 50 * 1024 * 1024

var ErrActivityUpload = errors.New("choose one nonempty FIT, GPX or TCX file smaller than 50 MB")

type Service struct {
	bucket   *blob.Bucket
	temporal client.Client
}

func NewService(bucket *blob.Bucket, temporal client.Client) *Service {
	return &Service{bucket: bucket, temporal: temporal}
}

func (service *Service) UploadActivity(
	ctx context.Context, userID uuid.UUID, filename string, data []byte,
) (uuid.UUID, error) {
	filename = path.Base(strings.ReplaceAll(filename, "\\", "/"))
	if !validActivity(filename, len(data)) {
		return uuid.Nil, ErrActivityUpload
	}

	id := uuid.New()
	input := activityimport.Input{
		ID: id, UserID: userID, Filename: filename, Size: int64(len(data)),
		ObjectKey: "pending/" + userID.String() + "/" + id.String(),
	}
	// Durable staging keeps large uploads out of Temporal payloads.
	if err := service.bucket.WriteAll(ctx, input.ObjectKey, data, nil); err != nil {
		return uuid.Nil, err
	}

	_, err := service.temporal.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID: "manual-upload/" + id.String(), TaskQueue: activityimport.TaskQueue,
	}, activityimport.ManualWorkflow, input)

	return id, err
}

func validActivity(filename string, size int) bool {
	if size <= 0 || size >= MaxActivityUploadSize || len(filename) > 255 {
		return false
	}

	switch strings.ToLower(path.Ext(filename)) {
	case ".fit", ".gpx", ".tcx":
		return true
	default:
		return false
	}
}
