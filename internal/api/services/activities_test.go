package services_test

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type pageRepository struct {
	services.ActivityRepository

	owner   uuid.UUID
	request models.ActivityListRequest
	rows    []activity.Saved
	calls   int
}

func (repository *pageRepository) FindPage(_ context.Context, owner uuid.UUID, request models.ActivityListRequest,
) ([]activity.Saved, error) {
	repository.owner, repository.request = owner, request
	repository.calls++

	return repository.rows, nil
}

func (repository *pageRepository) Count(_ context.Context, _ uuid.UUID, _ models.ActivityListRequest) (int, error) {
	return len(repository.rows), nil
}

func pageRows() []activity.Saved {
	return []activity.Saved{
		{ID: uuid.MustParse("00000000-0000-4000-8000-000000000002")},
		{ID: uuid.MustParse("00000000-0000-4000-8000-000000000001")},
	}
}

func TestListServicePassesOwnerAndRequestToStorage(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	query := models.ActivityListRequest{Page: 1, PerPage: 1, Sport: models.SportFilter(activity.SportMountainBike)}
	repository := &pageRepository{rows: pageRows()}
	rows, err := services.NewActivities(repository).List(t.Context(), owner, query)
	require.NoError(t, err)
	require.Equal(t, repository.rows, rows.Activities)
	require.Equal(t, len(repository.rows), rows.Total)
	require.Equal(t, 1, rows.Page)
	require.Equal(t, owner, repository.owner)
	require.Equal(t, query, repository.request)
	require.Equal(t, 1, repository.calls)
}

type routeRepository struct {
	services.ActivityRepository

	owner, activityID, recordingID, readID uuid.UUID
	accessErr                              error
	selectionCalls, routeCalls             int
	analysisData                           *models.ActivityAnalysis
	analysisCalls                          int
	analysisRequest                        models.AnalysisRequest
}

func (repository *routeRepository) SelectedRecording(_ context.Context, owner, id uuid.UUID) (uuid.UUID, error) {
	repository.owner, repository.activityID = owner, id
	repository.selectionCalls++

	return repository.recordingID, repository.accessErr
}

func (repository *routeRepository) Analysis(_ context.Context, _ uuid.UUID,
	request models.AnalysisRequest, id uuid.UUID,
) (models.ActivityAnalysis, error) {
	repository.analysisCalls++

	repository.analysisRequest = request
	if repository.analysisData != nil {
		return *repository.analysisData, nil
	}

	return models.EmptyActivityAnalysis(id), nil
}

func (repository *routeRepository) RouteParts(_ context.Context, id uuid.UUID) (activity.Route, error) {
	repository.readID = id
	repository.routeCalls++

	return activity.NewRouteDisplay(0, 0), nil
}

func TestRouteServiceChecksOwnershipOnceBeforeReadingSelectedParts(t *testing.T) {
	t.Parallel()

	owner, id, recordingID := uuid.New(), uuid.New(), uuid.New()
	repository := &routeRepository{recordingID: recordingID}
	_, err := services.NewActivities(repository).Route(t.Context(), owner, id)
	require.NoError(t, err)
	require.Equal(t, owner, repository.owner)
	require.Equal(t, id, repository.activityID)
	require.Equal(t, recordingID, repository.readID)
	require.Equal(t, 1, repository.selectionCalls)
	require.Equal(t, 1, repository.routeCalls)
}

func TestRouteServiceDoesNotReadGeometryWhenAccessIsDenied(t *testing.T) {
	t.Parallel()

	repository := &routeRepository{accessErr: activity.ErrNotFound}
	_, err := services.NewActivities(repository).Route(t.Context(), uuid.New(), uuid.New())
	require.ErrorIs(t, err, activity.ErrNotFound)
	require.Equal(t, 1, repository.selectionCalls)
	require.Zero(t, repository.routeCalls)
}
