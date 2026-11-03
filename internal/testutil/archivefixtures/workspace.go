package archives

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/archive"
	garminarchive "github.com/ericbutera/move/internal/integrations/garmin/archive"
	"github.com/ericbutera/move/internal/storage/bucket"
	"github.com/stretchr/testify/require"
)

// Prepared uses real preparation and returns only the tiny reference used by readers.
func Prepared(t *testing.T, objects *bucket.Bucket, source activity.Import,
	provider activity.Provider,
) (*archive.Extractor, activity.ArchiveWorkspace) {
	t.Helper()
	identity := sha256.Sum256([]byte(t.Name()))
	workspace := activity.ArchiveWorkspace{ID: hex.EncodeToString(identity[:])}
	extractor := archive.New(objects, t.TempDir())

	var nested func(string) bool
	if provider == activity.ProviderGarmin {
		nested = garminarchive.UploadedPart
	}

	require.NoError(t, extractor.Prepare(t.Context(), source, workspace, nested))

	return extractor, workspace
}
