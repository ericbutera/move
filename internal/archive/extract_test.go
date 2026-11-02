package archive_test

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/archive"
	"github.com/ericbutera/move/internal/recording/fit"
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
	manifest, err := extractor.Extract(t.Context(), source, activity.ProviderStrava)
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

func TestGarminNestedPartsSkipHealthAndKeepNativeValues(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)
	part := fixtures.ZIP(t, map[string][]byte{
		"123_ACTIVITY.fit":   fixtures.FIT(t, typedef.FileActivity),
		"456_MONITORING.fit": fixtures.FIT(t, typedef.FileMonitoringA),
	})
	source, err := objects.WriteArchive(t.Context(), uuid.New(), "garmin.zip",
		bytes.NewReader(fixtures.ZIP(t, map[string][]byte{
			"DI_CONNECT/DI-Connect-Uploaded-Files/UploadedFiles_0.zip": part,
			"DI_CONNECT/DI-Connect-Fitness/summarizedActivities.json":  []byte(`[{"name":"Edited title"}]`),
		})))
	require.NoError(t, err)

	extractor := archive.New(objects)
	manifest, err := extractor.Extract(t.Context(), source, activity.ProviderGarmin)
	require.NoError(t, err)
	require.Equal(t, 1, manifest.Total)
	require.Equal(t, 1, manifest.Skipped)
	batch, err := extractor.Batch(t.Context(), source, manifest, 0)
	require.NoError(t, err)

	retained := batch.Entries[0].Source
	require.NotNil(t, retained)
	require.Nil(t, retained.Metadata, "Garmin summaries must not be associated by a guess")
	raw, err := objects.ReadRawActivity(t.Context(), activity.Import(*retained))
	require.NoError(t, err)
	result, err := fit.Decode(t.Context(), bytes.NewReader(raw), activity.Import(*retained))
	require.NoError(t, err, "an unavailable Activity.num_sessions must not reject one actual session")
	require.Equal(t, activity.SportMountainBike, result.Summary.Sport)
	require.NotEqual(t, "Edited title", result.Summary.Title)
}

func TestArchiveRejectsUnrelatedAndUnsafeInputs(t *testing.T) {
	t.Parallel()

	for name, files := range map[string]map[string][]byte{
		"unrelated":  {"random.gpx": []byte("native")},
		"unsafe":     {"../activities.csv": []byte("CSV")},
		"unsafe CSV": {"activities.csv": []byte("Activity ID,Activity Name,Activity Type,Filename\n1,x,Ride,../x.fit\n")},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			objects := storage.Objects(t)
			source, err := objects.WriteArchive(t.Context(), uuid.New(), "history.zip", bytes.NewReader(fixtures.ZIP(t, files)))
			require.NoError(t, err)
			_, err = archive.New(objects).Extract(t.Context(), source, activity.ProviderStrava)
			require.ErrorIs(t, err, archive.ErrInvalidArchive)
		})
	}
}

func TestManifestPagesAndCompletedReports(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)

	files := map[string][]byte{}
	for index := range 51 {
		files[fmt.Sprintf("%d.gpx", index)] = []byte("native source")
	}

	source, err := objects.WriteArchive(t.Context(), uuid.New(), "UploadedFiles_0.zip",
		bytes.NewReader(fixtures.ZIP(t, files)))
	require.NoError(t, err)

	extractor := archive.New(objects)
	manifest, err := extractor.Extract(t.Context(), source, activity.ProviderGarmin)
	require.NoError(t, err)
	first, err := extractor.Batch(t.Context(), source, manifest, 0)
	require.NoError(t, err)
	require.Len(t, first.Entries, archive.BatchSize)
	require.False(t, first.Done)
	last, err := extractor.Batch(t.Context(), source, manifest, first.Next)
	require.NoError(t, err)
	require.Len(t, last.Entries, 1)
	require.True(t, last.Done)
	page, err := extractor.Record(t.Context(), activity.ArchiveReportBatch{
		Source: source,
		Items:  []activity.ArchiveItemResult{{Index: 0, Filename: "0.gpx", RecordingID: uuid.NewString()}},
	})
	require.NoError(t, err)
	report, err := extractor.Finish(t.Context(), source, []activity.ObjectReference{page})
	require.NoError(t, err)
	data, err := objects.ReadArtifact(t.Context(), source.UserID, report)
	require.NoError(t, err)
	require.Contains(t, string(data), page.SHA256)
}
