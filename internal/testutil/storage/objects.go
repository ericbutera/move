package storage

import (
	"testing"

	"github.com/ericbutera/move/internal/storage/bucket"
	"github.com/stretchr/testify/require"
)

// Objects provides a real file-backed bucket inside the test's temporary storage.
func Objects(t *testing.T) *bucket.Bucket {
	t.Helper()

	objects, err := bucket.OpenLocal(t.TempDir())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, objects.Close()) })

	return objects
}
