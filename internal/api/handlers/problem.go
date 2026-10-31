package handlers

import (
	"net/http"

	"github.com/ericbutera/move/internal/api/problem"
	"github.com/labstack/echo/v5"
)

func Problem(ctx *echo.Context, err error) {
	body := problem.From(err)

	ctx.Response().Header().Set("Cache-Control", "no-store")

	if body.Status == http.StatusUnauthorized {
		ctx.Response().Header().Set("WWW-Authenticate", "Bearer")
	}

	echo.ProblemDetailsHTTPErrorHandler(false)(ctx, &echo.ProblemError{
		Type: body.Type, Status: body.Status, Title: body.Title, Detail: body.Detail,
	})
}
