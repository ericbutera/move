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

func TestArchiveRetainsAppJSONExactlyForSharedDecoding(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)
	original := fixtures.StravaAppUpload()
	source, err := objects.WriteArchive(t.Context(), uuid.New(), "strava.zip",
		bytes.NewReader(fixtures.ZIP(t, map[string][]byte{
			"activities.csv": []byte("Activity ID,Activity Name,Activity Type,Filename\n" +
				"123,Fixture hike,Hike,activities/app.json.gz\n"),
			"activities/app.json.gz": fixtures.GZIP(t, original),
		})))
	require.NoError(t, err)
	extractor, workspace := fixtures.Prepared(t, objects, source, activity.ProviderStrava)
	batch, err := extractor.Batch(t.Context(), source, workspace, activity.ArchivePosition{}, stravaarchive.Extract)
	require.NoError(t, err)
	require.True(t, batch.Done)
	require.Len(t, batch.Entries, 1)
	require.NotNil(t, batch.Entries[0].Source)
	retained := activity.Import(*batch.Entries[0].Source)
	raw, err := objects.ReadRawActivity(t.Context(), retained)
	require.NoError(t, err)
	require.Equal(t, original, raw)
	value, err := stravarecording.Decode(bytes.NewReader(raw), retained)
	require.NoError(t, err)
	require.Equal(t, retained.SHA256, value.Source.SHA256)
	require.Len(t, value.Samples, 4)
}
