package handlers

import (
	"context"

	activitymodel "github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
	"github.com/google/uuid"
)

// UploadService is the manual-upload service used by the HTTP handler.
type UploadService interface {
	History(context.Context, uuid.UUID, models.UploadListRequest) ([]activitymodel.Upload, error)
	UploadActivity(context.Context, uuid.UUID, string, []byte) (activitymodel.Upload, error)
}

// Uploads handles single uploads for an authenticated user.
type Uploads struct {
	service UploadService
}

// NewUploads connects the HTTP handler to the manual-upload service.
func NewUploads(service UploadService) *Uploads {
	return &Uploads{service: service}
}

// Activity saves the uploaded file and enqueues import through the service.
func (handler *Uploads) Activity(
	ctx context.Context, user identity.Principal, request *models.ActivityUploadRequest,
) (*models.ActivityUploadResponse, error) {
	activity, err := handler.service.UploadActivity(ctx, user.ID, request.Filename, request.RawBody)
	if err != nil {
		return nil, problem.From(err)
	}

	response := &models.ActivityUploadResponse{CacheControl: "no-store", Body: activity}

	return response, nil
}

func (handler *Uploads) History(ctx context.Context,
	user identity.Principal,
	request *models.UploadListRequest) (*models.UploadListResponse,
	error,
) {
	prepared, err := request.Prepare()
	if err != nil {
		return nil, problem.From(err)
	}

	rows, err := handler.service.History(ctx, user.ID, prepared)
	if err != nil {
		return nil, problem.From(err)
	}

	page, err := models.NewUploadPage(prepared, rows)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.UploadListResponse{CacheControl: "no-store", Body: page}, nil
}
