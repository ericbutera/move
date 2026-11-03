package archive_test

import (
	"bytes"
	"encoding/csv"
	"strconv"
	"testing"

	"github.com/ericbutera/move/internal/activity"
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

	extractor, workspace := fixtures.Prepared(t, objects, source, activity.ProviderStrava)
	batch, err := extractor.Batch(t.Context(), source, workspace, activity.ArchivePosition{}, stravaarchive.Extract)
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

func TestStravaCursorCountsCSVRecordsAndPreservesOutcomesAcrossBatches(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)

	var catalog bytes.Buffer

	writer := csv.NewWriter(&catalog)
	require.NoError(t, writer.Write([]string{"Activity ID", "Activity Name", "Activity Type", "Filename"}))

	for index := range 51 {
		filename := "activities/ride.gpx"
		if index == 48 {
			filename = ""
		}

		require.NoError(t, writer.Write([]string{strconv.Itoa(index + 1), "A\nmultiline title", "Ride", filename}))
	}

	writer.Flush()
	require.NoError(t, writer.Error())
	source, err := objects.WriteArchive(t.Context(), uuid.New(), "strava.zip",
		bytes.NewReader(fixtures.ZIP(t, map[string][]byte{
			"activities.csv": catalog.Bytes(), "activities/ride.gpx": []byte("native"),
		})))
	require.NoError(t, err)

	extractor, workspace := fixtures.Prepared(t, objects, source, activity.ProviderStrava)
	first, err := extractor.Batch(t.Context(), source, workspace, activity.ArchivePosition{}, stravaarchive.Extract)
	require.NoError(t, err)
	require.Len(t, first.Entries, 50)
	require.Equal(t, 50, first.Next.Index)
	require.False(t, first.Done)
	require.NotEmpty(t, first.Entries[48].Error)
	last, err := extractor.Batch(t.Context(), source, workspace, first.Next, stravaarchive.Extract)
	require.NoError(t, err)
	require.Len(t, last.Entries, 1)
	require.True(t, last.Done)
	require.Equal(t, 50, last.Entries[0].Index)
	metadata, err := objects.ReadMetadata(t.Context(), activity.Import(*last.Entries[0].Source))
	require.NoError(t, err)
	require.Equal(t, "51", metadata.ActivityID)
	require.Equal(t, "A\nmultiline title", metadata.Title)
	older, err := extractor.Batch(t.Context(), source, workspace,
		activity.ArchivePosition{Index: 49}, stravaarchive.Extract)
	require.NoError(t, err)
	require.Len(t, older.Entries, 2)
	require.Equal(t, last.Entries[0], older.Entries[1])
}
