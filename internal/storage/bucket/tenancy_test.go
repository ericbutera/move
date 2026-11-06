package bucket_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	objectstorage "github.com/ericbutera/move/internal/testutil/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestIdenticalOriginalBytesDoNotShareTenantStorageReferences(t *testing.T) {
	t.Parallel()
	objects := objectstorage.Objects(t)
	left, err := objects.WriteRawActivity(t.Context(), uuid.New(), "left.gpx", ".gpx", []byte("same original"))
	require.NoError(t, err)
	right, err := objects.WriteRawActivity(t.Context(), uuid.New(), "right.gpx", ".gpx", []byte("same original"))
	require.NoError(t, err)
	require.Equal(t, left.SHA256, right.SHA256)
	require.NotEqual(t, left.RawActivity, right.RawActivity)
	forged := left
	forged.UserID = right.UserID
	_, err = objects.ReadRawActivity(t.Context(), forged)
	require.Error(t, err)

	for _, source := range []activity.Import{left, right} {
		bytes, readErr := objects.ReadRawActivity(t.Context(), source)
		require.NoError(t, readErr)
		require.Equal(t, []byte("same original"), bytes)
	}
}
