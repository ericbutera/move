package problem

import (
	"errors"
	"net/http"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/labstack/echo/v5"
)

func activityError(err error) error {
	switch {
	case errors.Is(err, activity.ErrHeartRateProfile):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	case errors.Is(err, activity.ErrMutationInProgress):
		return echo.NewHTTPError(http.StatusConflict, activity.ErrMutationInProgress.Error())
	case errors.Is(err, activity.ErrNotFound):
		return echo.NewHTTPError(http.StatusNotFound, activity.ErrNotFound.Error())
	case errors.Is(err, activity.ErrInvalidSport):
		return echo.NewHTTPError(http.StatusBadRequest, activity.ErrInvalidSport.Error())
	case errors.Is(err, models.ErrInvalidActivityEdit):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	default:
		return nil
	}
}
