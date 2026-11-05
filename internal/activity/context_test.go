package activity_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/stretchr/testify/require"
)

func TestContextKeepsPositiveEvidenceAndUnknownConditions(t *testing.T) {
	t.Parallel()

	context := activity.Context{Virtual: new(true)}
	context.Merge(activity.Context{Indoor: new(true), Virtual: new(false)})
	require.Equal(t, activity.Context{Indoor: new(true), Virtual: new(true)}, context)
	context.Merge(activity.Context{})
	require.Nil(t, context.Outdoor)
	require.Equal(t, activity.SportIndoorTrainerRide, activity.SportRide.InContext(context))
}

func TestVirtualContextKeepsNonCyclingAndExplicitSportIdentity(t *testing.T) {
	t.Parallel()

	context := activity.Context{Virtual: new(true)}
	require.Equal(t, activity.SportVirtualRide, activity.SportRide.InContext(context))

	for _, sport := range []activity.Sport{activity.SportRun, activity.SportMultisport, activity.SportMountainBike} {
		require.Equal(t, sport, sport.InContext(context))
	}
}
