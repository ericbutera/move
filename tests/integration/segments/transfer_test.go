//go:build integration

package segments_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/segments"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestTransferSkipsExactRoutesWithoutChangingMetadataAndScopesOwners(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner, other := teststorage.User(t, client), teststorage.User(t, client)
	repository := segments.New(client)
	definition := segmentDefinition(t)
	saved, err := repository.Create(t.Context(), owner, definition)
	require.NoError(t, err)
	entry := segment.TransferFrom(saved, definition.Points)
	entry.Title = "A new title"
	definition.SHA256 = strings.Repeat("b", 64)
	value, skipped, err := repository.ImportDefinition(t.Context(), owner, entry, definition)
	require.NoError(t, err)
	require.True(t, skipped)
	require.Equal(t, saved.ID, value.ID)
	require.Equal(t, saved.Title, value.Title)
	value, skipped, err = repository.ImportDefinition(t.Context(), other, entry, definition)
	require.NoError(t, err)
	require.False(t, skipped)
	require.NotEqual(t, saved.ID, value.ID)
	shared, err := repository.FindPage(t.Context(), owner, models.SegmentListRequest{Limit: 25})
	require.NoError(t, err)
	require.Len(t, shared, 2)
	require.Equal(t, value.ID, shared[0].ID)
	require.False(t, *shared[0].CanManage)

	page, err := repository.ExportSegments(t.Context(), other, uuid.Nil)
	require.NoError(t, err)
	require.Len(t, page.Segments, 1)
	require.Equal(t, entry.Points, page.Segments[0].Points)
}

func TestTransferExportIncludesEveryPageAndKeepsOtherOwnersOut(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner := teststorage.User(t, client)
	repository := segments.New(client)
	definition := segmentDefinition(t)
	for index := range 26 {
		definition.SHA256 = fmt.Sprintf("%064x", index)
		_, err := repository.Create(t.Context(), owner, definition)
		require.NoError(t, err)
	}
	page, err := repository.ExportSegments(t.Context(), owner, uuid.Nil)
	require.NoError(t, err)
	require.Len(t, page.Segments, 25)
	after, err := uuid.Parse(page.NextCursor)
	require.NoError(t, err)
	next, err := repository.ExportSegments(t.Context(), owner, after)
	require.NoError(t, err)
	require.Len(t, next.Segments, 1)
	require.Empty(t, next.NextCursor)
	empty, err := repository.ExportSegments(t.Context(), teststorage.User(t, client), uuid.Nil)
	require.NoError(t, err)
	require.Empty(t, empty.Segments)
}
