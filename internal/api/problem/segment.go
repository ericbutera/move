package problem

import (
	"errors"
	"net/http"

	"github.com/ericbutera/move/internal/segment"
	"github.com/labstack/echo/v5"
)

func segmentError(err error) error {
	switch {
	case errors.Is(err, segment.ErrImmutable):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	case errors.Is(err, segment.ErrMutationInProgress):
		return echo.NewHTTPError(http.StatusConflict, segment.ErrMutationInProgress.Error())
	case errors.Is(err, segment.ErrBuilderChanged):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	case errors.Is(err, segment.ErrBuilderSize):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	case errors.Is(err, segment.ErrNotFound):
		return echo.NewHTTPError(http.StatusNotFound, segment.ErrNotFound.Error())
	case errors.Is(err, segment.ErrInvalid), errors.Is(err, segment.ErrInvalidEdit):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	default:
		return nil
	}
}
