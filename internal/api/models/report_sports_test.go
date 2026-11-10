package models_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/stretchr/testify/require"
)

func TestSelectedSportsIntersectsCyclingAndPreservesDistinctTypes(t *testing.T) {
	t.Parallel()

	result := (models.ReportRequest{Report: "cycling-activities", Sports: []string{"run", "mountain_bike", "ride", "virtual_ride"}}).SelectedSports()
	require.Equal(t, []activity.Sport{activity.SportMountainBike, activity.SportRide, activity.SportVirtualRide}, result)
	require.Empty(t, (models.ReportRequest{Report: "cycling-activities", Sports: []string{"run"}}).SelectedSports())
	require.Contains(t, (models.ReportRequest{}).SelectedSports(), activity.SportRun)
}
