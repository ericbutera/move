package problem_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/problem"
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
