package problem

import (
	"errors"
	"net/http"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/labstack/echo/v5"
)

func workflowError(err error) error {
	switch {
	case errors.Is(err, models.ErrWorkflowFilter):
		return echo.NewHTTPError(http.StatusBadRequest, models.ErrWorkflowFilter.Error())
	case errors.Is(err, models.ErrWorkflowNotFound):
		return echo.NewHTTPError(http.StatusNotFound, models.ErrWorkflowNotFound.Error())
	case errors.Is(err, models.ErrWorkflowUnavailable):
		return echo.NewHTTPError(http.StatusServiceUnavailable, models.ErrWorkflowUnavailable.Error())
	default:
		return nil
	}
}
