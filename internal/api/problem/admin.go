package problem

import (
	"errors"
	"net/http"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/labstack/echo/v5"
)

func adminError(err error) error {
	switch {
	case errors.Is(err, models.ErrAdminSegmentSelection):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	case errors.Is(err, models.ErrAdminNotFound):
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	case errors.Is(err, models.ErrAdminSelfAccess), errors.Is(err, models.ErrAdminReceiptState):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	case errors.Is(err, models.ErrAdminReceiptUnavailable):
		return echo.NewHTTPError(http.StatusServiceUnavailable, models.ErrAdminReceiptUnavailable.Error())
	default:
		return nil
	}
}
