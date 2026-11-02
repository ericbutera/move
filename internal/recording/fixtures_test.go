package recording_test

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording/fit"
	"github.com/ericbutera/move/internal/recording/gpx"
	"github.com/ericbutera/move/internal/recording/tcx"
	"github.com/ericbutera/move/internal/testutil/fixtures"
	"github.com/stretchr/testify/require"
)

func TestRealFixtures(t *testing.T) {
	t.Parallel()

	for _, group := range []string{"rides", "segments"} {
		t.Run(group, func(t *testing.T) {
			t.Parallel()

			for _, item := range fixtures.Files(t, group) {
				t.Run(filepath.Base(item.File), func(t *testing.T) {
					t.Parallel()

					input := source()
					input.OriginalFilename = filepath.Base(item.File)
					result := decodeFixture(t, item, input)
					fixtures.AssertRecording(t, item, result)
				})
			}
		})
	}
}

func decodeFixture(t *testing.T, item fixtures.Fixture, input activity.Import) activity.Recording {
	t.Helper()

	data := bytes.NewReader(fixtures.Read(t, item))

	var (
		result activity.Recording
		err    error
	)

	switch filepath.Ext(item.File) {
	case ".fit":
		result, err = fit.Decode(t.Context(), data, input)
	case ".gpx":
		result, err = gpx.Decode(data, input)
	case ".tcx":
		result, err = tcx.Decode(data, input)
	default:
		t.Fatalf("unsupported fixture: %s", item.File)
	}

	require.NoError(t, err)

	return result
}
