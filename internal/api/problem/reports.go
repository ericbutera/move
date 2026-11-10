package problem

import (
	"errors"
	"net/http"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/reports"
	"github.com/labstack/echo/v5"
)

func reportError(err error) error {
	switch {
	case errors.Is(err, models.ErrReportFilter), errors.Is(err, reports.ErrLimit), errors.Is(err, reports.ErrBuckets):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	case errors.Is(err, reports.ErrUnavailable):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	default:
		return nil
	}
}
