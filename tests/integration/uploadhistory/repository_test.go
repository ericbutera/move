//go:build integration

package uploadhistory_test

import (
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/storage/uploadhistory"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestUploadHistoryIsDurableOwnerScopedAndCannotRegress(t *testing.T) {
	t.Parallel()
	client := teststorage.Client(t)
	owner, other := teststorage.User(t, client), teststorage.User(t, client)
	repository := uploadhistory.New(client)

	for range 2 {
		receipt := activity.Upload{
			ID: uuid.New(), Filename: "ride.fit", CreatedAt: time.Now().UTC(), SizeBytes: 42, Status: "queued",
		}
		require.NoError(t, repository.Create(t.Context(), owner, receipt))
	}

	page, err := repository.FindPage(t.Context(), owner, models.UploadListRequest{Limit: 1})
	require.NoError(t, err)
	require.Len(t, page, 2)
	id := page[0].ID
	require.NoError(t, repository.Update(t.Context(), activity.UploadOutcome{ID: id, Owner: other, Status: "failed"}))
	require.NoError(t, repository.Update(t.Context(), activity.UploadOutcome{
		ID: id, Owner: owner, Status: "failed", Message: new("Unreadable file"),
	}))
	require.NoError(t, repository.Update(t.Context(), activity.UploadOutcome{ID: id, Owner: owner, Status: "processing"}))
	current, err := repository.FindPage(t.Context(), owner, models.UploadListRequest{Limit: 1})
	require.NoError(t, err)
	require.Equal(t, "failed", current[0].Status)
	require.Equal(t, "Unreadable file", *current[0].Message)

	response, err := models.NewUploadPage(models.UploadListRequest{Limit: 1}, page)
	require.NoError(t, err)
	require.NotNil(t, response.NextCursor)

	request, err := (models.UploadListRequest{Limit: 1, Cursor: *response.NextCursor}).Prepare()
	require.NoError(t, err)

	next, err := repository.FindPage(t.Context(), owner, request)
	require.NoError(t, err)
	require.Len(t, next, 1)
	require.NotEqual(t, id, next[0].ID)
	empty, err := repository.FindPage(t.Context(), other, models.UploadListRequest{Limit: 25})
	require.NoError(t, err)
	require.Empty(t, empty)
}
