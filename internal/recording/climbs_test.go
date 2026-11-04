package recording_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/stretchr/testify/require"
)

func TestClimbsRetainFullValleySummitWindowsAndSeparateAscentFromGain(t *testing.T) {
	t.Parallel()

	samples := climbSamples(0, 10, 8, 20, 15, 25, 35, 40)
	result := detectedClimbs(t, samples)
	require.True(t, result.Available)
	require.Len(t, result.Climbs, 2)
	require.InDelta(t, 6.6666666667, result.Climbs[0].AverageGradePercent, 1e-9)
	require.InDelta(t, 8.3333333333, result.Climbs[1].AverageGradePercent, 1e-9)
	require.Equal(t, []activity.Climb{
		{
			Sequence: 1, FirstSample: 0, LastSample: 3, StartDistanceM: 0, EndDistanceM: 300,
			DistanceM: 300, DurationSeconds: 90, AscentM: 22, GainM: 20,
			AverageGradePercent: result.Climbs[0].AverageGradePercent,
		},
		{
			Sequence: 2, FirstSample: 4, LastSample: 7, StartDistanceM: 400, EndDistanceM: 700,
			DistanceM: 300, DurationSeconds: 90, AscentM: 25, GainM: 25,
			AverageGradePercent: result.Climbs[1].AverageGradePercent,
		},
	}, result.Climbs)
}

func TestClimbMinimumsIncludeExactBoundaries(t *testing.T) {
	t.Parallel()

	for name, change := range map[string]func([]activity.Sample){
		"too little gain": func(s []activity.Sample) { s[3].Elevation = new(19.99) },
		"too short":       func(s []activity.Sample) { s[3].Distance = new(299.99) },
		"too brief":       func(s []activity.Sample) { s[3].Time = new(s[0].Time.Add(89 * time.Second)) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			samples := climbSamples(0, 5, 10, 20)
			change(samples)
			result := detectedClimbs(t, samples)
			require.True(t, result.Available)
			require.Empty(t, result.Climbs)
		})
	}
}

func TestClimbsDoNotBridgeMissingHeightsBreaksOrProgressGaps(t *testing.T) {
	t.Parallel()

	for name, change := range map[string]func([]activity.Sample){
		"height":        func(s []activity.Sample) { s[2].Elevation = nil },
		"time":          func(s []activity.Sample) { s[2].Time = nil },
		"source break":  func(s []activity.Sample) { s[2].Break = true },
		"counter reset": func(s []activity.Sample) { s[2].Distance = new(0.0) },
		"long gap":      func(s []activity.Sample) { s[2].Time = new(s[1].Time.Add(120 * time.Second)) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			samples := climbSamples(0, 5, 10, 20)
			change(samples)
			require.Empty(t, detectedClimbs(t, samples).Climbs)
		})
	}
}

func TestClimbsKeepSameInstantSensorsAndRejectAnEstimatedWindow(t *testing.T) {
	t.Parallel()

	samples := make([]activity.Sample, 0, 8)

	for _, point := range climbSamples(0, 5, 10, 20) {
		sensor := activity.Sample{Time: point.Time, Elevation: point.Elevation}
		point.Elevation = nil
		samples = append(samples, point, sensor)
	}

	result := detectedClimbs(t, samples)
	require.Len(t, result.Climbs, 1)
	require.Equal(t, [2]int{0, 7}, [2]int{result.Climbs[0].FirstSample, result.Climbs[0].LastSample})

	decisions := recording.ProjectSamples(samples)
	decisions[5].ProgressStatus = "estimated"
	result, err := recording.DetectClimbs(samples, decisions)
	require.NoError(t, err)
	require.Empty(t, result.Climbs)
}

func TestClimbAvailabilityDistinguishesFlatFromMissingInput(t *testing.T) {
	t.Parallel()

	require.True(t, detectedClimbs(t, climbSamples(0, 0, 0, 0)).Available)
	require.False(t, detectedClimbs(t, nil).Available)

	samples := climbSamples(0, 10)
	samples[1].Elevation = nil
	require.False(t, detectedClimbs(t, samples).Available)
	_, err := recording.DetectClimbs(samples, nil)
	require.ErrorIs(t, err, activity.ErrIncompleteRecording)
}

func detectedClimbs(t *testing.T, samples []activity.Sample) recording.ClimbResult {
	t.Helper()

	result, err := recording.DetectClimbs(samples, recording.ProjectSamples(samples))
	require.NoError(t, err)

	return result
}

// A counter-only fixture keeps timing, distance and height evidence independently controllable.
func climbSamples(heights ...float64) []activity.Sample {
	samples := make([]activity.Sample, len(heights))
	for index, height := range heights {
		samples[index] = activity.Sample{
			Time:     new(time.Unix(0, 0).Add(time.Duration(index) * 30 * time.Second)),
			Distance: new(float64(index) * 100), Elevation: new(height),
		}
	}

	return samples
}
