package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/google/uuid"
)

type ArchiveService interface {
	ArchiveStatus(context.Context, uuid.UUID, string) (uploads.ArchiveStatus, error)
	RetryArchive(context.Context, uuid.UUID, string) (uploads.ArchiveStatus, error)
}

type Archives struct{ service ArchiveService }

func NewArchives(service ArchiveService) *Archives { return &Archives{service: service} }

func (handler *Archives) Status(ctx context.Context, user identity.Principal, input *models.ArchiveRequest,
) (*models.ArchiveResponse, error) {
	result, err := handler.service.ArchiveStatus(ctx, user.ID, input.ID)

	return archiveResponse(result, err)
}

func (handler *Archives) Retry(ctx context.Context, user identity.Principal, input *models.ArchiveRequest,
) (*models.ArchiveResponse, error) {
	result, err := handler.service.RetryArchive(ctx, user.ID, input.ID)

	return archiveResponse(result, err)
}

func archiveResponse(result uploads.ArchiveStatus, err error) (*models.ArchiveResponse, error) {
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.ArchiveResponse{CacheControl: "no-store", Body: result}, nil
}
