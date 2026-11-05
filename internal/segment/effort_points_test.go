package segment_test

import (
	"math"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/segment"
	"github.com/stretchr/testify/require"
)

func TestEffortTelemetryMergesEndpointFramesAndPreservesMissingAndZero(t *testing.T) {
	t.Parallel()

	samples := effortSamples(3)
	samples = []activity.Sample{
		samples[0],
		{Time: samples[0].Time, HeartRate: new(120.0), Power: new(0.0), Speed: new(4.0)},
		samples[1],
		{Time: samples[1].Time, Cadence: new(0.0), Elevation: new(25.0)},
		samples[2],
		{Time: samples[2].Time, HeartRate: new(140.0), Cadence: new(85.0), Power: new(200.0)},
	}
	points := projectEffort(t, samples, 0, 4)
	require.Equal(t, []int{0, 2, 4}, sourceIndexes(points))
	require.Equal(t, []*float64{nil, new(120.0), nil, new(0.0), new(4.0)}, sensors(points[0]))
	require.Equal(t, []*float64{new(25.0), nil, new(0.0), nil, new(1.0)}, sensors(points[1]))
	require.Equal(t, []*float64{nil, new(140.0), new(85.0), new(200.0), new(1.0)}, sensors(points[2]))
}

func TestEffortTelemetryUsesTheChartSpeedPolicy(t *testing.T) {
	t.Parallel()

	for _, speed := range []float64{-1, 46, math.NaN(), math.Inf(1)} {
		samples := effortSamples(2)
		samples[0].Speed = new(speed)
		points := projectEffort(t, samples, 0, 1)
		require.Nil(t, points[0].SpeedMPS)
		require.NotNil(t, samples[0].Speed, "source observation is retained")
	}

	samples := effortSamples(2)
	samples[0].Speed, samples[1].Speed = new(0.0), new(recording.MaxSupportedSpeed)
	points := projectEffort(t, samples, 0, 1)
	require.Equal(t, samples[0].Speed, points[0].SpeedMPS)
	require.Equal(t, samples[1].Speed, points[1].SpeedMPS)
}

func TestEffortReductionDoesNotLoseAlternatingGPSAndSensorRows(t *testing.T) {
	t.Parallel()

	samples := alternatingEffortSamples(1998)
	points := projectEffort(t, samples, 0, len(samples)-1)
	require.Len(t, points, 1998, "the old raw-index stride discarded every interior GPS row")
	require.Equal(t, []int{0, 3, 5}, sourceIndexes(points[:3]))
	require.Equal(t, new(125.0), points[1].HeartRateBPM)
	require.InDelta(t, 1.0/1997, points[1].Progress, 1e-12)
	require.InDelta(t, 1997.0, points[len(points)-1].ElapsedSeconds, 1e-12)
}

func TestEffortReductionKeepsEndpointsAndSkippedBreaks(t *testing.T) {
	t.Parallel()

	samples := effortSamples(10001)
	samples[7].Break = true
	points := projectEffort(t, samples, 0, len(samples)-1)
	require.Len(t, points, segment.MaxEffortPoints)
	require.Equal(t, []int{0, 10000}, sourceIndexes([]segment.EffortPoint{points[0], points[len(points)-1]}))
	require.False(t, points[1].Break)
	require.True(t, points[2].Break)
	require.Greater(t, points[1].Progress, 0.0)
	require.InDelta(t, 1.0, points[len(points)-1].Progress, 1e-12)
}

func TestEffortProgressUsesSavedDecisionsAndExactTiming(t *testing.T) {
	t.Parallel()

	samples := effortSamples(3)
	samples[2].Time = new(samples[0].Time.Add(10*time.Second + 123*time.Nanosecond))
	decisions := recording.ProjectSamples(samples)
	decisions[1].Progress, decisions[2].Progress = new(1.0), new(4.0)
	points, err := segment.EffortPoints(samples, decisions, segment.Effort{LastSample: 2})
	require.NoError(t, err)
	require.InDelta(t, 0.25, points[1].Progress, 1e-12)
	require.InDelta(t, 1.0, points[1].ElapsedSeconds, 1e-12)
	require.InDelta(t, 10.000000123, points[2].ElapsedSeconds, 1e-12)
}

