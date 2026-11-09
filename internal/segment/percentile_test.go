package segment_test

import (
	"testing"

	"github.com/ericbutera/move/internal/segment"
	"github.com/stretchr/testify/require"
)

func TestEffortPercentileUsesFullCompetitionRanks(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		rank, count int
		want        float64
	}{{1, 1, 100}, {1, 3, 100}, {2, 3, 50}, {3, 3, 0}, {3, 4, 100.0 / 3}} {
		value := segment.EffortPercentile(test.rank, test.count)
		require.NotNil(t, value)
		require.InDelta(t, test.want, *value, 1e-9)
	}

	for _, test := range [][2]int{{0, 0}, {0, 3}, {4, 3}, {-1, 3}} {
		require.Nil(t, segment.EffortPercentile(test[0], test[1]))
	}
}
