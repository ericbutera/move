package models_test

import (
	"encoding/base64"
	"encoding/json"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/api/pagination"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestUploadRequestUsesACompactLocatorAndPreservesVisibleReceipts(t *testing.T) {
	t.Parallel()

	id := uuid.New()
	queued := time.Date(2026, time.November, 3, 12, 0, 0, 0, time.UTC)
	rows := []activity.Upload{{ID: id, CreatedAt: queued, Filename: "ride.fit", Status: "completed"}, {ID: uuid.New()}}
	request, err := (models.UploadListRequest{Limit: 1}).Prepare()
	require.NoError(t, err)
	page, err := models.NewUploadPage(request, rows)
	require.NoError(t, err)
	require.Len(t, page.Uploads, 1)
	require.Equal(t, "ride.fit", page.Uploads[0].Filename)
	require.NotNil(t, page.NextCursor)

	data, err := base64.RawURLEncoding.DecodeString(*page.NextCursor)
	require.NoError(t, err)
	require.NotContains(t, string(data), "filename")
	require.NotContains(t, string(data), "status")

	next, err := (models.UploadListRequest{Cursor: *page.NextCursor}).Prepare()
	require.NoError(t, err)
	require.Equal(t, id, next.After().ID)
	require.Equal(t, queued, next.After().CreatedAt)

	next.Cursor = ""

	reset, err := next.Prepare()
	require.NoError(t, err)
	require.Nil(t, reset.After())
}

func TestUploadRequestAcceptsExistingCursorsAndNormalizesLimits(t *testing.T) {
	t.Parallel()

	legacy := activity.Upload{ID: uuid.New(), CreatedAt: time.Now().UTC()}
	data, err := json.Marshal(legacy)
	require.NoError(t, err)
	request, err := (models.UploadListRequest{Cursor: base64.RawURLEncoding.EncodeToString(data), Limit: 101}).Prepare()
	require.NoError(t, err)
	require.Equal(t, 26, request.FetchLimit())
	require.Equal(t, legacy.ID, request.After().ID)

	empty, err := models.NewUploadPage(request, nil)
	require.NoError(t, err)
	require.NotNil(t, empty.Uploads)
	require.Nil(t, empty.NextCursor)

	_, err = (models.UploadListRequest{Cursor: "bad"}).Prepare()
	require.ErrorIs(t, err, pagination.ErrInvalidCursor)
}
