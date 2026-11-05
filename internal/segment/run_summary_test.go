package segment_test

import (
	"testing"

	"github.com/ericbutera/move/internal/segment"
	"github.com/stretchr/testify/require"
)

func TestRunSummaryUsesAllRunsAndStableSourceOrderForTies(t *testing.T) {
	t.Parallel()

	efforts := []segment.Effort{
		{DurationSeconds: new(100.0), MaxHeartRateBPM: new(120.0)},
		{DurationSeconds: new(90.0), MaxHeartRateBPM: new(175.0)},
		{DurationSeconds: new(90.0), MaxHeartRateBPM: new(150.0)},
	}
	require.Equal(t, segment.RunSummary{BestIndex: new(1), PeakHeartRateBPM: new(175.0), Trend: new(segment.TrendFaster)},
		segment.SummarizeRuns(efforts))
}

func TestRunSummaryDoesNotFabricateTimingOrMissingSensors(t *testing.T) {
	t.Parallel()
	require.Equal(t, segment.RunSummary{}, segment.SummarizeRuns(nil))
	require.Equal(t, segment.RunSummary{PeakHeartRateBPM: new(0.0)},
		segment.SummarizeRuns([]segment.Effort{{MaxHeartRateBPM: new(0.0)}, {}}))
	require.Nil(t, segment.SummarizeRuns([]segment.Effort{{}, {DurationSeconds: new(10.0)}}).Trend)
}

func TestRunTrendUsesBikeMinimumAndRelativeThresholds(t *testing.T) {
	t.Parallel()

	for _, input := range []struct {
		first, last float64
		trend       string
	}{
		{100, 92, segment.TrendFaster},
		{100, 108, segment.TrendSlower},
		{100, 107.99, segment.TrendSteady},
		{1000, 970, segment.TrendFaster},
		{1000, 1029.99, segment.TrendSteady},
		{1000, 1030, segment.TrendSlower},
	} {
		result := segment.SummarizeRuns([]segment.Effort{
			{DurationSeconds: new(input.first)}, {DurationSeconds: new(input.last)},
		})
		require.Equal(t, new(input.trend), result.Trend)
	}
}
