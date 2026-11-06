package segment_test

import (
	"math"
	"testing"

	"github.com/ericbutera/move/internal/segment"
	"github.com/stretchr/testify/require"
)

func TestPersonalAchievementsRetainEveryExactTopTenPosition(t *testing.T) {
	t.Parallel()

	var records segment.PersonalRecords

	for rank := 1; rank <= 10; rank++ {
		earned := records.Award(float64(rank * 10))
		require.Equal(t, rank, earned.Rank)
	}

	require.Equal(t, segment.PersonalAchievement{}, records.Award(110))
}

func TestPersonalAchievementsCompareWithSavedTopTenAndKeepCompetitionTies(t *testing.T) {
	t.Parallel()

	records := segment.PersonalRecordsFrom([]float64{20, 20, 30, 40, 50, 60, 70, 80, 90, 100})
	require.Equal(t, segment.PersonalAchievement{Rank: 3, Kind: segment.AwardThirdBest}, records.Award(25))
	require.Equal(t, segment.PersonalAchievement{Rank: 1, Kind: segment.AwardMatchedBest}, records.Award(20))
	require.Equal(t, segment.PersonalAchievement{Rank: 1, Kind: segment.AwardPersonalBest}, records.Award(10))
	require.Equal(t, segment.PersonalAchievement{}, records.Award(100))
}

func TestUnsupportedDurationsCannotEarnOrChangePersonalAchievements(t *testing.T) {
	t.Parallel()

	var records segment.PersonalRecords

	for _, value := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		require.Equal(t, segment.PersonalAchievement{}, records.Award(value))
	}

	require.Equal(t, segment.PersonalAchievement{Rank: 1, Kind: segment.AwardFirst}, records.Award(30))
}
