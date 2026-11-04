package services_test

import (
	"bytes"
	"context"
	"io"
	"os"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type segmentStorage struct {
	services.SegmentRepository

	owner       uuid.UUID
	deletedID   uuid.UUID
	deleteError error
	definition  segment.Definition
}

func (storage *segmentStorage) Create(_ context.Context, owner uuid.UUID,
	value segment.Definition,
) (segment.SavedSegment, error) {
	storage.owner, storage.definition = owner, value

	return value.SavedSegment, nil
}

type segmentOriginals struct {
	owner uuid.UUID
	bytes []byte
}

func (storage *segmentOriginals) WriteArtifact(_ context.Context, owner uuid.UUID, _ string,
	produce func(io.Writer) error,
) (activity.ObjectReference, error) {
	storage.owner = owner

	writer := &bytes.Buffer{}
	if err := produce(writer); err != nil {
		return activity.ObjectReference{}, err
	}

	storage.bytes = writer.Bytes()

	return activity.ObjectReference{URI: "file:///retained-route", SHA256: "original-hash"}, nil
}

func TestSegmentUploadRetainsExactOriginalAndSavesDefinition(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile("../../segment/testdata/route.gpx")
	require.NoError(t, err)

	repository, originals := &segmentStorage{}, &segmentOriginals{}
	owner := uuid.New()
	service := services.NewSegments(repository, originals, &segmentQueue{})
	saved, err := service.Upload(t.Context(), owner, models.SegmentUploadRequest{Filename: "route.gpx", RawBody: data})
	require.NoError(t, err)
	require.Equal(t, "Connector", saved.Title)
	require.Equal(t, owner, repository.owner)
	require.Equal(t, owner, originals.owner)
	require.Equal(t, data, originals.bytes)
	require.Equal(t, "file:///retained-route", repository.definition.SourceURI)
	require.Len(t, repository.definition.Points, 3)

	originals.bytes = nil
	_, err = service.Upload(t.Context(), owner, models.SegmentUploadRequest{Filename: "route.gpx", RawBody: []byte("bad")})
	require.ErrorIs(t, err, segment.ErrInvalid)
	require.Empty(t, originals.bytes)
}

type segmentQueue struct {
	refreshes int
	owner, id uuid.UUID
	err       error
}

func (queue *segmentQueue) RebuildSegments(_ context.Context, owner, id uuid.UUID) error {
	queue.owner, queue.id = owner, id

	return queue.err
}

func TestSegmentUploadRequiresHistoricalMatchingToBeEnqueued(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile("../../segment/testdata/route.gpx")
	require.NoError(t, err)

	repository, originals := &segmentStorage{}, &segmentOriginals{}
	queue := &segmentQueue{err: io.ErrUnexpectedEOF}
	service := services.NewSegments(repository, originals, queue)
	owner := uuid.New()
	_, err = service.Upload(t.Context(), owner, models.SegmentUploadRequest{Filename: "route.gpx", RawBody: data})
	require.ErrorIs(t, err, io.ErrUnexpectedEOF)
	require.Equal(t, owner, queue.owner)
	queue.err = nil
	_, err = service.Upload(t.Context(), owner, models.SegmentUploadRequest{Filename: "route.gpx", RawBody: data})
	require.NoError(t, err)
	require.Equal(t, repository.definition.ID, queue.id)
}

func (queue *segmentQueue) RefreshActivityAchievements(_ context.Context, owner uuid.UUID) error {
	queue.owner = owner
	queue.refreshes++

	return queue.err
}

func (storage *segmentStorage) Delete(_ context.Context, owner, id uuid.UUID) error {
	storage.owner, storage.deletedID = owner, id

	return storage.deleteError
}

func TestSegmentDeletionSchedulesActivitySummaryPublication(t *testing.T) {
	t.Parallel()

	for _, failure := range []string{"none", "delete", "enqueue"} {
		t.Run(failure, func(t *testing.T) {
			t.Parallel()

			repository, queue := &segmentStorage{}, &segmentQueue{}
			if failure == "delete" {
				repository.deleteError = segment.ErrNotFound
			}

			if failure == "enqueue" {
				queue.err = io.ErrUnexpectedEOF
			}

			owner, id := uuid.New(), uuid.New()
			err := services.NewSegments(repository, nil, queue).Delete(t.Context(), owner, id)
			require.Equal(t, failure != "none", err != nil)
			require.Equal(t, owner, repository.owner)
			require.Equal(t, id, repository.deletedID)
			require.Equal(t, map[bool]int{true: 0, false: 1}[failure == "delete"], queue.refreshes)
		})
	}
}
