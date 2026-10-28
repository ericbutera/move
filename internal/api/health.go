package api

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

const healthyStatus = "healthy"

func (*systemHandler) health(ctx *echo.Context) error {
	return ctx.JSON(http.StatusOK, statusResponse{Status: healthyStatus})
}
