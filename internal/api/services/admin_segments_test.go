package services_test

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/services"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type transferRepository struct {
	services.AdminSegmentRepository

	owner   uuid.UUID
	after   uuid.UUID
	value   segment.Definition
	skipped bool
	saved   segment.SavedSegment
}

func (repository *transferRepository) ExportSegments(_ context.Context, owner, after uuid.UUID) (segment.Collection, error) {
	repository.owner, repository.after = owner, after

	return segment.Collection{Format: segment.CollectionFormat, Segments: []segment.TransferEntry{}}, nil
}

func (repository *transferRepository) ImportDefinition(_ context.Context, owner uuid.UUID, _ segment.TransferEntry, value segment.Definition) (segment.SavedSegment, bool, error) {
	repository.owner, repository.value = owner, value

	return repository.saved, repository.skipped, nil
}

type transferUsers struct{ err error }

func (users transferUsers) User(_ context.Context, id uuid.UUID) (models.AdminUser, error) {
	return models.AdminUser{ID: id}, users.err
}

func TestAdminTransferPreservesDestinationAndSchedulesSavedRoute(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile("../../segment/testdata/transfer.json")
	require.NoError(t, err)

	var collection segment.Collection
	require.NoError(t, json.Unmarshal(data, &collection))

	for _, skipped := range []bool{false, true} {
		repository := &transferRepository{skipped: skipped, saved: segment.SavedSegment{ID: uuid.New()}}
		queue, originals := &segmentQueue{}, &segmentOriginals{}
		service := services.NewAdminSegments(transferUsers{}, repository, services.NewSegments(nil, originals, queue), nil)
		owner := uuid.New()
		result, err := service.Import(t.Context(), models.AdminSegmentImportRequest{ID: owner, Body: collection.Segments[0]})
		require.NoError(t, err)
		require.Equal(t, owner, repository.owner)
		require.Equal(t, owner, originals.owner)
		require.Equal(t, owner, queue.owner)
		require.Equal(t, 1, queue.rebuilds)
		require.Equal(t, repository.saved.ID, result.ID)
		require.Equal(t, collection.Segments[0].Title, repository.value.Title)
		require.Equal(t, "dh", repository.value.Mode)
		require.Equal(t, skipped, result.Status == "skipped")
	}
}

func TestAdminTransferExportPassesOwnerAndCursor(t *testing.T) {
	t.Parallel()

	repository := &transferRepository{}
	service := services.NewAdminSegments(transferUsers{}, repository, nil, nil)
	owner, after := uuid.New(), uuid.New()
	result, err := service.Export(t.Context(), models.AdminSegmentExportRequest{ID: owner, After: after})
	require.NoError(t, err)
	require.Equal(t, owner, repository.owner)
	require.Equal(t, after, repository.after)
	require.Empty(t, result.Segments)
}

func TestAdminTransferRejectsMissingDestinationBeforeWriting(t *testing.T) {
	t.Parallel()

	service := services.NewAdminSegments(transferUsers{err: models.ErrAdminNotFound}, nil, nil, nil)
	_, err := service.Import(t.Context(), models.AdminSegmentImportRequest{})
	require.ErrorIs(t, err, models.ErrAdminNotFound)
}
