package segment_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestPeriodBestsPublishDailyMonthlyWeeklyWinnersAndSavedChanges(t *testing.T) {
	t.Parallel()
	first := yearlyEffort(t, "2026-01-05T12:00:00Z", 40)
	second := yearlyEffort(t, "2026-01-12T12:00:00Z", 30)
	third := yearlyEffort(t, "2026-02-03T12:00:00Z", 20)
	third.Percentile = new(100.0)
	rows := segment.PeriodBests([]segment.YearlyBest{third, first, second, {DurationSeconds: 1}})
	require.Len(t, rows, 8)
	months := periodRows(rows, "month")
	require.Equal(t, second.EffortID, months[0].Best.EffortID)
	require.Equal(t, third.EffortID, months[1].Best.EffortID)
	require.Equal(t, new(10.0), months[1].Best.ImprovementPreviousSeconds)
	require.InDelta(t, 10.0, months[1].Best.ImprovementFirstSeconds, 1e-9)

	weeks := periodRows(rows, "week")
	require.Equal(t, "2026-01-05", weeks[0].PeriodStart.Format(time.DateOnly))
	require.Equal(t, first.EffortID, weeks[0].Best.EffortID)
	require.Nil(t, weeks[0].Best.ImprovementPreviousSeconds)
	require.InDelta(t, 20.0, weeks[2].Best.ImprovementFirstSeconds, 1e-9)

	days := periodRows(rows, "day")
	require.Len(t, days, 3)
	require.Equal(t, new(100.0), days[2].Best.Percentile)
	require.Equal(t, rows, segment.PeriodBests([]segment.YearlyBest{first, second, third}))
}

func TestPeriodBestsUseUTCBoundariesExactTiesAndStableIDs(t *testing.T) {
	t.Parallel()
	early := yearlyEffort(t, "2026-01-01T00:00:00.000000001Z", 20)
	late := early
	late.StartedAt = early.StartedAt.Add(time.Nanosecond)
	late.EffortID = uuid.MustParse("00000000-0000-0000-0000-000000000002")
	early.EffortID = uuid.MustParse("00000000-0000-0000-0000-000000000001")
	rows := segment.PeriodBests([]segment.YearlyBest{late, early})
	require.Len(t, rows, 3)
	require.Equal(t, early.EffortID, rows[0].Best.EffortID)
	require.Equal(t, "2025-12-29", rows[2].PeriodStart.Format(time.DateOnly))

	tied := early
	tied.EffortID = late.EffortID
	require.Equal(t, early.EffortID, segment.PeriodBests([]segment.YearlyBest{tied, early})[0].Best.EffortID)
}

func TestDailyBestsKeepOnlyTheSavedFastestAndUseTheUTCDay(t *testing.T) {
	t.Parallel()
	slow := yearlyEffort(t, "2026-01-01T23:00:00-05:00", 45)
	fast := yearlyEffort(t, "2026-01-02T05:00:00Z", 30)
	rows := periodRows(segment.PeriodBests([]segment.YearlyBest{slow, fast}), "day")
	require.Len(t, rows, 1)
	require.Equal(t, "2026-01-02", rows[0].PeriodStart.Format(time.DateOnly))
	require.Equal(t, fast.EffortID, rows[0].Best.EffortID)
}

func periodRows(rows []segment.PeriodBest, grain string) []segment.PeriodBest {
	result := []segment.PeriodBest{}

	for _, row := range rows {
		if row.Grain == grain {
			result = append(result, row)
		}
	}

	return result
}
