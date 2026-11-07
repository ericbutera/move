package problem

import (
	"errors"
	"net/http"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/labstack/echo/v5"
)

func adminError(err error) error {
	switch {
	case errors.Is(err, models.ErrAdminNotFound):
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	case errors.Is(err, models.ErrAdminSelfAccess):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	default:
		return nil
	}
}
