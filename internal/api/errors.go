package api

import (
	"errors"
	"net/http"

	"github.com/ericbutera/move/internal/auth"
	"github.com/ericbutera/move/internal/importer"
	"github.com/ericbutera/move/internal/uploads"
	"github.com/labstack/echo/v5"
)

func asHTTPError(err error) error {
	switch {
	case errors.Is(err, importer.ErrNotFound):
		err = echo.NewHTTPError(http.StatusNotFound, err.Error())
	case errors.Is(err, uploads.ErrIncomplete):
		err = echo.NewHTTPError(http.StatusConflict, err.Error())
	case errors.Is(err, auth.ErrUnauthenticated):
		err = echo.NewHTTPError(http.StatusUnauthorized, auth.ErrUnauthenticated.Error())
	case errors.Is(err, auth.ErrAccessDenied):
		err = echo.NewHTTPError(http.StatusForbidden, auth.ErrAccessDenied.Error())
	}

	return err
}

func mapHTTPError(ctx *echo.Context, err error) {
	echo.DefaultHTTPErrorHandler(false)(ctx, asHTTPError(err))
}
