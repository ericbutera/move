package activity_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/stretchr/testify/require"
)

func TestClimbPopulationIncludesPhysicalLandTravel(t *testing.T) {
	t.Parallel()

	for _, sport := range []activity.Sport{
		activity.SportMountainBike, activity.SportRun, activity.SportWalk, activity.SportHike,
	} {
		require.True(t, sport.SupportsClimbs())
	}

	for _, sport := range []activity.Sport{
		activity.SportIndoorTrainerRide, activity.SportVirtualRide, activity.SportSwim, activity.SportUnknown,
	} {
		require.False(t, sport.SupportsClimbs())
	}
}
