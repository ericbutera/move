package models_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/stretchr/testify/require"
)

func TestReportRequestPreparesDefaultsAndLocalInclusiveDates(t *testing.T) {
	t.Parallel()

	request, group, err := (models.ReportRequest{StartDate: "2026-03-08", EndDate: "2026-03-08", Timezone: "America/Detroit", Sports: []string{"mountain_bike", "run"}}).Prepare()
	require.NoError(t, err)
	require.Equal(t, "summary", request.Report)
	require.Equal(t, "moving", request.TimeBasis)
	require.Equal(t, "year", request.Interval)
	require.Equal(t, 1, request.Page)
	require.Equal(t, 23*time.Hour, group.End.Sub(group.Start))
}

func TestReportRequestRejectsInvalidFilters(t *testing.T) {
	t.Parallel()

	cases := []models.ReportRequest{
		{Report: "unknown"},
		{Interval: "week"},
		{TimeBasis: "unknown"},
		{Sports: []string{"MTB"}},
		{Timezone: "invalid"},
		{StartDate: "2026-02-30"},
		{StartDate: "2026-02-02", EndDate: "2026-02-01"},
		{EndDate: "2026-13-01"},
	}
	for _, request := range cases {
		_, _, err := request.Prepare()
		require.ErrorIs(t, err, models.ErrReportFilter)
	}
}
