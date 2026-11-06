//go:build integration

package segments_test

import (
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/segments"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/stretchr/testify/require"
)

func TestDeletionCannotChangeIdentityOrDiscardGeometry(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner := teststorage.User(t, client)
	repository := segments.New(client)
	definition := segmentDefinition(t)
	saved, err := repository.Create(t.Context(), owner, definition)
	require.NoError(t, err)
	require.ErrorIs(t, repository.Delete(t.Context(), saved.Reference(owner)), segment.ErrImmutable)
	duplicate, err := repository.Create(t.Context(), owner, definition)
	require.NoError(t, err)
	require.Equal(t, saved, duplicate)
	assertStoredGeometry(t, client, saved.ID, definition.Points)
}

func TestEntRejectsDestructiveDefinitionMutationsWhileOnlyUploaderCanRename(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner, other := teststorage.User(t, client), teststorage.User(t, client)
	repository := segments.New(client)
	definition := segmentDefinition(t)
	saved, err := repository.Create(t.Context(), owner, definition)
	require.NoError(t, err)
	require.ErrorIs(t, client.Segment.DeleteOneID(saved.ID).Exec(t.Context()), segment.ErrImmutable)
	mutation := client.Segment.UpdateOneID(saved.ID)
	mutation.Mutation().SetDistanceMeters(saved.DistanceMeters + 1)
	_, err = mutation.Save(t.Context())
	require.ErrorIs(t, err, segment.ErrImmutable)
	_, err = repository.Update(t.Context(), other, models.UpdateSegmentRequest{ID: saved.ID, Body: models.SegmentPatch{Title: new("Foreign")}})
	require.ErrorIs(t, err, segment.ErrNotFound)
	renamed, err := repository.Update(t.Context(), owner, models.UpdateSegmentRequest{ID: saved.ID, Body: models.SegmentPatch{Title: new(" Renamed ")}})
	require.NoError(t, err)
	require.Equal(t, "Renamed", renamed.Title)
	require.Equal(t, saved.SourceSHA256, renamed.SourceSHA256)
	require.Equal(t, saved.CreatedAt, renamed.CreatedAt)
	assertStoredGeometry(t, client, saved.ID, definition.Points)
}

func TestReuploadCannotAppendToPublishedGeometry(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner := teststorage.User(t, client)
	repository := segments.New(client)
	definition := segmentDefinition(t)
	saved, err := repository.Create(t.Context(), owner, definition)
	require.NoError(t, err)
	original := append([]segment.Point(nil), definition.Points...)
	definition.Points = append(definition.Points, segment.Point{Latitude: 40, Longitude: 0.0016, DistanceMeters: 150})
	repeated, err := repository.Create(t.Context(), owner, definition)
	require.NoError(t, err)
	require.Equal(t, saved, repeated)
	require.ErrorIs(t, repository.Replace(t.Context(), saved.Reference(owner), definition), segment.ErrImmutable)
	assertStoredGeometry(t, client, saved.ID, original)
}
