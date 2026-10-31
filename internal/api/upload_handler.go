package api

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/ericbutera/move/internal/activities"
	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/pagination"
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

type UploadService interface {
	Handler(uuid.UUID) http.Handler
	Submit(context.Context, activities.Command) (activities.Command, error)
	Status(context.Context, activities.Command) (activities.Result, error)
	List(context.Context, uuid.UUID, activities.ActivityQuery) (pagination.CursorPage[activities.Activity], error)
}

type uploadHandler struct {
	service        UploadService
	authentication *auth.Service
	api            huma.API
}

func (handler *uploadHandler) upload(ctx *echo.Context) error {
	identity, ok := ctx.Get(identityEchoKey).(auth.Identity)
	if !ok {
		return auth.ErrUnauthenticated
	}

	ownerID, err := resolveOwner(ctx.Request().Context(), handler.authentication, identity)
	if err != nil {
		return err
	}

	ctx.Response().Header().Set("Cache-Control", "no-store")

	if handler.service == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "imports are unavailable")
	}

	handler.service.Handler(ownerID).ServeHTTP(ctx.Response(), ctx.Request())

	return nil
}
