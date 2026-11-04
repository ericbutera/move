package recording_test

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/stretchr/testify/require"
)

func progressPoint(seconds, meters float64) activity.Sample {
	point := gpsSample(meters/(6371008.8*math.Pi/180), seconds, 0, 0)
	point.Distance, point.Elevation = nil, nil
	point.Speed = new(5.0)

	return point
}

func TestPartialRowsShareAnInstantWithoutLosingSourceRows(t *testing.T) {
	t.Parallel()

	for _, gpsFirst := range []bool{false, true} {
		t.Run(map[bool]string{false: "sensor first", true: "GPS first"}[gpsFirst], func(t *testing.T) {
			t.Parallel()

			first, second := progressPoint(0, 0), progressPoint(1, 5)
			sensorFirst := activity.Sample{Time: first.Time, Distance: new(0.0), Elevation: new(100.0)}
			sensorSecond := activity.Sample{Time: second.Time, Distance: new(5.0), Elevation: new(101.0)}
			samples := []activity.Sample{sensorFirst, first, sensorSecond, second}
			gpsIndex, previousGPS := 3, 1

			if gpsFirst {
				samples = []activity.Sample{first, sensorFirst, second, sensorSecond}
				gpsIndex, previousGPS = 2, 0
			}

			original := append([]activity.Sample(nil), samples...)
			decisions := recording.ProjectSamples(samples)
			require.Equal(t, new(previousGPS), decisions[gpsIndex].GPSPrevious)
			require.True(t, decisions[gpsIndex].GPSConnected)
			require.Equal(t, decisions[previousGPS].PartNo, decisions[gpsIndex].PartNo)
			require.InDelta(t, 5.0, *decisions[3].Progress, 1e-8)
			require.Equal(t, decisions[2].Progress, decisions[3].Progress)
			require.Equal(t, "counter", decisions[3].DistanceSource)

			value := recording.New(source())
			value.Samples = samples
			require.NoError(t, recording.SummarizeProjected(&value, decisions))
			require.InDelta(t, 5.0, *value.Summary.Metrics.Distance, 1e-8)
			require.Equal(t, new(1.0), value.Summary.Metrics.Ascent)
			require.Equal(t, original, samples)
		})
	}
}

func TestPartialRowsDoNotHideBreaksOrAnEntireMissingGPSInstant(t *testing.T) {
	t.Parallel()

	first, second, third := progressPoint(0, 0), progressPoint(1, 5), progressPoint(2, 10)
	for name, samples := range map[string][]activity.Sample{
		"GPS-free instant":          {first, {Time: second.Time}, third},
		"missing time":              {first, {}, third},
		"break inside same instant": {first, {Time: second.Time}, {Time: second.Time, Break: true}, second},
		"backward time":             {second, {Time: first.Time}, first},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			decisions := recording.ProjectSamples(samples)
			last := decisions[len(decisions)-1]
			require.Nil(t, last.GPSPrevious)
			require.False(t, last.GPSConnected)
			require.NotEqual(t, decisions[0].PartNo, last.PartNo)
		})
	}
}

func TestMultipleGPSFixesAtOneInstantRetainGeometryWithoutInstantaneousProgress(t *testing.T) {
	t.Parallel()

	samples := []activity.Sample{progressPoint(0, 0), progressPoint(0, 2), progressPoint(1, 7)}
	decisions := recording.ProjectSamples(samples)
	require.Equal(t, new(0), decisions[1].GPSPrevious)
	require.Equal(t, new(1), decisions[2].GPSPrevious)
	require.Equal(t, new(0.0), decisions[0].Progress)
	require.Equal(t, decisions[0].Progress, decisions[1].Progress)
	require.InDelta(t, 5.0, *decisions[2].Progress, 1e-8)
	require.Len(t, samples, 3)
}

