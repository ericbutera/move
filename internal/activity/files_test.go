package activity_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/stretchr/testify/require"
)

func TestRecordingFileExtensions(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"ride.FIT", "track.gpx", "ride.tcx", "provider.json"} {
		extension, supported := activity.FileExtension(name)
		require.True(t, supported)
		require.NotEmpty(t, extension)
	}

	for _, name := range []string{"ride.exe", "recording.fit.gz", "history.zip", "summary.csv"} {
		_, supported := activity.FileExtension(name)
		require.False(t, supported)
	}

	require.Equal(t, []string{activity.ExtensionFIT, activity.ExtensionGPX, activity.ExtensionTCX},
		activity.ManualExtensions())
}
