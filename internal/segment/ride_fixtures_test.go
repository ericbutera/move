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

					efforts := segment.Match(definition, observations)
					assertRequiredWindows(t, expected[source.File][name], efforts, samples)

					if source.File == "rides/Lumberjack_100.fit" || source.File == "rides/Marquette_South_II.gpx" || source.File == "rides/Palmer.fit" {
						require.Empty(t, efforts, "reviewed geographically unrelated route")
					}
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

	require.Equal(t, expected, matchedWindows(t, efforts, samples))
}

func matchedWindows(t *testing.T, efforts []segment.Effort, samples []activity.Sample) [][2]int {
	t.Helper()

	windows := make([][2]int, 0, len(efforts))
	for _, effort := range efforts {
		windows = append(windows, [2]int{effort.FirstSample, effort.LastSample})
		first, last := samples[effort.FirstSample], samples[effort.LastSample]
		require.NotNil(t, effort.DurationSeconds)
		require.InDelta(t, last.Time.Sub(*first.Time).Seconds(), *effort.DurationSeconds, 1e-9)
		require.Positive(t, effort.DistanceMeters)
	}

	return windows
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

func TestChickenlegRetainsBothOwnerConfirmedMinusGEfforts(t *testing.T) {
	t.Parallel()

	var samples []activity.Sample

	for _, source := range fixtures.Files(t, "rides") {
		if source.File == "rides/chickenleg_5.fit" {
			samples = rideSamples(t, source)
		}
	}

	require.NotEmpty(t, samples)
	observations, err := segment.Observations(samples, recording.ProjectSamples(samples))
	require.NoError(t, err)
	efforts := segment.Match(realDefinitions(t)["segments/Segment - -g.gpx"], observations)
	assertMatchedWindows(t, [][2]int{{6526, 6641}, {16762, 16858}}, efforts, samples)
	require.InDelta(t, 115, *efforts[0].DurationSeconds, 1e-9)
	require.InDelta(t, 96, *efforts[1].DurationSeconds, 1e-9)
}

// The earlier strict matcher classified unknown pairs as empty. Those absences
// cannot be negative labels for a matcher intended to recover historical routes.
func assertRequiredWindows(t *testing.T, expected [][2]int, efforts []segment.Effort, samples []activity.Sample) {
	t.Helper()

	windows := matchedWindows(t, efforts, samples)

	for _, window := range expected {
		require.Contains(t, windows, window, "previously verified positive traversal must remain")
	}
}