func TestImpossibleCounterProgressUsesBracketingSpeedsWithoutCatchingUp(t *testing.T) {
	t.Parallel()

	value := recording.New(source())
	value.Samples = []activity.Sample{
		{Time: progressPoint(0, 0).Time, Distance: new(0.0), Speed: new(5.0)},
		{Time: progressPoint(1, 0).Time, Distance: new(300.0), Speed: new(7.0)},
		{Time: progressPoint(2, 0).Time, Distance: new(307.0), Speed: new(7.0)},
	}
	original := append([]activity.Sample(nil), value.Samples...)
	decisions := recording.ProjectSamples(value.Samples)
	require.Equal(t, new(6.0), decisions[1].DistanceDelta)
	require.Equal(t, "speed-estimate", decisions[1].DistanceSource)
	require.Equal(t, new(13.0), decisions[2].Progress)
	require.True(t, decisions[2].ProgressEstimated)
	require.Equal(t, decisions[1].ProgressPart, decisions[2].ProgressPart)
	require.NoError(t, recording.SummarizeProjected(&value, decisions))
	require.Equal(t, new(13.0), value.Summary.Metrics.Distance)
	require.Equal(t, original, value.Samples)

	value.Summary.Metrics = activity.Metrics{
		Distance: new(307.0), Provenance: map[string]string{"distance": "recorded-session"},
	}
	require.NoError(t, recording.SummarizeProjected(&value, decisions))
	require.Equal(t, new(307.0), value.Summary.Metrics.Distance)
	require.Equal(t, new(13.0), decisions[2].Progress)
}

func TestProgressCorrectsCounterConflictsFromSupportedGPSAndExcludesResets(t *testing.T) {
	t.Parallel()

	samples := []activity.Sample{progressPoint(0, 0), progressPoint(1, 5), progressPoint(2, 10)}
	samples[0].Distance, samples[1].Distance, samples[2].Distance = new(0.0), new(30.0), new(2.0)
	decisions := recording.ProjectSamples(samples)
	require.Equal(t, "gps", decisions[1].DistanceSource,
		"30 m/s is below the global screen but unsupported by both speeds")
	require.InDelta(t, 5.0, *decisions[1].DistanceDelta, 1e-8)
	require.Equal(t, "gps", decisions[2].DistanceSource)
	require.InDelta(t, 10.0, *decisions[2].Progress, 1e-8)
}

func TestProgressGapsDoNotBecomeZeroMeasurementsOrConnectParts(t *testing.T) {
	t.Parallel()

	for name, change := range map[string]func([]activity.Sample){
		"unknown speeds and impossible counter": func(points []activity.Sample) {
			points[0].Speed, points[1].Speed = nil, nil
			points[0].Latitude, points[1].Latitude = nil, nil
			points[0].Distance, points[1].Distance = new(0.0), new(300.0)
		},
		"unobserved minutes": func(points []activity.Sample) {
			points[1].Time = new(points[0].Time.Add(120 * time.Second))
		},
		"explicit source break": func(points []activity.Sample) { points[1].Break = true },
		"reversed time":         func(points []activity.Sample) { points[1].Time = new(points[0].Time.Add(-time.Second)) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			points := []activity.Sample{progressPoint(0, 0), progressPoint(1, 5)}
			change(points)
			decisions := recording.ProjectSamples(points)
			require.Nil(t, decisions[1].DistanceDelta)
			require.Equal(t, "gap", decisions[1].ProgressStatus)
			require.NotEqual(t, decisions[0].ProgressPart, decisions[1].ProgressPart)
			require.Equal(t, new(0.0), decisions[1].Progress, "zero anchors a new local part, not a zero-distance interval")
		})
	}
}

func TestUntimedProgressStaysUnavailableAndSummaryDistanceRemainsUsable(t *testing.T) {
	t.Parallel()

	value := recording.New(source())
	value.Samples = []activity.Sample{{Distance: new(0.0)}, {Distance: new(12.0)}}
	decisions := recording.ProjectSamples(value.Samples)
	require.Nil(t, decisions[1].Progress)
	require.Equal(t, "untimed", decisions[1].ProgressStatus)
	require.NoError(t, recording.SummarizeProjected(&value, decisions))
	require.Equal(t, new(12.0), value.Summary.Metrics.Distance)
	require.Nil(t, value.Summary.Metrics.Elapsed)
}

