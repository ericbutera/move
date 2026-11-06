package services_test

import (
	"errors"
	"io"
	"os"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestDuplicateCompletedSegmentUploadPreservesResultsWithoutRebuilding(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile("../../segment/testdata/route.gpx")
	require.NoError(t, err)

	saved := segment.SavedSegment{ID: uuid.New(), Title: "Edited", ProcessingStatus: segment.ProcessingReady}
	repository, queue := &segmentStorage{saved: saved}, &segmentQueue{}
	actual, err := services.NewSegments(repository, &segmentOriginals{}, queue).Upload(t.Context(), uuid.New(),
		models.SegmentUploadRequest{Filename: "route.gpx", RawBody: data})
	require.NoError(t, err)
	require.Equal(t, saved, actual)
	require.Zero(t, queue.rebuilds)
}

func TestExplicitSegmentRebuildAuthorizesAndRetainsSavedStatus(t *testing.T) {
	t.Parallel()

	for _, failure := range []error{nil, segment.ErrNotFound, io.ErrUnexpectedEOF} {
		repository := &segmentStorage{saved: segment.SavedSegment{
			ID: uuid.New(), CreatedAt: time.Now(), ProcessingStatus: segment.ProcessingReady,
		}}
		queue := &segmentQueue{}

		if errors.Is(failure, segment.ErrNotFound) {
			repository.readError = failure
		} else {
			queue.err = failure
		}

		owner := uuid.New()
		actual, err := services.NewSegments(repository, nil, queue).Rebuild(t.Context(), owner, repository.saved.ID)
		require.ErrorIs(t, err, failure)

		if errors.Is(failure, segment.ErrNotFound) {
			require.Zero(t, queue.rebuilds)
		} else {
			expected := repository.saved.Reference(owner)
			expected.Rematch = true
			require.Equal(t, expected, queue.reference)
		}

		if failure == nil {
			require.Equal(t, repository.saved, actual)
		}
	}
}

func TestSharedSegmentReadsNeverAuthorizeManagement(t *testing.T) {
	t.Parallel()

	owner, id := uuid.New(), uuid.New()
	repository := &segmentStorage{saved: segment.SavedSegment{ID: id, CanManage: new(false)}}
	queue := &segmentQueue{}
	service := services.NewSegments(repository, nil, queue)
	saved, err := service.Get(t.Context(), owner, id)
	require.NoError(t, err)
	require.False(t, *saved.CanManage)

	_, err = service.Rebuild(t.Context(), owner, id)
	require.ErrorIs(t, err, segment.ErrNotFound)
	require.ErrorIs(t, service.Delete(t.Context(), owner, id), segment.ErrImmutable)
	require.Zero(t, queue.rebuilds)
	require.Zero(t, queue.deletions)
}
