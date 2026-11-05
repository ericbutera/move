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
