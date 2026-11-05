package segment_test

import (
	"math"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestYearlyBestsKeepFastestPerYearAndSignedChanges(t *testing.T) {
	t.Parallel()

	var bests segment.YearlyBests

	for _, candidate := range []segment.YearlyBest{
		yearlyEffort(t, "2023-01-01T00:00:00Z", 25.5),
		yearlyEffort(t, "2020-01-01T00:00:00Z", 30.75),
		yearlyEffort(t, "2021-01-01T00:00:00Z", 20.25),
		yearlyEffort(t, "2021-02-01T00:00:00Z", 40),
	} {
		bests.Add(candidate)
	}

	years := bests.Results()
	require.Equal(t, []int{2020, 2021, 2023}, []int{years[0].Year, years[1].Year, years[2].Year})
	require.Nil(t, years[0].ImprovementPreviousSeconds)
	require.Equal(t, new(10.5), years[1].ImprovementPreviousSeconds)
	require.Equal(t, new(-5.25), years[2].ImprovementPreviousSeconds)
	require.InDelta(t, 5.25, years[2].ImprovementFirstSeconds, 1e-9)
	require.Equal(t, years, bests.Results())
}

func TestYearlyBestTiesUseExactStartThenStableID(t *testing.T) {
	t.Parallel()
	early := yearlyEffort(t, "2026-01-01T00:00:00.000000001Z", 30)
	early.EffortID = uuid.MustParse("00000000-0000-0000-0000-000000000001")
	late := early
	late.StartedAt = early.StartedAt.Add(time.Nanosecond)
	same := early
	same.EffortID = uuid.MustParse("00000000-0000-0000-0000-000000000002")

	var bests segment.YearlyBests

	for _, candidate := range []segment.YearlyBest{late, same, early} {
		bests.Add(candidate)
	}

	require.Equal(t, early.EffortID, bests.Results()[0].EffortID)
}

func TestYearlyBestsUseUTCYearsAndRejectMissingOrInvalidTiming(t *testing.T) {
	t.Parallel()
	candidate := yearlyEffort(t, "2025-01-01T00:30:00+01:00", 30)

	var bests segment.YearlyBests

	bests.Add(candidate)

	for _, invalid := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		candidate.DurationSeconds = invalid
		bests.Add(candidate)
	}

	bests.Add(segment.YearlyBest{DurationSeconds: 1})

	require.Len(t, bests.Results(), 1)
	require.Equal(t, 2024, bests.Results()[0].Year)
}

func yearlyEffort(t *testing.T, instant string, seconds float64) segment.YearlyBest {
	t.Helper()

	started, err := time.Parse(time.RFC3339Nano, instant)
	require.NoError(t, err)

	return segment.YearlyBest{EffortID: uuid.New(), StartedAt: started, DurationSeconds: seconds}
}
