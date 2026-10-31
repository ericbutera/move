package handlers

import (
	"context"

	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
	"github.com/ericbutera/move/internal/pagination"
)

func (handler *Uploads) History(
	ctx context.Context, user identity.Principal, input *models.UploadHistoryRequest,
) (*models.UploadHistoryResponse, error) {
	page, err := handler.service.History(ctx, user.ID, input.Params())
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.UploadHistoryResponse{CacheControl: "no-store", Body: pagination.Map(page, models.NewUpload)}, nil
}

func (handler *Uploads) Details(
	ctx context.Context, user identity.Principal, input *models.UploadDetailsRequest,
) (*models.UploadDetailsResponse, error) {
	detail, err := handler.service.Details(ctx, user.ID, input.UploadID)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.UploadDetailsResponse{CacheControl: "no-store", Body: models.NewUpload(detail)}, nil
}
