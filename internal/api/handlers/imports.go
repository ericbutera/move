package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
)

func (handler *Uploads) Submit(
	ctx context.Context, owner identity.Principal, input *models.SubmitImportRequest,
) (*models.ImportAcceptedResponse, error) {
	accepted, err := handler.service.Submit(ctx, owner.ID, input.Body.FileID)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.ImportAcceptedResponse{CacheControl: "no-store", Body: models.NewImportCommand(accepted)}, nil
}

func (handler *Uploads) Status(
	ctx context.Context, owner identity.Principal, input *models.ImportStatusRequest,
) (*models.ImportStatusResponse, error) {
	result, err := handler.service.Status(ctx, owner.ID, input.ImportID)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.ImportStatusResponse{CacheControl: "no-store", Body: models.NewImportResult(result)}, nil
}

func (handler *Uploads) Activity(
	ctx context.Context, owner identity.Principal, input *models.ActivityUploadRequest,
) (*models.ImportAcceptedResponse, error) {
	command, err := handler.service.UploadActivity(ctx, owner.ID, input.Filename, input.RawBody)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.ImportAcceptedResponse{CacheControl: "no-store", Body: models.NewImportCommand(command)}, nil
}
