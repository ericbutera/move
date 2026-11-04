package segment_test

import (
	"math"
	"testing"

	"github.com/ericbutera/move/internal/segment"
	"github.com/stretchr/testify/require"
)

func TestPersonalAwardsKeepChronologyDistinctFromCurrentRank(t *testing.T) {
	t.Parallel()

	var best segment.PersonalBest

	actual := make([]string, 0, 9)
	for _, duration := range []float64{0, math.NaN(), math.Inf(1), 30, 40, 20, 20, 25, 19.999999999} {
		actual = append(actual, best.Award(duration))
	}

	require.Equal(t, []string{
		segment.AwardNone, segment.AwardNone, segment.AwardNone, segment.AwardFirst,
		segment.AwardNone, segment.AwardPersonalBest, segment.AwardMatchedBest,
		segment.AwardNone, segment.AwardPersonalBest,
	}, actual)
}
