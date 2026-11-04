//go:build integration

package segments_test

import (
	"os"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/segments"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/stretchr/testify/require"
)

func TestSegmentOwnershipEditsDeduplicationAndDeletion(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner, other := teststorage.User(t, client), teststorage.User(t, client)
	data, err := os.ReadFile("../../../internal/segment/testdata/route.gpx")
	require.NoError(t, err)
	definition, err := segment.Decode(t.Context(), "route.gpx", data)
	require.NoError(t, err)
	definition.SHA256, definition.SourceURI = strings.Repeat("a", 64), "file:///original.gpx"
	repository := segments.New(client)
	saved, err := repository.Create(t.Context(), owner, definition)
	require.NoError(t, err)
	updated, err := repository.Update(t.Context(), owner, models.UpdateSegmentRequest{
		ID:   saved.ID,
		Body: models.SegmentPatch{Title: new("Renamed"), Mode: new("dh"), Starred: new(true)},
	})
	require.NoError(t, err)
	require.True(t, updated.Starred)
	require.Equal(t, "dh", updated.Mode)
	originalPoints := append([]segment.Point(nil), definition.Points...)
	definition.Points = append(definition.Points, segment.Point{Latitude: 45, Longitude: -85})
	retry, err := repository.Create(t.Context(), owner, definition)
	require.NoError(t, err)
	require.Equal(t, "Renamed", retry.Title)
	require.Equal(t, saved.ID, retry.ID)
	assertStoredGeometry(t, client, saved.ID, originalPoints)
	_, err = repository.Get(t.Context(), other, saved.ID)
	require.ErrorIs(t, err, segment.ErrNotFound)
	_, err = repository.Update(t.Context(), other, models.UpdateSegmentRequest{
		ID:   saved.ID,
		Body: models.SegmentPatch{Title: new("Unauthorized")},
	})
	require.ErrorIs(t, err, segment.ErrNotFound)
	require.ErrorIs(t, repository.Delete(t.Context(), other, saved.ID), segment.ErrNotFound)
	otherSaved, err := repository.Create(t.Context(), other, definition)
	require.NoError(t, err)
	require.NotEqual(t, saved.ID, otherSaved.ID)
	require.NoError(t, repository.Delete(t.Context(), owner, saved.ID))
	_, err = repository.Get(t.Context(), owner, saved.ID)
	require.ErrorIs(t, err, segment.ErrNotFound)
	assertStoredGeometry(t, client, otherSaved.ID, definition.Points)
}

func TestSegmentListUsesBoundedFilteredPages(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner := teststorage.User(t, client)
	data, err := os.ReadFile("../../../internal/segment/testdata/route.gpx")
	require.NoError(t, err)
	definition, err := segment.Decode(t.Context(), "route.gpx", data)
	require.NoError(t, err)
	repository := segments.New(client)
	for _, hash := range []string{"a", "b", "c"} {
		definition.SHA256, definition.SourceURI = strings.Repeat(hash, 64), "file:///"+hash
		_, err := repository.Create(t.Context(), owner, definition)
		require.NoError(t, err)
	}
	request, err := (models.SegmentListRequest{Limit: 1, Search: "connector", Mode: "xc"}).Prepare()
	require.NoError(t, err)
	rows, err := repository.FindPage(t.Context(), owner, request)
	require.NoError(t, err)
	require.Len(t, rows, 2)
	page, err := models.NewSegmentPage(request, rows)
	require.NoError(t, err)
	require.Len(t, page.Segments, 1)
	request.Cursor = *page.NextCursor
	request, err = request.Prepare()
	require.NoError(t, err)
	next, err := repository.FindPage(t.Context(), owner, request)
	require.NoError(t, err)
	require.Len(t, next, 2)
	require.NotEqual(t, rows[0].ID, next[0].ID)
	empty, err := repository.FindPage(t.Context(), owner, models.SegmentListRequest{Limit: 25, Mode: "dh"})
	require.NoError(t, err)
	require.Empty(t, empty)
}
