package archive_test

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	garminarchive "github.com/ericbutera/move/internal/integrations/garmin/archive"
	"github.com/ericbutera/move/internal/recording/fit"
	fixtures "github.com/ericbutera/move/internal/testutil/archivefixtures"
	"github.com/ericbutera/move/internal/testutil/storage"
	"github.com/google/uuid"
	"github.com/muktihari/fit/profile/typedef"
	"github.com/stretchr/testify/require"
)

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

	extractor, workspace := fixtures.Prepared(t, objects, source, activity.ProviderGarmin)
	batch, err := extractor.Batch(t.Context(), source, workspace, activity.ArchivePosition{}, garminarchive.Extract)
	require.NoError(t, err)

	require.Len(t, batch.Entries, 1)
	require.Equal(t, 1, batch.Skipped)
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

func TestGarminCursorResumesWithinTheFinalNestedPart(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)

	files := map[string][]byte{}
	for index := range 51 {
		files[fmt.Sprintf("%d.gpx", index)] = fmt.Appendf(nil, "source %d", index)
	}

	source, err := objects.WriteArchive(t.Context(), uuid.New(), "garmin.zip",
		bytes.NewReader(fixtures.ZIP(t, map[string][]byte{
			"DI_CONNECT/DI-Connect-Uploaded-Files/UploadedFiles_0.zip": fixtures.ZIP(t, map[string][]byte{
				"ride.gpx": []byte("first"), "health.fit": fixtures.FIT(t, typedef.FileMonitoringA),
			}),
			"DI_CONNECT/DI-Connect-Uploaded-Files/UploadedFiles_1.zip": fixtures.ZIP(t, files),
		})))
	require.NoError(t, err)

	extractor, workspace := fixtures.Prepared(t, objects, source, activity.ProviderGarmin)
	first, err := extractor.Batch(t.Context(), source, workspace, activity.ArchivePosition{}, garminarchive.Extract)
	require.NoError(t, err)
	require.False(t, first.Done, "stopping inside the last part must not finish the archive")
	require.Equal(t, activity.ArchivePosition{Part: 1, Index: 48, Members: 2}, first.Next)
	require.Len(t, first.Entries, 49)
	require.Equal(t, 1, first.Skipped)

	last, err := extractor.Batch(t.Context(), source, workspace, first.Next, garminarchive.Extract)
	require.NoError(t, err)
	require.True(t, last.Done)
	require.Len(t, last.Entries, 3)
	require.Equal(t, 50, last.Entries[0].Index)
	require.Equal(t, activity.ArchivePosition{Part: 2, Members: 53}, last.Next)
	require.Zero(t, last.Skipped, "completed parts must not contribute counts twice")
}

func TestGarminSkipOnlyBatchesStillAdvanceABoundedCursor(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)

	files := map[string][]byte{}
	for index := range 51 {
		files[fmt.Sprintf("health%d.fit", index)] = fixtures.FIT(t, typedef.FileMonitoringA)
	}

	source, err := objects.WriteArchive(t.Context(), uuid.New(), "UploadedFiles_0.zip",
		bytes.NewReader(fixtures.ZIP(t, files)))
	require.NoError(t, err)

	extractor, workspace := fixtures.Prepared(t, objects, source, activity.ProviderGarmin)
	first, err := extractor.Batch(t.Context(), source, workspace, activity.ArchivePosition{}, garminarchive.Extract)
	require.NoError(t, err)
	require.Empty(t, first.Entries)
	require.Equal(t, 50, first.Skipped)
	require.Equal(t, 50, first.Next.Index)
	require.False(t, first.Done)
	last, err := extractor.Batch(t.Context(), source, workspace, first.Next, garminarchive.Extract)
	require.NoError(t, err)
	require.Equal(t, 1, last.Skipped)
	require.True(t, last.Done)
}
