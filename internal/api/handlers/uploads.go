package handlers

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/activities"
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
	Status(context.Context, uuid.UUID, uuid.UUID) (activities.Result, error)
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
