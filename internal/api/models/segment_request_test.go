package models_test

import (
	"strings"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/pagination"
	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestSegmentPaginationBindsFiltersAndKeepsUnicodeCursorsCompact(t *testing.T) {
	t.Parallel()

	request, err := (models.SegmentListRequest{Search: strings.Repeat("\u9053", 100), Mode: "xc", Limit: 1}).Prepare()
	require.NoError(t, err)

	rows := []segment.SavedSegment{{ID: uuid.New(), CreatedAt: time.Now().UTC()}, {ID: uuid.New()}}
	page, err := models.NewSegmentPage(request, rows)
	require.NoError(t, err)
	require.Len(t, page.Segments, 1)
	require.NotNil(t, page.NextCursor)
	request.Cursor = *page.NextCursor
	next, err := request.Prepare()
	require.NoError(t, err)
	require.Equal(t, rows[0].ID, next.After().ID)

	request.Mode = "dh"
	_, err = request.Prepare()
	require.ErrorIs(t, err, pagination.ErrInvalidCursor)
	empty, err := models.NewSegmentPage(models.SegmentListRequest{Limit: 25}, nil)
	require.NoError(t, err)
	require.NotNil(t, empty.Segments)
	require.Nil(t, empty.NextCursor)
}

func TestSegmentEditsAcceptOnlyManagementFields(t *testing.T) {
	t.Parallel()

	request, err := (models.UpdateSegmentRequest{Body: models.SegmentPatch{
		Title: new("  My connector  "), Mode: new("dh"), Starred: new(false),
	}}).Prepare()
	require.NoError(t, err)
	require.Equal(t, "My connector", *request.Body.Title)
	require.False(t, *request.Body.Starred)

	for _, patch := range []models.SegmentPatch{
		{}, {Title: new(" ")}, {Mode: new("road")}, {Title: new(strings.Repeat("a", 256))},
	} {
		_, err := (models.UpdateSegmentRequest{Body: patch}).Prepare()
		require.ErrorIs(t, err, segment.ErrInvalidEdit)
	}
}
