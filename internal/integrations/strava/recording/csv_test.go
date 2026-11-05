package recording_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	stravarecording "github.com/ericbutera/move/internal/integrations/strava/recording"
	fixtures "github.com/ericbutera/move/internal/testutil/archivefixtures"
	"github.com/stretchr/testify/require"
)

func summaryCSV(t *testing.T) activity.Recording {
	t.Helper()

	value, err := stravarecording.DecodeCSV(bytes.NewReader(fixtures.StravaSummaryCSV()), activity.Import{})
	require.NoError(t, err)

	return value
}

func TestCSVSummaryPreservesNativeSIAndMissingValues(t *testing.T) {
	t.Parallel()
	metrics := summaryCSV(t).Summary.Metrics
	require.Equal(t, new(2400.0), metrics.Distance)
	require.Equal(t, new(120.5), metrics.Elapsed)
	require.Equal(t, new(100.0), metrics.Moving)
	require.Equal(t, new(90.0), metrics.Timer)
	require.Equal(t, new(0.0), metrics.Ascent)
	require.Equal(t, new(24.0), metrics.AverageSpeed)
	require.Equal(t, new(41840.0), metrics.Energy)
	require.Nil(t, metrics.MaxHeartRate)

	for _, provenance := range metrics.Provenance {
		require.Equal(t, "strava/archive", provenance)
	}
}

func TestCSVSummaryHasUTCBoundsWithoutInventedObservations(t *testing.T) {
	t.Parallel()
	value := summaryCSV(t)
	started := time.Date(2026, time.January, 5, 20, 30, 0, 0, time.UTC)
	require.Equal(t, &started, value.Summary.StartedAt)
	require.Equal(t, new(started.Add(120500*time.Millisecond)), value.Summary.EndedAt)
	require.Equal(t, "Summary\nride", value.Summary.Title)
	require.Equal(t, new(true), value.Summary.Context.Virtual)
	require.Empty(t, value.Samples)
	require.Empty(t, value.Laps)
	require.Empty(t, value.Events)
	require.Nil(t, value.Summary.UTCOffsetSeconds)
	require.Nil(t, value.Summary.Timezone)
}

func TestCSVSummaryRejectsAmbiguousOrMalformedSources(t *testing.T) {
	t.Parallel()

	original := string(fixtures.StravaSummaryCSV())

	cases := map[string]string{
		"multiple rows":           original + strings.SplitN(original, "\r\n", 2)[1],
		"original relation":       strings.Replace(original, "999,,", "999,activities/a.fit,", 1),
		"date":                    strings.Replace(original, "Jan 5, 2026", "invalid", 1),
		"duplicate field":         strings.Replace(original, "Max Heart Rate", "Distance", 1),
		"missing identity":        strings.Replace(original, "123,", ",", 1),
		"unknown date convention": strings.Replace(original, "Jan 5, 2026, 8:30:00 PM", "2026-01-05 20:30:00", 1),
		"negative":                strings.Replace(original, ",2400,", ",-1,", 1),
		"nonfinite":               strings.Replace(original, ",2400,", ",NaN,", 1),
		"duration range":          strings.Replace(original, ",120.5,", ",99999999999999,", 1),
	}
	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := stravarecording.DecodeCSV(strings.NewReader(data), activity.Import{})
			require.ErrorIs(t, err, activity.ErrInvalidRecording)
		})
	}
}

func TestCSVSummaryDoesNotUseMovingTimeForMissingElapsed(t *testing.T) {
	t.Parallel()

	data := strings.Replace(string(fixtures.StravaSummaryCSV()), ",120.5,", ",,", 1)
	value, err := stravarecording.DecodeCSV(strings.NewReader(data), activity.Import{})
	require.NoError(t, err)
	require.Nil(t, value.Summary.EndedAt)
	require.Nil(t, value.Summary.Metrics.Elapsed)
	require.Equal(t, new(100.0), value.Summary.Metrics.Moving)
}
