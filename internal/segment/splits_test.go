package segment_test

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/recording"
	"github.com/ericbutera/move/internal/segment"
	"github.com/stretchr/testify/require"
)

func TestSplitsInterpolateDistanceAndConserveStationaryTime(t *testing.T) {
	t.Parallel()

	points := []segment.EffortPoint{
		{Progress: 0, ElapsedSeconds: 0},
		{Progress: 0.4, ElapsedSeconds: 5.5},
		{Progress: 0.4, ElapsedSeconds: 8.5},
		{Progress: 1, ElapsedSeconds: 20.5},
	}
	splits := segment.EffortSplits(points, 1000)
	require.Len(t, splits, 35)
	require.InDeltaSlice(t, []float64{2.75, 2.75, 7, 4, 4}, splitTimes(splits, 5), 0.000001)

	for _, count := range segment.SupportedSplitCounts() {
		total := 0.0
		for _, seconds := range splitTimes(splits, count) {
			total += seconds
		}

		require.InDelta(t, 20.5, total, 0.000001)
	}
}

func TestSplitsRejectBrokenOrAmbiguousProgress(t *testing.T) {
	t.Parallel()

	base := []segment.EffortPoint{{Progress: 0}, {Progress: 0.5, ElapsedSeconds: 10}, {Progress: 1, ElapsedSeconds: 20}}

	invalid := []segment.EffortPoint{
		{Progress: 0.5, ElapsedSeconds: 10, Break: true},
		{Progress: -0.1, ElapsedSeconds: 10},
		{Progress: 0.5, ElapsedSeconds: 0},
		{Progress: math.NaN(), ElapsedSeconds: 10},
	}
	for _, middle := range invalid {
		points := slices.Clone(base)
		points[1] = middle
		require.Empty(t, segment.EffortSplits(points, 1000))
	}

	require.Empty(t, segment.EffortSplits(base, 0))
	require.Empty(t, segment.EffortSplits(nil, 1000))
}

func TestEffortAnalysisCalculatesSplitsBeforePlaybackReduction(t *testing.T) {
	t.Parallel()

	samples := effortSamples(4002)
	samples[201].Time = new(samples[201].Time.Add(750 * time.Millisecond))
	analysis, err := segment.AnalyzeEffort(samples, recording.ProjectSamples(samples), segment.Effort{
		LastSample: 4001, DistanceMeters: 4001, DurationSeconds: new(4001.0),
	})
	require.NoError(t, err)
	require.Len(t, analysis.Points, segment.MaxEffortPoints)
	require.InDelta(t, 200.0875, splitTimes(analysis.Splits, 20)[0], 0.000001)
	require.NotEqual(t, splitTimes(analysis.Splits, 20), splitTimes(segment.EffortSplits(analysis.Points, 4001), 20))
}

func splitTimes(splits []segment.EffortSplit, count int) []float64 {
	result := []float64{}

	for _, split := range splits {
		if split.Count == count {
			result = append(result, split.Seconds)
		}
	}

	return result
}
