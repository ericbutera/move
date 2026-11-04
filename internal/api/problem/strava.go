package problem

import (
	"errors"
	"net/http"

	"github.com/ericbutera/move/internal/integrations/strava/account"
	"github.com/labstack/echo/v5"
)

func stravaError(err error) error {
	switch {
	case errors.Is(err, account.ErrUnavailable), errors.Is(err, account.ErrIntegration):
		return echo.NewHTTPError(http.StatusServiceUnavailable, err.Error())
	case errors.Is(err, account.ErrAuthorization):
		return echo.NewHTTPError(http.StatusForbidden, err.Error())
	case errors.Is(err, account.ErrConnected):
		return echo.NewHTTPError(http.StatusConflict, err.Error())

	default:
		return nil
	}
}
