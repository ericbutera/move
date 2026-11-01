package handlers

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/api/identity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
	"github.com/ericbutera/move/internal/pagination"
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

type UploadService interface {
	History(context.Context, uuid.UUID, pagination.Params) (pagination.Page[activities.ActivityImport], error)
	Details(context.Context, uuid.UUID, uuid.UUID) (activities.ActivityImport, error)
	UploadActivity(context.Context, uuid.UUID, string, []byte) (activities.Command, error)
	Submit(context.Context, uuid.UUID, uuid.UUID) (activities.Command, error)
}

type Uploads struct {
	service UploadService
	api     huma.API
}

func NewUploads(service UploadService, contract huma.API) *Uploads {
	handler := &Uploads{service: service, api: contract}

	return handler
}

func (handler *Uploads) RequireAvailable(ctx huma.Context, next func(huma.Context)) {
	if handler.service == nil {
		problem.Write(handler.api, ctx, echo.NewHTTPError(http.StatusServiceUnavailable, "imports are unavailable"))

		return
	}

	next(ctx)
}

func (handler *Uploads) Submit(
	ctx context.Context, user identity.Principal, input *models.SubmitImportRequest,
) (*models.ImportAcceptedResponse, error) {
	accepted, err := handler.service.Submit(ctx, user.ID, input.Body.ActivityFileID)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.ImportAcceptedResponse{CacheControl: "no-store", Body: models.NewImportCommand(accepted)}, nil
}

func (handler *Uploads) Activity(
	ctx context.Context, user identity.Principal, input *models.ActivityUploadRequest,
) (*models.ImportAcceptedResponse, error) {
	command, err := handler.service.UploadActivity(ctx, user.ID, input.Filename, input.RawBody)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.ImportAcceptedResponse{CacheControl: "no-store", Body: models.NewImportCommand(command)}, nil
}

func (handler *Uploads) History(
	ctx context.Context, user identity.Principal, input *models.ImportHistoryRequest,
) (*models.ImportHistoryResponse, error) {
	page, err := handler.service.History(ctx, user.ID, input.Params())
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.ImportHistoryResponse{
		CacheControl: "no-store", Body: pagination.Map(page, models.NewActivityImport),
	}, nil
}

func (handler *Uploads) Details(
	ctx context.Context, user identity.Principal, input *models.ImportDetailsRequest,
) (*models.ImportDetailsResponse, error) {
	detail, err := handler.service.Details(ctx, user.ID, input.ImportID)
	if err != nil {
		return nil, problem.From(err)
	}

	return &models.ImportDetailsResponse{CacheControl: "no-store", Body: models.NewActivityImport(detail)}, nil
}
