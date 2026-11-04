package models_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/stretchr/testify/require"
)

func TestFitnessRangeDefaultsAndRejectsUnboundedOrFutureReads(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.November, 3, 12, 0, 0, 0, time.UTC)
	start, end, err := (models.FitnessRequest{}).Bounds(now)
	require.NoError(t, err)
	require.Equal(t, "2026-05-03", start.Format(time.DateOnly))
	require.Equal(t, "2026-11-03", end.Format(time.DateOnly))

	for _, request := range []models.FitnessRequest{
		{StartDate: "invalid"}, {StartDate: "2026-11-04"}, {StartDate: "2000-01-01"}, {EndDate: "2026-11-04"},
	} {
		_, _, err := request.Bounds(now)
		require.ErrorIs(t, err, models.ErrFitnessRange)
	}
}
