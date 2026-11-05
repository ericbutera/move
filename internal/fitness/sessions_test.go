package fitness_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/fitness"
	"github.com/stretchr/testify/require"
)

func TestSessionLoadExcludesOtherSportsAndAddsCyclingLegsOnce(t *testing.T) {
	t.Parallel()

	parent := ride()
	sessions := []activity.Session{
		{NormalizedSport: activity.SportRide, StartedAt: parent.StartedAt, Metrics: parent.Metrics},
		{NormalizedSport: activity.SportRun, StartedAt: parent.StartedAt, Metrics: parent.Metrics},
		{NormalizedSport: activity.SportIndoorTrainerRide, StartedAt: parent.StartedAt, Metrics: parent.Metrics},
	}
	parent.Sport = activity.SportMultisport
	load := fitness.EstimateSessions(parent, sessions)
	require.NotNil(t, load)
	require.InDelta(t, 112.5, load.Value, 1e-9)
	require.Equal(t, fitness.MethodHeartRateRatio, load.Method)
	require.Equal(t, fitness.UTCDate(*parent.StartedAt), load.Day)
}

func TestSessionLoadRequiresCyclingAndADatedParent(t *testing.T) {
	t.Parallel()

	parent := ride()
	sessions := []activity.Session{{NormalizedSport: activity.SportRun}, {NormalizedSport: activity.SportSwim}}
	require.Nil(t, fitness.EstimateSessions(parent, sessions))
	require.Equal(t, fitness.Estimate(parent), fitness.EstimateSessions(parent, nil))
	parent.StartedAt = nil
	require.Nil(t, fitness.EstimateSessions(parent, sessions))
}

func TestSessionLoadKeepsAnyMissingSensorAssumptionVisible(t *testing.T) {
	t.Parallel()

	parent := ride()
	first := activity.Session{NormalizedSport: activity.SportRide, StartedAt: parent.StartedAt, Metrics: parent.Metrics}
	second := first
	second.Metrics.AverageHeartRate = nil
	load := fitness.EstimateSessions(parent, []activity.Session{first, second})
	require.NotNil(t, load)
	require.Equal(t, fitness.MethodDurationAssumption, load.Method)
	require.InDelta(t, 56.25+36, load.Value, 1e-9)

	second.Metrics.AverageHeartRate = new(150.0)
	second.Metrics.MaxHeartRate = nil
	load = fitness.EstimateSessions(parent, []activity.Session{first, second})
	require.Equal(t, fitness.MethodHeartRateDefaultMaximum, load.Method)
}
