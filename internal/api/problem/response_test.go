package problem_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/require"
)

func TestCanceledReadsAreNotReportedAsServerFailures(t *testing.T) {
	t.Parallel()

	result := problem.From(fmt.Errorf("read map: %w", context.Canceled))
	require.Equal(t, 499, result.Status)
	require.Equal(t, "Request canceled", result.Title)
	require.Empty(t, result.Errors)
}

func TestOversizedFitnessHistoryExplainsHowToNarrowTheRequest(t *testing.T) {
	t.Parallel()

	result := problem.From(models.ErrFitnessHistoryLimit)
	require.Equal(t, http.StatusBadRequest, result.Status)
	require.Equal(t, models.ErrFitnessHistoryLimit.Error(), result.Detail)
}

func TestNativeRoutingErrorsKeepTheirClientStatus(t *testing.T) {
	t.Parallel()

	for _, failure := range []struct {
		err    error
		status int
	}{
		{echo.ErrNotFound, http.StatusNotFound},
		{echo.ErrMethodNotAllowed, http.StatusMethodNotAllowed},
		{fmt.Errorf("routing: %w", *echo.ErrNotFound), http.StatusNotFound},
	} {
		result := problem.From(failure.err)
		require.Equal(t, failure.status, result.Status)
		require.Equal(t, http.StatusText(failure.status), result.Detail)
		require.Empty(t, result.Errors)
	}
}
