package recording_test

import (
	"bytes"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/recording/fit"
	"github.com/ericbutera/move/internal/testutil/fitfixtures"
	"github.com/muktihari/fit/profile/basetype"
	"github.com/muktihari/fit/profile/filedef"
	"github.com/stretchr/testify/require"
)

func decodeSessions(t *testing.T, file *filedef.Activity, first bool) activity.Recording {
	t.Helper()
	value, err := fit.Decode(t.Context(), bytes.NewReader(fitfixtures.EncodeSessions(t, file, first)), source())
	require.NoError(t, err)

	return value
}

func TestFITSessionOrderingKeepsEveryRowAndFencesBoundaries(t *testing.T) {
	t.Parallel()

	file := fitfixtures.Sessions()
	first := decodeSessions(t, file, true)
	require.Equal(t, first, decodeSessions(t, file, false))
	require.Equal(t, [][6]int{{0, 3, 0, 1, 0, 1}, {3, 4, 1, 1, 1, 2}}, sessionOwnership(first))
	require.NoError(t, recording.ValidateSessions(first))
	require.True(t, first.Samples[3].Break)
	require.True(t, first.Sessions[1].BoundsConflict)
	require.Equal(t, activity.SportMultisport, first.Summary.Sport)
}

func TestFITParentSummaryUsesAllSessionsAndRetainsNativeLegs(t *testing.T) {
	t.Parallel()
	value := decodeSessions(t, fitfixtures.Sessions(), true)
	m := value.Summary.Metrics
	require.Equal(t, []*float64{new(500.0), new(120.5), new(105.0), new(80.0), new(30.0), new(125520.0)},
		[]*float64{m.Distance, m.Elapsed, m.Timer, m.Ascent, m.Descent, m.Energy})
	require.InDelta(t, (140.0*50+160.0*55)/105, *m.AverageHeartRate, 1e-9)
	require.Equal(t, new(200.0), value.Sessions[0].Metrics.Distance)
	require.Equal(t, "recorded-sessions", m.Provenance["distance"])
	require.Equal(t, "recorded-activity", m.Provenance["timer"])
}

func TestFITMissingLegTotalDoesNotBecomeAPartialParentTotal(t *testing.T) {
	t.Parallel()

	file := fitfixtures.Sessions()
	file.Sessions[1].TotalCalories = basetype.Uint16Invalid
	value := decodeSessions(t, file, true)
	require.Nil(t, value.Summary.Metrics.Energy)
	require.Equal(t, new(41840.0), value.Sessions[0].Metrics.Energy)
	require.Nil(t, value.Sessions[1].Metrics.Energy)
}

func TestFITMultisessionRejectsUnrepresentableOwnership(t *testing.T) {
	t.Parallel()

	cases := map[string]func(*filedef.Activity){
		"count mismatch":        func(f *filedef.Activity) { f.Activity.NumSessions = 3 },
		"missing interval":      func(f *filedef.Activity) { f.Sessions[1].TotalElapsedTime = basetype.Uint32Invalid },
		"reversed declarations": func(f *filedef.Activity) { f.Sessions[0], f.Sessions[1] = f.Sessions[1], f.Sessions[0] },
		"reversed ownership":    func(f *filedef.Activity) { f.Records[0], f.Records[6] = f.Records[6], f.Records[0] },
		"overlapping laps":      func(f *filedef.Activity) { f.Sessions[1].FirstLapIndex = 0 },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			file := fitfixtures.Sessions()
			mutate(file)
			_, err := fit.Decode(t.Context(), bytes.NewReader(fitfixtures.EncodeSessions(t, file, true)), source())
			require.ErrorIs(t, err, activity.ErrInvalidRecording)
		})
	}
}

func sessionOwnership(value activity.Recording) [][6]int {
	result := make([][6]int, 0, len(value.Sessions))
	for _, s := range value.Sessions {
		result = append(result, [6]int{s.FirstSample, s.SampleCount, s.FirstLap, s.LapCount, s.FirstEvent, s.EventCount})
	}

	return result
}
