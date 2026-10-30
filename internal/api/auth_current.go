package api

import (
	"net/http"

	"github.com/ericbutera/move/internal/api/extractors"
	"github.com/labstack/echo/v5"
)

func (handler *authHandler) current(ctx *echo.Context) error {
	identity, err := extractors.Identity(ctx)
	if err != nil {
		return err
	}

	user, err := handler.service.CurrentUser(ctx.Request().Context(), identity)
	if err != nil {
		return err
	}

	ctx.Response().Header().Set("Cache-Control", "no-store")

	return ctx.JSON(http.StatusOK, user.ToPointer())
}

func (handler *authHandler) synchronize(ctx *echo.Context) error {
	identity, err := extractors.Identity(ctx)
	if err != nil {
		return err
	}

	user, err := handler.service.Synchronize(ctx.Request().Context(), identity)
	if err != nil {
		return err
	}

	ctx.Response().Header().Set("Cache-Control", "no-store")

	return ctx.JSON(http.StatusOK, user)
}
