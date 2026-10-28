package api

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

func (handler *systemHandler) version(ctx *echo.Context) error {
	return ctx.JSON(http.StatusOK, versionResponse{
		Service: handler.serviceName, Version: handler.applicationVersion,
	})
}
