package segment_test

import (
	"math"
	"testing"

	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestOverallLeaderboardKeepsOneFastestEffortPerRiderAndCompetitionTies(t *testing.T) {
	t.Parallel()

	first, second, third := uuid.New(), uuid.New(), uuid.New()
	candidates := []segment.OverallCandidate{
		{EffortID: uuid.New(), RiderID: first, Seconds: 10},
		{EffortID: uuid.New(), RiderID: first, Seconds: 10},
		{EffortID: uuid.New(), RiderID: second, Seconds: 10},
		{EffortID: uuid.New(), RiderID: first, Seconds: 11},
		{EffortID: uuid.New(), RiderID: third, Seconds: 12},
	}

	var board segment.OverallLeaderboard
	for _, candidate := range candidates {
		board.Add(candidate)
	}

	require.Equal(t, []segment.OverallStanding{
		{OverallCandidate: candidates[0], Rank: 1},
		{OverallCandidate: candidates[2], Rank: 1},
		{OverallCandidate: candidates[4], Rank: 3},
	}, board.Results)
	require.False(t, board.Full())
}

func TestOverallLeaderboardExcludesInvalidTimesAndMissingIdentities(t *testing.T) {
	t.Parallel()

	rider, effort := uuid.New(), uuid.New()

	var board segment.OverallLeaderboard
	for _, seconds := range []float64{0, -1, math.NaN(), math.Inf(1), math.Inf(-1)} {
		board.Add(segment.OverallCandidate{EffortID: effort, RiderID: rider, Seconds: seconds})
	}

	board.Add(segment.OverallCandidate{EffortID: effort, Seconds: 1})
	board.Add(segment.OverallCandidate{RiderID: rider, Seconds: 1})
	require.Empty(t, board.Results)

	candidate := segment.OverallCandidate{EffortID: effort, RiderID: rider, Seconds: 1}
	board.Add(candidate)
	require.Equal(t, []segment.OverallStanding{{OverallCandidate: candidate, Rank: 1}}, board.Results)
}

func TestOverallLeaderboardLimitsTiedRidersToTheFirstTenOrderedCandidates(t *testing.T) {
	t.Parallel()

	var board segment.OverallLeaderboard
	require.False(t, board.Full())

	expected := make([]segment.OverallStanding, 0, segment.OverallLeaderboardLimit)

	for index := range 12 {
		candidate := segment.OverallCandidate{EffortID: uuid.New(), RiderID: uuid.New(), Seconds: 10}
		if index < segment.OverallLeaderboardLimit {
			expected = append(expected, segment.OverallStanding{OverallCandidate: candidate, Rank: 1})
		}

		board.Add(candidate)
	}

	require.True(t, board.Full())
	require.Equal(t, expected, board.Results)
}
