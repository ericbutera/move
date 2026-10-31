package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
)

func (handler *Uploads) Submit(
	ctx context.Context, owner identity.Principal, input *models.SubmitImportRequest,
) (*models.ImportAcceptedResponse, error) {
	command := activities.NewCommand(owner.ID, input.UploadID, input.AllowsDuplicates())

	accepted, err := handler.service.Submit(ctx, command)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.ImportAcceptedResponse{CacheControl: "no-store", Body: models.NewImportCommand(accepted)}, nil
}

func (handler *Uploads) Status(
	ctx context.Context, owner identity.Principal, input *models.ImportStatusRequest,
) (*models.ImportStatusResponse, error) {
	command := activities.NewCommand(owner.ID, input.UploadID, input.AllowDuplicates)

	result, err := handler.service.Status(ctx, command)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.ImportStatusResponse{CacheControl: "no-store", Body: models.NewImportResult(result)}, nil
}
