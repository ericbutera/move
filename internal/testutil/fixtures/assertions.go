package fixtures

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/stretchr/testify/require"
)

// AssertRecording checks full sample order/fidelity, boundaries, sensor missingness and summary facts.
func AssertRecording(t *testing.T, fixture Fixture, recording activity.Recording) {
	t.Helper()

	require.Equal(t, filepath.Ext(fixture.File)[1:], recording.TypeFields.Vocabulary)
	require.Len(t, recording.Samples, fixture.Samples)
	require.Len(t, recording.Laps, fixture.Laps)
	require.Len(t, recording.Events, fixture.Events)
	require.Equal(t, fixture.First, withoutBreak(recording.Samples[0]))
	require.Equal(t, fixture.Last, withoutBreak(recording.Samples[len(recording.Samples)-1]))

	hash := sha256.New()

	encoder := json.NewEncoder(hash)

	for _, sample := range recording.Samples {
		require.NoError(t, encoder.Encode(withoutBreak(sample)))
	}

	require.Equal(t, fixture.SamplesSHA256, hex.EncodeToString(hash.Sum(nil)), "ordered sample values changed")

	require.Equal(t, counts{
		time: fixture.Timed, gps: fixture.GPS, heartRate: fixture.HeartRate,
		cadence: fixture.Cadence, power: fixture.Power,
	}, sampleCounts(recording.Samples))
	require.True(t, recording.Samples[0].Break)

	if fixture.NativeTimestamp != nil {
		require.NotNil(t, recording.Timing)
		require.Equal(t, fixture.NativeTimestamp, recording.Timing.NativeTimestamp)
	}

	AssertSummary(t, fixture, recording.Summary)
}

// AssertSummary compares recorded facts and the explicit filename/time fallback policy.
func AssertSummary(t *testing.T, fixture Fixture, summary activity.Summary) {
	t.Helper()

	require.Equal(t, fixture.Title, summary.Title)
	require.Equal(t, fixture.Sport, summary.Sport)
	require.Equal(t, fixture.StartedAt, summary.StartedAt)
	require.Equal(t, fixture.EndedAt, summary.EndedAt)
	require.Equal(t, fixture.Offset, summary.UTCOffsetSeconds)
	assertNumber(t, fixture.Timer, summary.Metrics.Timer)
	assertNumber(t, fixture.Moving, summary.Metrics.Moving)

	if filepath.Ext(fixture.File) == ".fit" {
		assertRecordedMetrics(t, fixture, summary.Metrics)

		return
	}

	if filepath.Ext(fixture.File) == ".tcx" {
		assertNumber(t, fixture.Distance, summary.Metrics.Distance)
		require.Equal(t, "recorded-laps", summary.Metrics.Provenance["distance"])
	}

	require.NotNil(t, summary.Metrics.Distance)
	require.Positive(t, *summary.Metrics.Distance)

	if fixture.StartedAt == nil {
		require.Nil(t, summary.Metrics.Elapsed, "document creation time is not effort timing")

		return
	}

	require.NotNil(t, summary.Metrics.Elapsed)
	require.InDelta(t, fixture.EndedAt.Sub(*fixture.StartedAt).Seconds(), *summary.Metrics.Elapsed, 0.000001)
}

func assertRecordedMetrics(t *testing.T, fixture Fixture, metrics activity.Metrics) {
	t.Helper()

	assertNumber(t, fixture.Distance, metrics.Distance)
	assertNumber(t, fixture.Elapsed, metrics.Elapsed)
	assertNumber(t, fixture.Ascent, metrics.Ascent)
	assertNumber(t, fixture.Descent, metrics.Descent)
	require.Equal(t, "recorded-session", metrics.Provenance["distance"])
}

func assertNumber(t *testing.T, expected, actual *float64) {
	t.Helper()

	if expected == nil {
		require.Nil(t, actual)

		return
	}

	require.NotNil(t, actual)
	require.InDelta(t, *expected, *actual, 0.000001)
}

func withoutBreak(sample activity.Sample) activity.Sample {
	sample.Break = false

	return sample
}

type counts struct{ time, gps, heartRate, cadence, power int }

func sampleCounts(samples []activity.Sample) counts {
	result := counts{}

	for _, sample := range samples {
		if sample.Time != nil {
			result.time++
		}

		if sample.Latitude != nil && sample.Longitude != nil {
			result.gps++
		}

		if sample.HeartRate != nil {
			result.heartRate++
		}

		if sample.Cadence != nil {
			result.cadence++
		}

		if sample.Power != nil {
			result.power++
		}
	}

	return result
}
