package segment_test

import (
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/testutil/fixtures"
	"github.com/stretchr/testify/require"
)

func TestOwnerEffortReferencesPinAvailableNativeWindows(t *testing.T) {
	t.Parallel()

	sources := map[string]fixtures.Fixture{}

	for _, source := range fixtures.Files(t, "rides") {
		sources[source.File] = source
	}

	definitions := realDefinitions(t)
	linked := 0

	for _, reference := range fixtures.SegmentEffortReferences(t).Segments {
		for _, effort := range reference.Efforts {
			if effort.NativeWindow == nil {
				continue
			}

			linked++

			require.Contains(t, definitions, reference.DefinitionFixture)

			source, found := sources[effort.NativeWindow.File]
			require.True(t, found)
			t.Run(reference.Key+"/"+effort.ActivityID+"/"+strconv.Itoa(effort.ElapsedSeconds), func(t *testing.T) {
				t.Parallel()
				assertOwnerReferenceWindow(t, source, effort)
				assertRequiredOwnerMatch(t, definitions[reference.DefinitionFixture], source, effort)
			})
		}
	}

	require.Equal(t, 7, linked)
}

func assertOwnerReferenceWindow(t *testing.T, source fixtures.Fixture, effort fixtures.EffortReference) {
	t.Helper()

	samples := rideSamples(t, source)
	window := effort.NativeWindow
	require.GreaterOrEqual(t, window.FirstSample, 0)
	require.Greater(t, window.LastSample, window.FirstSample)
	require.Less(t, window.LastSample, len(samples))
	first, last := samples[window.FirstSample], samples[window.LastSample]
	require.NotNil(t, first.Time)
	require.NotNil(t, last.Time)
	require.NotNil(t, source.Offset)
	require.Equal(t, effort.Date, first.Time.In(time.FixedZone("recording", *source.Offset)).Format(time.DateOnly))
	require.InDelta(t, effort.ElapsedSeconds, last.Time.Sub(*first.Time).Seconds(), 1e-9)

	observations, err := segment.Observations(samples, recording.ProjectSamples(samples))
	require.NoError(t, err)
	require.True(t, slices.ContainsFunc(observations, func(point segment.Observation) bool { return point.Sample == window.FirstSample }))
	require.True(t, slices.ContainsFunc(observations, func(point segment.Observation) bool { return point.Sample == window.LastSample }))
}

func TestCriticalFBombOutReferenceRetainsItsSupportedNativeMatch(t *testing.T) {
	t.Parallel()

	source := fixtures.Fixture{}

	for _, candidate := range fixtures.Files(t, "rides") {
		if candidate.File == "rides/unmarked_01.fit" {
			source = candidate
		}
	}

	require.NotEmpty(t, source.File)

	var expected fixtures.EffortReference

	for _, reference := range fixtures.SegmentEffortReferences(t).Segments {
		if reference.Key != "f_bomb_out" {
			continue
		}

		require.True(t, reference.Critical)

		for _, effort := range reference.Efforts {
			if effort.NativeWindow != nil {
				expected = effort
			}
		}
	}

	require.NotNil(t, expected.NativeWindow)

	assertRequiredOwnerMatch(t, realDefinitions(t)["segments/Segment - F-BOMB OUT.gpx"], source, expected)
}

func assertRequiredOwnerMatch(t *testing.T, definition segment.Definition, source fixtures.Fixture, expected fixtures.EffortReference) {
	t.Helper()
	samples := rideSamples(t, source)
	observations, err := segment.Observations(samples, recording.ProjectSamples(samples))
	require.NoError(t, err)

	efforts := segment.Match(definition, observations)
	index := slices.IndexFunc(efforts, func(effort segment.Effort) bool {
		return effort.FirstSample == expected.NativeWindow.FirstSample && effort.LastSample == expected.NativeWindow.LastSample
	})
	require.NotEqual(t, -1, index, "required historical effort")
	require.NotNil(t, efforts[index].DurationSeconds)
	require.InDelta(t, expected.ElapsedSeconds, *efforts[index].DurationSeconds, 1e-9)
}
