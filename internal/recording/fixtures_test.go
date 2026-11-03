package recording_test

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/recording/loader"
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

	parse, err := loader.Samples(t.Context(), filepath.Ext(item.File))
	require.NoError(t, err)
	result, err := recording.Complete(parse(data, input))

	require.NoError(t, err)

	return result
}
