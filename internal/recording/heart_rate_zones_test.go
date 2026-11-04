package recording_test

import (
	"math"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/stretchr/testify/require"
)

func TestZonesClassifyFullFramesWithExclusiveLowerAndInclusiveUpperBounds(t *testing.T) {
	t.Parallel()

	samples := zoneSamples(120, 120.5, 140, 160, 180, 181, 181)
	// Supplemental sensor rows must be merged before assigning intervals.
	full := make([]activity.Sample, 0, len(samples)*2)
	for _, point := range samples {
		full = append(full, activity.Sample{Time: point.Time}, point)
	}

	result := calculatedZones(t, full, []int{120, 140, 160, 180})
	assertZoneSeconds(t, result, [5]float64{10, 20, 10, 10, 10}, 0)
	require.Equal(t, new(120.0), result.Zones[1].LowerExclusiveBPM)
	require.Equal(t, new(140.0), result.Zones[1].UpperInclusiveBPM)
	require.InDelta(t, 100.0/3, result.Zones[1].SharePercent, 1e-12)
}

func TestZonesExcludeMissingInvalidAndDisconnectedIntervals(t *testing.T) {
	t.Parallel()

	for name, change := range map[string]func([]activity.Sample){
		"missing HR":   func(s []activity.Sample) { s[1].HeartRate = nil },
		"zero HR":      func(s []activity.Sample) { s[1].HeartRate = new(0.0) },
		"invalid HR":   func(s []activity.Sample) { s[1].HeartRate = new(math.NaN()) },
		"missing time": func(s []activity.Sample) { s[1].Time = nil },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			samples := zoneSamples(120, 140, 160, 180)
			change(samples)
			assertZoneSeconds(t, calculatedZones(t, samples, []int{120, 140, 160, 180}), [5]float64{0, 0, 10, 0, 0}, 20)
		})
	}
}

func TestZonesDoNotBridgeBreaksLongGapsOrReversedTime(t *testing.T) {
	t.Parallel()

	samples := zoneSamples(120, 140, 160, 180, 180)
	samples[1].Break = true
	samples[2].Time = new(samples[1].Time.Add(-5 * time.Second))
	samples[3].Time = new(samples[1].Time.Add(120 * time.Second))
	samples[4].Time = new(samples[3].Time.Add(time.Second / 2))
	assertZoneSeconds(t, calculatedZones(t, samples, []int{120, 140, 160, 180}), [5]float64{0, 0, 0, 0.5, 0}, 130)
}

func TestZonesStayUnavailableWithoutThresholdsOrUsableTimedHeartRate(t *testing.T) {
	t.Parallel()
	require.Empty(t, calculatedZones(t, zoneSamples(120, 140), nil).Zones)
	require.Empty(t, calculatedZones(t, zoneSamples(0, 0), []int{120, 140, 160, 180}).Zones)
	require.Empty(t, calculatedZones(t, zoneSamples(120), []int{120, 140, 160, 180}).Zones)

	_, err := recording.HeartRateZones(nil, []int{120})
	require.ErrorIs(t, err, activity.ErrHeartRateProfile)
}

func zoneSamples(heartRates ...float64) []activity.Sample {
	result := make([]activity.Sample, len(heartRates))
	for index, bpm := range heartRates {
		result[index] = activity.Sample{Time: new(time.Unix(int64(index)*10, 0)), HeartRate: new(bpm)}
	}

	return result
}

func calculatedZones(t *testing.T, samples []activity.Sample, ceilings []int) recording.ZoneDistribution {
	t.Helper()

	result, err := recording.HeartRateZones(samples, ceilings)
	require.NoError(t, err)

	return result
}

func assertZoneSeconds(t *testing.T, result recording.ZoneDistribution, want [5]float64, unclassified float64) {
	t.Helper()

	var actual [5]float64
	for _, zone := range result.Zones {
		actual[zone.Zone-1] = zone.DurationSeconds
	}

	require.Equal(t, want, actual)
	require.InDelta(t, unclassified, result.UnclassifiedSeconds, 1e-9)
	require.InDelta(t, want[0]+want[1]+want[2]+want[3]+want[4], result.ClassifiedSeconds, 1e-9)
}

func TestZoneIntervalBudgetExcludesExactlyTwoMinutes(t *testing.T) {
	t.Parallel()

	for _, interval := range []time.Duration{120*time.Second - time.Nanosecond, 120 * time.Second} {
		samples := zoneSamples(120, 120)
		samples[1].Time = new(samples[0].Time.Add(interval))

		result := calculatedZones(t, samples, []int{120, 140, 160, 180})
		if interval < 120*time.Second {
			require.InDelta(t, interval.Seconds(), result.ClassifiedSeconds, 1e-12)
		} else {
			require.Empty(t, result.Zones)
			require.InDelta(t, 120, result.UnclassifiedSeconds, 1e-12)
		}
	}
}
