package segment_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestSplitBestsCombineSectionsAndSaveEveryEffortGap(t *testing.T) {
	t.Parallel()
	first, second := splitAttempt(1, []float64{2, 5, 2, 5, 2}), splitAttempt(2, []float64{4, 1, 4, 1, 4})
	result := segment.BestSplits([]segment.SplitAttempt{second, first}, 5)
	require.Equal(t, new(8.0), result.TheoreticalSeconds)
	require.Equal(t, new(second.ID), result.ReferenceID)
	require.Equal(t, new(6.0), result.Attempts[0].AvailableSeconds)
	require.Equal(t, new(8.0), result.Attempts[1].AvailableSeconds)
	require.Len(t, result.Bests, 10)
	require.Equal(t, first.ID, result.Bests[0].Effort.ID)
	require.Nil(t, first.Splits[0].AvailableSeconds)
}

func TestSplitBestsExcludeIncompleteSetsAndKeepDeterministicTies(t *testing.T) {
	t.Parallel()
	first := splitAttempt(1, []float64{2, 2, 2, 2, 2})
	tie := splitAttempt(2, []float64{2, 2, 2, 2, 2})
	broken := splitAttempt(3, []float64{2, 2, 2, 2, 2})
	broken.Splits = broken.Splits[:4]
	result := segment.BestSplits([]segment.SplitAttempt{tie, broken, first}, 5)
	require.Len(t, result.Attempts, 2)
	require.Equal(t, first.ID, result.Bests[0].Effort.ID)
	require.Equal(t, new(0.0), result.Attempts[0].AvailableSeconds)
	empty := segment.BestSplits([]segment.SplitAttempt{broken}, 5)
	require.Nil(t, empty.TheoreticalSeconds)
	require.Nil(t, empty.ReferenceID)
}

func splitAttempt(seed byte, seconds []float64) segment.SplitAttempt {
	id := uuid.UUID{}
	id[15] = seed
	result := segment.SplitAttempt{SplitEffort: segment.SplitEffort{ID: id, StartedAt: new(time.Date(2026, 1, int(seed), 0, 0, 0, 0, time.UTC))}, Count: len(seconds)}
	for index, value := range seconds {
		result.DurationSeconds += value
		result.Splits = append(result.Splits, segment.EffortSplit{Count: len(seconds), Section: index + 1, Seconds: value, DistanceMeters: 100, AverageSpeed: 100 / value})
	}
	return result
}
