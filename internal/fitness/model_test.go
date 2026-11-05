package fitness_test

import (
	"math"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/fitness"
	"github.com/stretchr/testify/require"
)

func ride() activity.Saved {
	return activity.Saved{Summary: activity.Summary{
		Sport:     activity.SportRide,
		StartedAt: new(time.Date(2026, time.November, 1, 20, 0, 0, 0, time.UTC)),
		Metrics: activity.Metrics{
			Moving:  new(3600.0),
			Elapsed: new(7200.0), AverageHeartRate: new(150.0), MaxHeartRate: new(200.0),
		},
	}}
}

func TestLoadUsesMovingDurationAndRetainsItsEstimateMethod(t *testing.T) {
	t.Parallel()

	value := fitness.Estimate(ride())
	require.NotNil(t, value)
	require.InDelta(t, 56.25, value.Value, 1e-10)
	require.Equal(t, "heart-rate-ratio", value.Method)
	require.Equal(t, "2026-11-01", value.Day.Format(time.DateOnly))
}

func TestMissingSensorsRemainMissingWhileDurationEstimateIsLabeled(t *testing.T) {
	t.Parallel()

	value := ride()
	value.Metrics.AverageHeartRate = nil
	value.Metrics.Moving = nil
	load := fitness.Estimate(value)
	require.NotNil(t, load)
	require.InDelta(t, 72, load.Value, 1e-10)
	require.Equal(t, "duration-assumption", load.Method)
	require.Nil(t, value.Metrics.AverageHeartRate)
}

func TestUnsupportedOrUntimedActivitiesDoNotFabricateLoad(t *testing.T) {
	t.Parallel()

	for _, sport := range []activity.Sport{activity.SportRun, activity.SportWalk, activity.SportUnknown, "invalid"} {
		value := ride()
		value.Sport = sport
		require.Nil(t, fitness.Estimate(value))
	}

	value := ride()
	value.StartedAt = nil
	require.Nil(t, fitness.Estimate(value))
	value = ride()
	value.Metrics.Moving = new(math.NaN())
	value.Metrics.Elapsed = nil
	require.Nil(t, fitness.Estimate(value))
}

func TestDailyHistorySumsLoadThenDecaysAcrossRestDaysAndCanResumeFromSeed(t *testing.T) {
	t.Parallel()

	start := time.Date(2026, time.November, 1, 0, 0, 0, 0, time.UTC)
	rows := fitness.Advance(start, start.AddDate(0, 0, 2), map[string]fitness.Day{
		"2026-11-01": {TrainingLoad: 84, ActivityCount: 2, EstimatedCount: 1},
	}, fitness.Day{})
	require.Len(t, rows, 3)
	require.Equal(t, 2, rows[0].ActivityCount)
	require.InDelta(t, 2, rows[0].Fitness, 1e-10)
	require.InDelta(t, 12, rows[0].Fatigue, 1e-10)
	require.InDelta(t, -10, rows[0].Form, 1e-10)
	require.Zero(t, rows[1].TrainingLoad)
	require.Less(t, rows[2].Fitness, rows[1].Fitness)
	resumed := fitness.Advance(start.AddDate(0, 0, 1), start.AddDate(0, 0, 2), nil, rows[0])
	require.Equal(t, rows[1:], resumed)
}
