package archive_test

import (
	"bytes"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/archive"
	stravaarchive "github.com/ericbutera/move/internal/integrations/strava/archive"
	fixtures "github.com/ericbutera/move/internal/testutil/archivefixtures"
	"github.com/ericbutera/move/internal/testutil/storage"
	"github.com/google/uuid"
	"github.com/muktihari/fit/profile/typedef"
	"github.com/stretchr/testify/require"
)

func TestStravaExplicitFilenameAndMetricUnits(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)
	csv := "Activity ID,Activity Name,Activity Type,Distance,Filename,Distance,Moving Time,Elapsed Time\n" +
		"123,My trainer ride,Virtual Ride,2.4,activities/987.fit.gz,2400,600,700\n" +
		"124,Manual,Ride,1,,,,\n"
	original := fixtures.FIT(t, typedef.FileActivity)
	source, err := objects.WriteArchive(t.Context(), uuid.New(), "strava.zip",
		bytes.NewReader(fixtures.ZIP(t, map[string][]byte{
			"export/activities.csv": []byte(csv), "export/activities/987.fit.gz": fixtures.GZIP(t, original),
		})))
	require.NoError(t, err)

	extractor := archive.New(objects)
	manifest, err := extractor.Extract(t.Context(), source, activity.ProviderStrava, stravaarchive.Extract)
	require.NoError(t, err)
	require.Equal(t, 2, manifest.Total)
	batch, err := extractor.Batch(t.Context(), source, manifest, 0)
	require.NoError(t, err)
	require.True(t, batch.Done)
	require.Len(t, batch.Entries, 2)
	retained := batch.Entries[0].Source
	require.NotNil(t, retained)
	require.Equal(t, "987.fit", retained.OriginalFilename)
	raw, err := objects.ReadRawActivity(t.Context(), activity.Import(*retained))
	require.NoError(t, err)
	require.Equal(t, original, raw)
	metadata, err := objects.ReadMetadata(t.Context(), activity.Import(*retained))
	require.NoError(t, err)
	require.Equal(t, "123", metadata.ActivityID)
	require.Equal(t, "My trainer ride", metadata.Title)
	require.Equal(t, new(2400.0), metadata.DistanceMeters)
	require.Equal(t, new(600.0), metadata.MovingSeconds)
	require.NotEmpty(t, batch.Entries[1].Error)

	retained.UserID = uuid.New()
	_, err = objects.ReadMetadata(t.Context(), activity.Import(*retained))
	require.ErrorIs(t, err, activity.ErrInvalidReference)
}
