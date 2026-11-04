package activity_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/stretchr/testify/require"
)

func TestSourceSportsNormalizeOnceOnLoad(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name   string
		fields activity.TypeFields
		sport  activity.Sport
	}{
		{"FIT MTB", activity.TypeFields{Sport: "cycling", Subsport: "mountain"}, activity.SportMountainBike},
		{"FIT downhill", activity.TypeFields{Sport: "cycling", Subsport: "downhill"}, activity.SportMountainBike},
		{"FIT road", activity.TypeFields{Sport: "cycling", Subsport: "road"}, activity.SportRoadRide},
		{"FIT trainer", activity.TypeFields{Sport: "cycling", Subsport: "indoor_cycling"}, activity.SportIndoorTrainerRide},
		{
			"equipment trainer",
			activity.TypeFields{Sport: "fitness_equipment", Subsport: "indoor_cycling"},
			activity.SportIndoorTrainerRide,
		},
		{"FIT virtual", activity.TypeFields{Sport: "cycling", Subsport: "virtual_activity"}, activity.SportVirtualRide},
		{"FIT electric MTB", activity.TypeFields{Sport: "e_biking", Subsport: "e_bike_mountain"}, activity.SportMountainBike},
		{"GPX MTB", activity.TypeFields{Sport: "mountain_biking"}, activity.SportMountainBike},
		{"GPX road", activity.TypeFields{Sport: "road_cycling"}, activity.SportRoadRide},
		{"GPX trainer", activity.TypeFields{Sport: "indoor_cycling"}, activity.SportIndoorTrainerRide},
		{"TCX Biking", activity.TypeFields{Sport: "Biking"}, activity.SportRide},
		{"TCX Running", activity.TypeFields{Sport: "Running"}, activity.SportRun},
		{"Strava MTB", activity.TypeFields{SportType: "MountainBikeRide", LegacyType: "Ride"}, activity.SportMountainBike},
		{"Strava archive MTB", activity.TypeFields{SportType: "Mountain Bike Ride"}, activity.SportMountainBike},
		{"Strava gravel", activity.TypeFields{SportType: "GravelRide"}, activity.SportGravelRide},
		{"Strava generic ride", activity.TypeFields{SportType: "Ride"}, activity.SportRide},
		{"Strava legacy", activity.TypeFields{LegacyType: "Ride"}, activity.SportRide},
		{"future Strava type", activity.TypeFields{SportType: "FutureSport", LegacyType: "Ride"}, activity.SportUnknown},
		{"unknown GPX", activity.TypeFields{Sport: "1"}, activity.SportUnknown},
		{"title-like value", activity.TypeFields{Sport: "Ride near mountain road"}, activity.SportUnknown},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			recording := activity.Recording{}
			recording.SetType(test.fields)
			require.Equal(t, test.sport, recording.Summary.Sport)
			require.Equal(t, test.fields, recording.TypeFields)
			require.Nil(t, recording.Summary.Context.Outdoor)
		})
	}
}

func TestTrainerVirtualAndAssistanceRemainIndependent(t *testing.T) {
	t.Parallel()

	recording := activity.Recording{}
	recording.SetType(activity.TypeFields{SportType: "VirtualRide", Trainer: new(true)})
	require.Equal(t, activity.SportIndoorTrainerRide, recording.Summary.Sport)
	require.Equal(t, new(true), recording.Summary.Context.Indoor)
	require.Equal(t, new(true), recording.Summary.Context.Virtual)

	recording.SetType(activity.TypeFields{SportType: "EMountainBikeRide", Trainer: new(false)})
	require.Equal(t, activity.SportMountainBike, recording.Summary.Sport)
	require.Equal(t, new(true), recording.Summary.Assisted)
	require.Nil(t, recording.Summary.Context.Indoor)
	require.Nil(t, recording.Summary.Context.Outdoor)

	recording.SetType(activity.TypeFields{Sport: "Ride"})
	require.Nil(t, recording.Summary.Assisted)
}

func TestCyclingRouteSportsUseTheSharedEligibilityPolicy(t *testing.T) {
	t.Parallel()

	expected := []activity.Sport{
		activity.SportRide, activity.SportMountainBike, activity.SportRoadRide, activity.SportGravelRide,
		activity.SportCyclocrossRide, activity.SportBMXRide, activity.SportTrackRide, activity.SportHandcycle,
		activity.SportRecumbentRide, activity.SportVelomobile, activity.SportMixedSurfaceRide,
	}
	require.Equal(t, expected, activity.CyclingRouteSports())

	for _, sport := range expected {
		require.True(t, sport.SupportsCyclingRoute())
	}

	for _, sport := range []activity.Sport{
		activity.SportUnknown, activity.SportIndoorTrainerRide,
		activity.SportVirtualRide, activity.SportRun, activity.SportWalk, activity.SportHike, activity.SportSwim,
	} {
		require.False(t, sport.SupportsCyclingRoute())
	}
}
