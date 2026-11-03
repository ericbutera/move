package main

import (
	"os"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/stretchr/testify/require"
)

func TestInspectReadsNativeFactsInsideApprovedDataRoot(t *testing.T) {
	t.Parallel()

	root, err := os.OpenRoot("../../../data")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, root.Close()) })

	result, err := inspect(t.Context(), root, "rides/unmarked_01.fit")
	require.NoError(t, err)
	require.Equal(t, "rides/unmarked_01.fit", result.File)
	require.Equal(t, 11824, result.Samples)
	require.Equal(t, 11824, result.GPS)
	require.Equal(t, activity.SportMountainBike, result.Sport)
	require.NotEmpty(t, result.SamplesSHA256)

	_, err = inspect(t.Context(), root, "../go.mod")
	require.Error(t, err, "inspection must not escape the approved fixture root")
}
