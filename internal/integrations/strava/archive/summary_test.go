package archive_test

import (
	"bytes"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	stravaarchive "github.com/ericbutera/move/internal/integrations/strava/archive"
	stravarecording "github.com/ericbutera/move/internal/integrations/strava/recording"
	fixtures "github.com/ericbutera/move/internal/testutil/archivefixtures"
	"github.com/ericbutera/move/internal/testutil/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestArchiveRetainsExactSummaryHeaderAndRowForReplay(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)
	original := fixtures.StravaSummaryCSV()
	source, err := objects.WriteArchive(t.Context(), uuid.New(), "strava.zip",
		bytes.NewReader(fixtures.ZIP(t, map[string][]byte{"export/activities.csv": original})))
	require.NoError(t, err)
	extractor, workspace := fixtures.Prepared(t, objects, source, activity.ProviderStrava)
	batch, err := extractor.Batch(t.Context(), source, workspace, activity.ArchivePosition{}, stravaarchive.Extract)
	require.NoError(t, err)
	require.Len(t, batch.Entries, 1)
	require.NotNil(t, batch.Entries[0].Source)
	retained := activity.Import(*batch.Entries[0].Source)
	raw, err := objects.ReadRawActivity(t.Context(), retained)
	require.NoError(t, err)
	require.Equal(t, original, raw)
	metadata, err := objects.ReadMetadata(t.Context(), retained)
	require.NoError(t, err)
	require.Equal(t, "123", metadata.ActivityID)
	require.Equal(t, source.SHA256, metadata.ArchiveSHA256)
	require.Equal(t, "export/activities.csv", metadata.EntryPath)

	value, err := stravarecording.DecodeCSV(bytes.NewReader(raw), retained)
	require.NoError(t, err)
	require.Empty(t, value.Samples)
	again, err := extractor.Batch(t.Context(), source, workspace, activity.ArchivePosition{}, stravaarchive.Extract)
	require.NoError(t, err)
	require.Equal(t, batch, again)
}
