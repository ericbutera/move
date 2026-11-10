package services_test

import (
	"context"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/ericbutera/move/internal/reports"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type reportRepository struct {
	owner    uuid.UUID
	received *models.ReportRequest
	failure  error
}

func (repository reportRepository) Entries(_ context.Context, owner uuid.UUID, request models.ReportRequest) ([]reports.Entry, error) {
	if owner != repository.owner {
		return nil, reports.ErrUnavailable
	}

	*repository.received = request
	entries := make([]reports.Entry, 25)

	instant := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	for index := range entries {
		entries[index] = reports.Entry{ID: uuid.New(), Title: "Ride", StartedAt: &instant, Distance: new(1000.0)}
	}

	return entries, repository.failure
}

func TestReportsAggregateCompleteSelectionBeforePagingAndExportAll(t *testing.T) {
	t.Parallel()

	owner := uuid.New()

	var received models.ReportRequest

	service := services.NewReports(reportRepository{owner: owner, received: &received})
	request := models.ReportRequest{Report: "total-distance", Page: 2, PerPage: 20}
	result, err := service.Read(t.Context(), owner, request)
	require.NoError(t, err)
	require.Equal(t, 25, result.Totals.Activities)
	require.InDelta(t, 25000, *result.Totals.Distance.Value, 0.001)
	require.Len(t, result.Entries, 5)
	require.Equal(t, 2, result.TotalPages)
	require.Equal(t, "moving", received.TimeBasis)
	exported, err := service.Export(t.Context(), owner, request)
	require.NoError(t, err)
	require.Equal(t, 25, countCSVActivities(string(exported)))
	_, err = service.Read(t.Context(), uuid.New(), request)
	require.ErrorIs(t, err, reports.ErrUnavailable)
}

func countCSVActivities(data string) int {
	count := 0

	for _, char := range data {
		if char == '\n' {
			count++
		}
	}

	return count - 3
}

func TestReportsPropagateInvalidFiltersAndRepositoryErrors(t *testing.T) {
	t.Parallel()

	owner := uuid.New()

	var received models.ReportRequest

	service := services.NewReports(reportRepository{owner: owner, received: &received, failure: reports.ErrLimit})
	_, err := service.Read(t.Context(), owner, models.ReportRequest{})
	require.ErrorIs(t, err, reports.ErrLimit)
	_, err = service.Export(t.Context(), owner, models.ReportRequest{Report: "invalid"})
	require.ErrorIs(t, err, models.ErrReportFilter)
}
