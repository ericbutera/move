package reports_test

import (
	"encoding/csv"
	"strings"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/reports"
	"github.com/stretchr/testify/require"
)

func grouping() reports.Grouping {
	return reports.Grouping{Report: "summary", Interval: "year", TimeBasis: "moving", Location: time.UTC}
}

func entry(date string) reports.Entry {
	instant, _ := time.Parse(time.RFC3339, date)

	return reports.Entry{Title: "Ride", Sport: activity.SportMountainBike, StartedAt: &instant, Distance: new(1609.344), Ascent: new(30.48), Moving: new(3600.0), Timer: new(3900.0), Elapsed: new(4200.0), AverageHR: new(120.0), MaxHR: new(170.0)}
}

func TestAggregateUsesKnownMetricsAndYearlyTotals(t *testing.T) {
	t.Parallel()

	first := entry("2025-06-01T12:00:00Z")
	second := entry("2025-06-02T12:00:00Z")
	second.Distance, second.AverageHR, second.MaxHR, second.Moving = nil, nil, nil, nil
	third := entry("2026-01-01T12:00:00Z")
	third.AverageHR, third.MaxHR = new(150.0), new(190.0)
	result, err := reports.Aggregate([]reports.Entry{first, second, third, {}}, grouping())
	require.NoError(t, err)
	require.Equal(t, 3, result.Totals.Activities)
	require.Equal(t, 1, result.Undated)
	require.InDelta(t, 3218.688, *result.Totals.Distance.Value, 0.001)
	require.InDelta(t, 1609.344, *result.Totals.AverageDistance.Value, 0.001)
	require.Equal(t, 2, result.Totals.AverageDistance.Known)
	require.InDelta(t, 7200, *result.Totals.Time.Value, 0.001)
	require.InDelta(t, 135, *result.Totals.AverageHR.Value, 0.001)
	require.InDelta(t, 190, *result.Totals.MaxHR.Value, 0.001)
	require.Len(t, result.Years, 2)
	require.Equal(t, 2025, result.Years[0].Year)
	require.Equal(t, 2, result.Years[0].Activities)
	require.InDelta(t, 91.44, *result.Totals.Ascent.Value, 0.001)
}

func TestMissingMetricsRemainNullAndZerosRemainKnown(t *testing.T) {
	t.Parallel()

	value := entry("2026-02-01T12:00:00Z")
	value.Distance, value.AverageHR, value.MaxHR, value.Ascent = nil, nil, nil, new(0.0)
	result, err := reports.Aggregate([]reports.Entry{value}, grouping())
	require.NoError(t, err)
	require.Nil(t, result.Totals.Distance.Value)
	require.Nil(t, result.Totals.AverageDistance.Value)
	require.Nil(t, result.Totals.AverageHR.Value)
	require.Nil(t, result.Totals.MaxHR.Value)
	require.Equal(t, 1, result.Totals.Ascent.Known)
	require.Zero(t, *result.Totals.Ascent.Value)
	require.Nil(t, result.Points[0].Values["mountain_bike"])
}

func TestCalendarTimezoneAndEmptyPeriods(t *testing.T) {
	t.Parallel()

	group := grouping()
	location, err := time.LoadLocation("America/Detroit")
	require.NoError(t, err)

	group.Location, group.Interval = location, "month"
	group.Start = time.Date(2025, time.December, 1, 0, 0, 0, 0, location)
	group.End = time.Date(2026, time.March, 1, 0, 0, 0, 0, location)
	result, err := reports.Aggregate([]reports.Entry{entry("2026-01-01T01:00:00Z")}, group)
	require.NoError(t, err)
	require.Equal(t, 2025, result.Years[0].Year)
	require.Len(t, result.Points, 3)
	require.Zero(t, *result.Points[1].Values["mountain_bike"])

	group.Report = "average-heart-rate"
	result, err = reports.Aggregate([]reports.Entry{entry("2026-01-01T01:00:00Z")}, group)
	require.NoError(t, err)
	require.Nil(t, result.Points[1].Values["mountain_bike"])
}

func TestTimeBasisAndReportMetrics(t *testing.T) {
	t.Parallel()

	for _, basis := range []string{"moving", "timer", "elapsed"} {
		group := grouping()
		group.TimeBasis = basis
		value := entry("2026-01-01T12:00:00Z")
		result, err := reports.Aggregate([]reports.Entry{value}, group)
		require.NoError(t, err)
		require.Equal(t, value.Duration(basis), result.Totals.Time.Value)

		for _, report := range []string{"average-heart-rate", "max-heart-rate", "total-activity-time", "total-distance", "total-ascent", "cycling-activities"} {
			require.NotNil(t, result.Totals.Metric(report).Value)
		}
	}
}

func TestChartLimitNeverReturnsPartialResults(t *testing.T) {
	t.Parallel()

	group := grouping()
	group.Interval, group.Start, group.End = "day", time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	_, err := reports.Aggregate(nil, group)
	require.ErrorIs(t, err, reports.ErrBuckets)
}

func TestCSVExportsAllEntriesAndProtectsFormulaTitles(t *testing.T) {
	t.Parallel()

	value := entry("2026-01-01T12:00:00Z")
	value.Title = " =HYPERLINK(\"bad\")"
	group := grouping()
	result, err := reports.Aggregate([]reports.Entry{value}, group)
	require.NoError(t, err)

	for _, report := range []string{"summary", "total-distance"} {
		group.Report = report
		data, err := reports.CSV([]reports.Entry{value}, result, group)
		require.NoError(t, err)

		reader := csv.NewReader(strings.NewReader(string(data)))
		reader.FieldsPerRecord = -1
		rows, err := reader.ReadAll()
		require.NoError(t, err)
		require.Contains(t, string(data), "1609.344")
		require.Len(t, rows, 4)

		if report != "summary" {
			require.Equal(t, "'"+value.Title, rows[3][1])
		}
	}
}
