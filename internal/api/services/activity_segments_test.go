package services_test

import (
	"context"
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/pagination"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type segmentRunRepository struct {
	routeRepository

	groups int
	runs   int
}

func (repository *segmentRunRepository) SegmentGroups(_ context.Context, _ uuid.UUID,
	request models.ActivitySegmentsRequest, id uuid.UUID,
) (models.ActivitySegmentGroups, error) {
	repository.groups++

	return models.ActivitySegmentGroups{RecordingID: id, Page: request.Page}, nil
}

func (repository *segmentRunRepository) SegmentRuns(_ context.Context, _ uuid.UUID,
	request models.ActivitySegmentRunsRequest, id uuid.UUID,
) (models.ActivitySegmentRuns, error) {
	repository.runs++

	return models.ActivitySegmentRuns{RecordingID: id, Page: request.Page}, nil
}

func TestActivitySegmentReadsAuthorizeAndRejectReplacedPages(t *testing.T) {
	t.Parallel()

	owner, id, recordingID := uuid.New(), uuid.New(), uuid.New()
	repository := &segmentRunRepository{recordingID: recordingID}
	service := services.NewActivities(repository)
	request := models.ActivitySegmentsRequest{ID: id, Page: 2, RecordingID: recordingID.String()}
	groups, err := service.SegmentGroups(t.Context(), owner, request)
	require.NoError(t, err)
	runs, err := service.SegmentRuns(t.Context(), owner,
		models.ActivitySegmentRunsRequest{ActivitySegmentsRequest: request})
	require.NoError(t, err)
	require.Equal(t, recordingID, groups.RecordingID)
	require.Equal(t, 2, runs.Page)
	require.Equal(t, owner, repository.owner)
	repository.recordingID = uuid.New()
	_, err = service.SegmentGroups(t.Context(), owner, request)
	require.ErrorIs(t, err, pagination.ErrInvalidCursor)
	_, err = service.SegmentRuns(t.Context(), owner, models.ActivitySegmentRunsRequest{ActivitySegmentsRequest: request})
	require.ErrorIs(t, err, pagination.ErrInvalidCursor)
	require.Equal(t, [2]int{1, 1}, [2]int{repository.groups, repository.runs})
}
