package segment_test

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/recording/loader"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/testutil/fixtures"
	"github.com/stretchr/testify/require"
)

func TestRealRideSegmentMatrix(t *testing.T) {
	t.Parallel()

	definitions, expected := realDefinitions(t), fixtures.SegmentMatches(t)
	for _, source := range fixtures.Files(t, "rides") {
		t.Run(source.File, func(t *testing.T) {
			t.Parallel()

			samples := rideSamples(t, source)
			observations, err := segment.Observations(samples, recording.ProjectSamples(samples))
			require.NoError(t, err)

			for name, definition := range definitions {
				t.Run(name, func(t *testing.T) {
					t.Parallel()

					assertMatchedWindows(t, expected[source.File][name], segment.Match(definition, observations), samples)
				})
			}
		})
	}
}

func rideSamples(t *testing.T, source fixtures.Fixture) []activity.Sample {
	t.Helper()

	parse, err := loader.Samples(t.Context(), filepath.Ext(source.File))
	require.NoError(t, err)
	value, err := parse(bytes.NewReader(fixtures.Read(t, source)),
		activity.Import{OriginalFilename: filepath.Base(source.File)})
	require.NoError(t, err)

	return value.Samples
}

func assertMatchedWindows(t *testing.T, expected [][2]int, efforts []segment.Effort, samples []activity.Sample) {
	t.Helper()

	windows := make([][2]int, 0, len(efforts))
	for _, effort := range efforts {
		windows = append(windows, [2]int{effort.FirstSample, effort.LastSample})
		first, last := samples[effort.FirstSample], samples[effort.LastSample]
		require.NotNil(t, effort.DurationSeconds)
		require.InDelta(t, last.Time.Sub(*first.Time).Seconds(), *effort.DurationSeconds, 1e-9)
		require.Positive(t, effort.DistanceMeters)
	}

	require.Equal(t, expected, windows)
}

func realDefinitions(t *testing.T) map[string]segment.Definition {
	t.Helper()

	result := map[string]segment.Definition{}

	for _, source := range fixtures.Files(t, "segments") {
		definition, err := segment.Decode(t.Context(), filepath.Base(source.File), fixtures.Read(t, source))
		require.NoError(t, err)

		result[source.File] = definition
	}

	return result
}
