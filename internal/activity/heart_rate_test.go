package activity_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/stretchr/testify/require"
)

func TestHeartRateCeilingsAllowExplicitDisableAndFourIncreasingBounds(t *testing.T) {
	t.Parallel()

	for _, ceilings := range [][]int{nil, {}, {40, 100, 200, 240}} {
		require.NoError(t, activity.ValidateZoneCeilings(ceilings))
	}

	for _, ceilings := range [][]int{{120}, {39, 100, 200, 240}, {100, 120, 120, 180}, {100, 120, 140, 241}} {
		require.ErrorIs(t, activity.ValidateZoneCeilings(ceilings), activity.ErrHeartRateProfile)
	}
}