func TestEffortProgressFallsBackToCurveForFlatCounters(t *testing.T) {
	t.Parallel()

	samples := effortSamples(3)

	samples[2].Longitude = new(*samples[1].Longitude * 4)
	for index := range samples {
		samples[index].Distance = new(0.0)
	}

	points := projectEffort(t, samples, 0, 2)
	require.InDelta(t, 0.25, points[1].Progress, 1e-9)
	require.InDelta(t, 1.0, points[2].Progress, 1e-12)
}

func TestEffortPointsHonorSavedRejectionsAndIntervalBreaks(t *testing.T) {
	t.Parallel()

	samples := effortSamples(5)
	decisions := recording.ProjectSamples(samples)
	decisions[1].GPSAccepted = false
	decisions[3].ProgressStatus = "estimated"
	points, err := segment.EffortPoints(samples, decisions, segment.Effort{LastSample: 4})
	require.NoError(t, err)
	require.Equal(t, []int{0, 2, 3, 4}, sourceIndexes(points))
	require.Equal(t, []bool{true, true, true, false}, []bool{
		points[0].Break, points[1].Break, points[2].Break, points[3].Break,
	})
}

func TestEffortPointsRequireCompleteInputButDoNotInventUntimedPlayback(t *testing.T) {
	t.Parallel()

	samples := effortSamples(2)
	_, err := segment.EffortPoints(samples, nil, segment.Effort{LastSample: 1})
	require.ErrorIs(t, err, activity.ErrIncompleteRecording)
	_, err = segment.EffortPoints(samples, recording.ProjectSamples(samples), segment.Effort{LastSample: 2})
	require.ErrorIs(t, err, activity.ErrIncompleteRecording)

	samples[1].Time = nil
	points := projectEffort(t, samples, 0, 1)
	require.Empty(t, points)
}

func effortSamples(count int) []activity.Sample {
	start := time.Date(2026, time.November, 4, 12, 0, 0, 999, time.UTC)

	result := make([]activity.Sample, count)
	for index := range result {
		result[index] = activity.Sample{
			Time:     new(start.Add(time.Duration(index) * time.Second)),
			Latitude: new(40.0), Longitude: new(float64(index) * 0.00001), Distance: new(float64(index)),
		}
	}

	return result
}

func alternatingEffortSamples(count int) []activity.Sample {
	route := effortSamples(count)
	result := make([]activity.Sample, 0, 2*len(route))

	result = append(result, route[0], activity.Sample{Time: route[0].Time, HeartRate: new(120.0)})
	for _, sample := range route[1:] {
		result = append(result, activity.Sample{Time: sample.Time, HeartRate: new(125.0)}, sample)
	}

	return result
}

func projectEffort(t *testing.T, samples []activity.Sample, first, last int) []segment.EffortPoint {
	t.Helper()

	points, err := segment.EffortPoints(samples, recording.ProjectSamples(samples), segment.Effort{
		FirstSample: first, LastSample: last,
	})
	require.NoError(t, err)

	return points
}

func sourceIndexes(points []segment.EffortPoint) []int {
	result := make([]int, len(points))
	for index, point := range points {
		result[index] = *point.SampleNo
	}

	return result
}

func sensors(point segment.EffortPoint) []*float64 {
	return []*float64{point.ElevationM, point.HeartRateBPM, point.CadenceRPM, point.PowerW, point.SpeedMPS}
}

func TestEffortWindowIncludesSensorsBeforeItsFirstGPSRow(t *testing.T) {
	t.Parallel()

	route := effortSamples(3)
	samples := []activity.Sample{route[0], {Time: route[1].Time, HeartRate: new(155.0)}, route[1], route[2], {Time: route[2].Time, HeartRate: new(175.0)}}
	points := projectEffort(t, samples, 2, 3)
	require.Equal(t, []int{2, 3}, sourceIndexes(points))
	require.Equal(t, new(155.0), points[0].HeartRateBPM)
	require.Equal(t, new(175.0), points[1].HeartRateBPM)
	require.Zero(t, points[0].ElapsedSeconds)
}

func TestEffortSpeedUsesSavedDistanceIntervals(t *testing.T) {
	t.Parallel()

	samples := effortSamples(3)
	points := projectEffort(t, samples, 0, 2)
	require.Equal(t, []*float64{nil, new(1.0), new(1.0)}, []*float64{points[0].SpeedMPS, points[1].SpeedMPS, points[2].SpeedMPS})
	require.Nil(t, samples[1].Speed)
}
