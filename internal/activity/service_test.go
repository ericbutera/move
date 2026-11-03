package activity_test

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type pageRepository struct {
	activity.ReadRepository

	owner   uuid.UUID
	request activity.ListRequest
	rows    []activity.Saved
	calls   int
}

func (repository *pageRepository) FindPage(_ context.Context, owner uuid.UUID, request activity.ListRequest,
) ([]activity.Saved, error) {
	repository.owner, repository.request = owner, request
	repository.calls++

	return repository.rows, nil
}

func pageRows() []activity.Saved {
	return []activity.Saved{
		{ID: uuid.MustParse("00000000-0000-4000-8000-000000000002")},
		{ID: uuid.MustParse("00000000-0000-4000-8000-000000000001")},
	}
}

func TestListServicePreparesSelectionAndBuildsThePage(t *testing.T) {
	t.Parallel()

	owner := uuid.New()
	repository := &pageRepository{rows: pageRows()}
	page, err := activity.NewService(repository).List(t.Context(), owner,
		activity.PageRequest{Limit: 1, Sport: activity.SportMountainBike})
	require.NoError(t, err)
	require.Len(t, page.Activities, 1)
	require.NotNil(t, page.NextCursor)
	require.Equal(t, owner, repository.owner)
	require.Equal(t, activity.SportMountainBike, repository.request.Sport())
	require.Equal(t, 2, repository.request.FetchLimit())
	require.Equal(t, 1, repository.calls)

	_, err = activity.NewService(repository).List(t.Context(), owner,
		activity.PageRequest{Limit: 1, Sport: activity.SportRoadRide, Cursor: *page.NextCursor})
	require.ErrorIs(t, err, activity.ErrInvalidCursor)
	require.Equal(t, 1, repository.calls, "invalid selection must not reach storage")
}

type routeRepository struct {
	activity.ReadRepository

	owner, activityID, recordingID, readID uuid.UUID
	accessErr                              error
	selectionCalls, routeCalls             int
}

func (repository *routeRepository) SelectedRecording(_ context.Context, owner, id uuid.UUID) (uuid.UUID, error) {
	repository.owner, repository.activityID = owner, id
	repository.selectionCalls++

	return repository.recordingID, repository.accessErr
}

func (repository *routeRepository) RouteParts(_ context.Context, id uuid.UUID) (activity.Route, error) {
	repository.readID = id
	repository.routeCalls++

	return activity.Route{Parts: []activity.RoutePart{}}, nil
}

func TestRouteServiceChecksOwnershipOnceBeforeReadingSelectedParts(t *testing.T) {
	t.Parallel()

	owner, id, recordingID := uuid.New(), uuid.New(), uuid.New()
	repository := &routeRepository{recordingID: recordingID}
	_, err := activity.NewService(repository).Route(t.Context(), owner, id)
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
	_, err := activity.NewService(repository).Route(t.Context(), uuid.New(), uuid.New())
	require.ErrorIs(t, err, activity.ErrNotFound)
	require.Equal(t, 1, repository.selectionCalls)
	require.Zero(t, repository.routeCalls)
}
