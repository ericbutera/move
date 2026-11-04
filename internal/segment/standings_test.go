package segment_test

import (
	"math"
	"testing"

	"github.com/ericbutera/move/internal/segment"
	"github.com/stretchr/testify/require"
)

func TestStandingsKeepCompetitionTiesAndExcludeUnsupportedTimes(t *testing.T) {
	t.Parallel()

	var standings segment.Standings

	ranks := make([]int, 0, 8)
	for _, seconds := range []*float64{
		new(-1.0), new(0.0), new(20.0), new(20.0), new(30.0),
		new(math.Inf(1)), new(math.NaN()), nil,
	} {
		ranks = append(ranks, standings.Add(seconds))
	}

	require.Equal(t, []int{0, 0, 1, 1, 3, 0, 0, 0}, ranks)
	require.Equal(t, segment.Statistics{EffortCount: 8, TimedEffortCount: 3, BestSeconds: new(20.0)}, standings.Statistics)
}

func TestUntimedStandingsHaveNoPersonalBest(t *testing.T) {
	t.Parallel()

	var standings segment.Standings

	require.Zero(t, standings.Add(nil))
	require.Equal(t, segment.Statistics{EffortCount: 1}, standings.Statistics)
}
