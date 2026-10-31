package api

import (
	"context"

	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/pagination"
)

func (handler *uploadHandler) submit(
	ctx context.Context, input *models.SubmitImportRequest,
) (*models.ImportAcceptedResponse, error) {
	ownerID, err := requestOwner(ctx)
	if err != nil {
		return nil, problem(err)
	}

	command := activities.NewCommand(ownerID, input.UploadID, input.AllowsDuplicates())

	accepted, err := handler.service.Submit(ctx, command)
	if err != nil {
		return nil, problem(err)
	}

	return &models.ImportAcceptedResponse{CacheControl: "no-store", Body: models.NewImportCommand(accepted)}, nil
}

func (handler *uploadHandler) status(
	ctx context.Context, input *models.ImportStatusRequest,
) (*models.ImportStatusResponse, error) {
	ownerID, err := requestOwner(ctx)
	if err != nil {
		return nil, problem(err)
	}

	command := activities.NewCommand(ownerID, input.UploadID, input.AllowDuplicates)

	result, err := handler.service.Status(ctx, command)
	if err != nil {
		return nil, problem(err)
	}

	return &models.ImportStatusResponse{CacheControl: "no-store", Body: models.NewImportResult(result)}, nil
}

func (handler *uploadHandler) activities(
	ctx context.Context, input *models.ActivitiesRequest,
) (*models.ActivitiesResponse, error) {
	ownerID, err := requestOwner(ctx)
	if err != nil {
		return nil, problem(err)
	}

	page, err := handler.service.List(ctx, ownerID, input.Query())
	if err != nil {
		return nil, problem(err)
	}

	return &models.ActivitiesResponse{CacheControl: "no-store", Body: pagination.MapCursor(page, models.NewActivity)}, nil
}
