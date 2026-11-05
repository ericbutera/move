package fitness_test

import (
	"math"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/fitness"
	"github.com/stretchr/testify/require"
)

func TestConfiguredZoneTimeOverridesSummaryHeartRate(t *testing.T) {
	t.Parallel()

	value := ride()
	value.Metrics.AverageHeartRate = new(190.0)
	zones := []activity.HeartRateZone{{Zone: 1, DurationSeconds: 900.25}, {Zone: 5, DurationSeconds: 2699.75}}
	load := fitness.EstimateWithZones(value, zones)
	intensity := (900.25*0.55 + 2699.75*0.95) / 3600
	require.InDelta(t, 100*intensity*intensity, load.Value, 1e-10)
	require.Equal(t, fitness.MethodHeartRateZones, load.Method)
}

func TestUnusableZonesKeepTheSummaryFallback(t *testing.T) {
	t.Parallel()

	for _, zones := range [][]activity.HeartRateZone{nil, {{Zone: 1, DurationSeconds: 0}}, {{Zone: 6, DurationSeconds: 1}}, {{Zone: 1, DurationSeconds: math.NaN()}}, {{Zone: 1, DurationSeconds: 1}, {Zone: 1, DurationSeconds: 1}}} {
		require.Equal(t, fitness.Estimate(ride()), fitness.EstimateWithZones(ride(), zones))
	}
}

func TestNativeTimerPrecedesElapsedForLoad(t *testing.T) {
	t.Parallel()

	value := ride()
	value.Metrics.Moving = nil
	value.Metrics.Timer = new(1800.25)
	require.InDelta(t, 1800.25/3600*56.25, fitness.Estimate(value).Value, 1e-10)
	value.Metrics.Moving = new(900.0)
	require.InDelta(t, 14.0625, fitness.Estimate(value).Value, 1e-10)
}

func TestSessionZoneLoadExcludesOtherSportsAndKeepsMixedMethodsVisible(t *testing.T) {
	t.Parallel()

	parent := ride()
	parent.Sport = activity.SportMultisport
	leg := activity.Session{NormalizedSport: activity.SportRide, StartedAt: parent.StartedAt, Metrics: parent.Metrics}
	other := leg
	other.NormalizedSport = activity.SportRun
	zones := map[int][]activity.HeartRateZone{0: {{Zone: 1, DurationSeconds: 3600}}, 1: {{Zone: 5, DurationSeconds: 3600}}}
	load := fitness.EstimateSessionZones(parent, []activity.Session{leg, other}, zones)
	require.InDelta(t, 30.25, load.Value, 1e-10)
	require.Equal(t, fitness.MethodHeartRateZones, load.Method)

	other.NormalizedSport = activity.SportRide

	delete(zones, 1)
	load = fitness.EstimateSessionZones(parent, []activity.Session{leg, other}, zones)
	require.InDelta(t, 86.5, load.Value, 1e-10)
	require.Equal(t, fitness.MethodHeartRateRatio, load.Method)
}
