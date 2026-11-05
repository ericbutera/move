package recording_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/testutil/fitfixtures"
	"github.com/stretchr/testify/require"
)

func TestMixedSessionsSelectOnlyPhysicalCyclingSamples(t *testing.T) {
	t.Parallel()
	value := decodeSessions(t, fitfixtures.Sessions(), true)
	require.Equal(t, []bool{true, true, true, false, false, false, false},
		recording.SupportedSamples(value, value.Summary.Sport, activity.Sport.SupportsCyclingRoute))
	value.Sessions[0].Context.Virtual = new(true)
	require.Equal(t, make([]bool, 7),
		recording.SupportedSamples(value, value.Summary.Sport, activity.Sport.SupportsCyclingRoute))
}

func TestExplicitParentSportEditAppliesToEveryLeg(t *testing.T) {
	t.Parallel()
	value := decodeSessions(t, fitfixtures.Sessions(), true)
	require.Equal(t, make([]bool, 7),
		recording.SupportedSamples(value, activity.SportRun, activity.Sport.SupportsCyclingRoute))
	require.Equal(t, []bool{true, true, true, true, true, true, true},
		recording.SupportedSamples(value, activity.SportRide, activity.Sport.SupportsCyclingRoute))
}

func TestClimbSelectionDoesNotAlterTheSavedDecisions(t *testing.T) {
	t.Parallel()
	value := decodeSessions(t, fitfixtures.Sessions(), true)
	value.Sessions[1].Context.Virtual = new(true)
	decisions := recording.ProjectSamples(value.Samples)
	original := append([]recording.SampleDecision(nil), decisions...)
	selected := recording.SupportedClimbDecisions(value, value.Summary.Sport, decisions)
	require.NotNil(t, selected[2].Progress)
	require.Nil(t, selected[4].Progress)
	require.Equal(t, original, decisions)
}