func TestProjectedSummaryRejectsInvalidPredecessorsBeforeChangingTotals(t *testing.T) {
	t.Parallel()

	value := recording.New(source())
	value.Samples = []activity.Sample{progressPoint(0, 0), progressPoint(1, 5)}
	decisions := recording.ProjectSamples(value.Samples)
	decisions[1].DistancePrevious = new(1)
	require.ErrorIs(t, recording.SummarizeProjected(&value, decisions), activity.ErrIncompleteRecording)
	require.Nil(t, value.Summary.Metrics.Distance)
}

func TestDerivedPeakSpeedExcludesUnsupportedSensorsWithoutChangingNativeValues(t *testing.T) {
	t.Parallel()

	value := recording.New(source())
	value.Samples = []activity.Sample{{Speed: new(64.536)}, {Speed: new(5.0)}, {Speed: new(0.0)}}
	recording.SummarizeSignals(&value)
	require.Equal(t, new(5.0), value.Summary.Metrics.MaxSpeed)
	require.Equal(t, "sample-max-plausible-speed", value.Summary.Metrics.Provenance["max_speed"])
	require.Equal(t, new(64.536), value.Samples[0].Speed)
	value.Summary.Metrics.MaxSpeed = new(64.536)
	recording.SummarizeSignals(&value)
	require.Equal(t, new(64.536), value.Summary.Metrics.MaxSpeed)
}

func TestProgressEnvelopeIncludesExactBoundaryAndBoundsSubsecondDistance(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name           string
		seconds, delta float64
		source         string
	}{
		{"exact contextual boundary", 1, 9, "counter"},
		{"above contextual boundary", 1, 9.001, "speed-estimate"},
		{"subsecond absolute boundary", 0.1, 4.5, "counter"},
		{"subsecond absolute excess", 0.1, 4.501, "speed-estimate"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			before, after := progressPoint(0, 0), progressPoint(test.seconds, 0)
			before.Latitude, after.Latitude = nil, nil
			before.Speed, after.Speed = new(2.0), new(2.0)
			before.Distance, after.Distance = new(0.0), new(test.delta)
			decisions := recording.ProjectSamples([]activity.Sample{before, after})
			require.Equal(t, test.source, decisions[1].DistanceSource)
		})
	}
}

func TestQuantizedCounterDoesNotDoubleCountGPSMovementBeforeCatchUp(t *testing.T) {
	t.Parallel()

	samples := []activity.Sample{progressPoint(0, 0), progressPoint(1, 5), progressPoint(2, 10), progressPoint(3, 15)}
	samples[0].Distance, samples[1].Distance = new(0.0), new(0.0)
	samples[2].Distance, samples[3].Distance = new(10.0), new(15.0)
	decisions := recording.ProjectSamples(samples)
	require.Equal(t, new(0.0), decisions[1].DistanceDelta)
	require.Equal(t, new(10.0), decisions[2].DistanceDelta)
	require.Equal(t, new(15.0), decisions[3].Progress)
}

func TestObservationFramesShareSourceBoundsAndLastSuppliedSensors(t *testing.T) {
	t.Parallel()

	gps := progressPoint(0, 0)
	samples := []activity.Sample{
		gps,
		{Time: gps.Time, HeartRate: new(140.0), Cadence: new(90.0), Power: new(200.0)},
		{Time: gps.Time, HeartRate: new(0.0), Power: new(0.0)},
		{Time: gps.Time, Break: true},
		{},
		{},
	}
	frames := slices.Collect(recording.ObservationFrames(samples))
	require.Len(t, frames, 4)

	expected := gps
	expected.HeartRate, expected.Cadence, expected.Power = new(0.0), new(90.0), new(0.0)
	require.Equal(t, expected, frames[0].Sample)
	require.Equal(t, []int{0, 3, 3, 4, 4, 5, 5, 6}, []int{
		frames[0].FirstSample, frames[0].EndSample, frames[1].FirstSample, frames[1].EndSample,
		frames[2].FirstSample, frames[2].EndSample, frames[3].FirstSample, frames[3].EndSample,
	})
	require.Equal(t, samples[3], frames[1].Sample, "a same-instant break starts a separate frame")
	require.Nil(t, frames[1].Sample.Power, "sensors cannot carry across a break")
	require.Nil(t, samples[0].HeartRate, "merging never rewrites the source row")
}
