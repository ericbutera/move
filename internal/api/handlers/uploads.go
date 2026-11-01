package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
	"github.com/google/uuid"
)

type UploadService interface {
	UploadActivity(context.Context, uuid.UUID, string, []byte) (uuid.UUID, error)
}

type Uploads struct {
	service UploadService
}

func NewUploads(service UploadService) *Uploads {
	return &Uploads{service: service}
}

func (handler *Uploads) Activity(
	ctx context.Context, user identity.Principal, input *models.ActivityUploadRequest,
) (*models.ActivityUploadResponse, error) {
	id, err := handler.service.UploadActivity(ctx, user.ID, input.Filename, input.RawBody)
	if err != nil {
		return nil, problem.From(err)
	}

	response := &models.ActivityUploadResponse{CacheControl: "no-store"}
	response.Body.ID = id

	return response, nil
}
