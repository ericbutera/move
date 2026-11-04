package recording_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/stretchr/testify/require"
)

func TestElevationWindowsUseNetGradeAndCumulativeAscent(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name    string
		heights []float64
		want    recording.ElevationTotals
		grade   float64
	}{
		{"uphill", []float64{0, 10, 5, 15}, recording.ElevationTotals{AscentM: 20, DescentM: 5, Complete: true}, 7.5},
		{"downhill", []float64{15, 5, 10, 0}, recording.ElevationTotals{AscentM: 5, DescentM: 20, Complete: true}, -7.5},
		{"flat is measured zero", []float64{0, 0, 0, 0}, recording.ElevationTotals{Complete: true}, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			samples := elevationSamples(test.heights...)
			result, err := recording.ElevationWindow(samples, recording.ProjectSamples(samples), [2]int{0, 3})
			require.NoError(t, err)
			require.Equal(t, test.want, result)
			require.Equal(t, new(test.grade), result.AverageGradePercent(200))
			require.Nil(t, result.AverageGradePercent(0))
		})
	}
}

func TestElevationWindowIncludesEndpointFramesAndExcludesIncomingEdge(t *testing.T) {
	t.Parallel()

	points := elevationSamples(-100, 0, 10, 5)

	samples := []activity.Sample{points[0]}
	for index, point := range points[1:] {
		sensor := activity.Sample{Time: point.Time, Elevation: point.Elevation}
		point.Elevation = nil

		if index == 0 {
			samples = append(samples, sensor, point)
		} else {
			samples = append(samples, point, sensor)
		}
	}

	result, err := recording.ElevationWindow(samples, recording.ProjectSamples(samples), [2]int{2, 5})
	require.NoError(t, err)
	require.Equal(t, recording.ElevationTotals{AscentM: 10, DescentM: 5, Complete: true}, result)
}

func TestElevationWindowRequiresEverySavedHeightEdge(t *testing.T) {
	t.Parallel()

	for name, change := range map[string]func([]activity.Sample, []recording.SampleDecision){
		"missing start":      func(s []activity.Sample, _ []recording.SampleDecision) { s[0].Elevation = nil },
		"missing interior":   func(s []activity.Sample, _ []recording.SampleDecision) { s[1].Elevation = nil },
		"missing finish":     func(s []activity.Sample, _ []recording.SampleDecision) { s[2].Elevation = nil },
		"removed edge":       func(_ []activity.Sample, d []recording.SampleDecision) { d[2].ElevationPrevious = nil },
		"gap":                func(_ []activity.Sample, d []recording.SampleDecision) { d[2].MetricsContinuous = false },
		"edge skips a frame": func(_ []activity.Sample, d []recording.SampleDecision) { d[2].ElevationPrevious = new(0) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			samples := elevationSamples(0, 10, 20)
			decisions := recording.ProjectSamples(samples)
			change(samples, decisions)

			result, err := recording.ElevationWindow(samples, decisions, [2]int{0, 2})
			require.NoError(t, err)
			require.False(t, result.Complete)
			require.Nil(t, result.AverageGradePercent(200))
		})
	}
}

func TestElevationWindowRejectsInvalidSourceBounds(t *testing.T) {
	t.Parallel()

	samples := elevationSamples(0, 10)
	for _, bounds := range [][2]int{{-1, 1}, {1, 0}, {0, 2}} {
		_, err := recording.ElevationWindow(samples, recording.ProjectSamples(samples), bounds)
		require.ErrorIs(t, err, activity.ErrIncompleteRecording)
	}

	_, err := recording.ElevationWindow(samples, nil, [2]int{0, 1})
	require.ErrorIs(t, err, activity.ErrIncompleteRecording)
}

func elevationSamples(heights ...float64) []activity.Sample {
	samples := make([]activity.Sample, len(heights))
	for index, height := range heights {
		samples[index] = progressPoint(float64(index), float64(index)*5)
		samples[index].Elevation = new(height)
	}

	return samples
}
