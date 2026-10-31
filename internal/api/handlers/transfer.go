package handlers

import (
	"net/http"

	"github.com/ericbutera/move/internal/api/identity"
	"github.com/labstack/echo/v5"
)

func (handler *Uploads) Transfer(ctx *echo.Context, owner identity.Principal) error {
	ctx.Response().Header().Set("Cache-Control", "no-store")

	if handler.service == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "imports are unavailable")
	}

	handler.service.Handler(owner.ID).ServeHTTP(ctx.Response(), ctx.Request())

	return nil
}
