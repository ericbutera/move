package api

import (
	"context"
	"net/http"

	"github.com/labstack/echo/v5"
)

const (
	readyStatus                = "ready"
	databaseUnavailableMessage = "database unavailable"
)

func (handler *systemHandler) ready(ctx *echo.Context) error {
	if err := readinessError(ctx.Request(), handler.readiness); err != nil {
		return err
	}

	return ctx.JSON(http.StatusOK, statusResponse{Status: readyStatus})
}

func readinessError(request *http.Request, readiness func(context.Context) error) error {
	if readiness == nil || readiness(request.Context()) != nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, databaseUnavailableMessage)
	}

	return nil
}
