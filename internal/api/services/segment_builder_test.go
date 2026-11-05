package services_test

import (
	"context"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type cropStorage struct {
	segmentStorage
	request models.CreateSegmentFromActivityRequest
	origin  segment.BuilderSource
}

func (storage *cropStorage) Crop(_ context.Context, owner uuid.UUID, request models.CreateSegmentFromActivityRequest) ([]segment.BuilderPoint, error) {
	storage.owner, storage.request = owner, request
	return []segment.BuilderPoint{{SampleNo: 2, Latitude: 45, Longitude: -85}, {SampleNo: 9, Latitude: 45.001, Longitude: -85.001}}, nil
}

func TestCreateSegmentUsesExistingRetentionAndPublication(t *testing.T) {
	t.Parallel()
	repository, originals, queue := &cropStorage{}, &segmentOriginals{}, &segmentQueue{}
	owner := uuid.New()
	request := models.CreateSegmentFromActivityRequest{ID: uuid.New(), Body: models.SegmentCrop{Title: " Pine & Oak ", RecordingID: uuid.New(), SHA256: strings.Repeat("a", 64), FirstSample: 2, LastSample: 9}}
	saved, err := services.NewSegments(repository, originals, queue).CreateFromActivity(t.Context(), owner, request)
	require.NoError(t, err)
	require.Equal(t, "Pine & Oak", saved.Title)
	require.Equal(t, owner, originals.owner)
	require.Contains(t, string(originals.bytes), "Pine &amp; Oak")
	require.Equal(t, request.Source(), *repository.definition.Builder)
	require.Equal(t, "file:///retained-route", repository.definition.SourceURI)
	require.Equal(t, owner, repository.owner)
}

func (storage *cropStorage) BuilderOrigin(_ context.Context, _ uuid.UUID, _ uuid.UUID) (segment.BuilderSource, error) {
	return storage.origin, nil
}

func TestRouteEditRetainsBeforeSchedulingAndRejectsStaleDraft(t *testing.T) {
	t.Parallel()
	owner := uuid.New()
	source := segment.BuilderSource{ActivityID: uuid.New(), RecordingID: uuid.New(), SHA256: strings.Repeat("a", 64)}
	repository := &cropStorage{origin: source, segmentStorage: segmentStorage{saved: segment.SavedSegment{ID: uuid.New(), SourceSHA256: strings.Repeat("b", 64)}}}
	originals, queue := &segmentOriginals{}, &segmentQueue{}
	service := services.NewSegments(repository, originals, queue)
	request := models.ReplaceSegmentRouteRequest{ID: repository.saved.ID, Body: models.SegmentRouteChange{SHA256: repository.saved.SourceSHA256, Crop: models.SegmentCrop{Title: "New crop", RecordingID: source.RecordingID, SHA256: source.SHA256, FirstSample: 2, LastSample: 9}}}
	result, err := service.ReplaceRoute(t.Context(), owner, request)
	require.NoError(t, err)
	require.Equal(t, repository.saved.ID, result.ID)
	require.Equal(t, segment.ProcessingPending, result.ProcessingStatus)
	require.Equal(t, "original-hash", queue.reference.Replacement.Original.SHA256)
	require.NotEmpty(t, originals.bytes)
	request.Body.SHA256 = strings.Repeat("c", 64)
	_, err = service.ReplaceRoute(t.Context(), owner, request)
	require.ErrorIs(t, err, segment.ErrBuilderChanged)
	require.Equal(t, 1, queue.rebuilds)
}
