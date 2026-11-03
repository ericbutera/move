package segment_test

import (
	"bytes"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/recording/loader"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/testutil/fixtures"
	"github.com/stretchr/testify/require"
)

func TestRealRidesContainSeveralSegmentTraversals(t *testing.T) {
	t.Parallel()

	definitions := realDefinitions(t)

	wanted := []string{"City Climbing 5k.fit", "chickenleg_5.fit", "unmarked_01.fit", "unmarked_02.fit"}
	for _, source := range fixtures.Files(t, "rides") {
		if !slices.Contains(wanted, filepath.Base(source.File)) {
			continue
		}

		t.Run(source.File, func(t *testing.T) {
			t.Parallel()

			parse, err := loader.Samples(t.Context(), activity.ExtensionFIT)
			require.NoError(t, err)
			value, err := parse(bytes.NewReader(fixtures.Read(t, source)),
				activity.Import{OriginalFilename: filepath.Base(source.File)})
			require.NoError(t, err)
			require.Equal(t, source.Samples, source.GPS, "this geometry fixture requires a GPS fix on every native observation")

			observations, err := segment.Observations(value.Samples, recording.ProjectSamples(value.Samples))
			require.NoError(t, err)

			matched := []string{}

			for _, definition := range definitions {
				efforts := segment.Match(definition, observations)
				if len(efforts) == 0 {
					continue
				}

				matched = append(matched, definition.Title)

				for _, effort := range efforts {
					require.Greater(t, effort.LastSample, effort.FirstSample)
					require.NotNil(t, effort.DurationSeconds)
					require.Positive(t, *effort.DurationSeconds)
				}
			}

			t.Logf("normalized traversals: %v", matched)
			require.GreaterOrEqual(t, len(matched), 2, "provided ride should traverse several complete segment curves")
		})
	}
}

func realDefinitions(t *testing.T) []segment.Definition {
	t.Helper()

	sources := fixtures.Files(t, "segments")

	result := make([]segment.Definition, 0, len(sources))

	for _, source := range sources {
		definition, err := segment.Decode(t.Context(), filepath.Base(source.File),
			fixtures.Read(t, source))
		require.NoError(t, err)

		result = append(result, definition)
	}

	return result
}
