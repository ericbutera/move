package archive_test

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/ericbutera/move/internal/activity"
	garminarchive "github.com/ericbutera/move/internal/integrations/garmin/archive"
	fixtures "github.com/ericbutera/move/internal/testutil/archivefixtures"
	"github.com/ericbutera/move/internal/testutil/storage"
	"github.com/google/uuid"
	"github.com/muktihari/fit/profile/mesgdef"
	"github.com/muktihari/fit/profile/typedef"
	"github.com/stretchr/testify/require"
)

func summaryIdentity() *mesgdef.FileId {
	id := mesgdef.NewFileId(nil)
	id.Type, id.Manufacturer, id.SerialNumber = typedef.FileActivity, typedef.ManufacturerGarmin, 12345
	id.TimeCreated = time.Date(2026, time.November, 1, 8, 0, 0, 0, time.UTC)

	return id
}

func summaryRow() map[string]any {
	return map[string]any{
		"activityId": 987654321, "deviceId": 12345, "beginTimestamp": summaryIdentity().TimeCreated.UnixMilli(),
		"name": "Sunday ride", "activityType": "mountain_biking", "locationName": "Antrim",
		"distance": 100000.3, "elapsedDuration": 100000.5, "movingDuration": 90000.25, "elevationGain": 1234.0,
	}
}

func archiveSummary(t *testing.T, id *mesgdef.FileId, rows ...map[string]any) *activity.SourceMetadata {
	t.Helper()
	objects := storage.Objects(t)
	metadata, err := json.Marshal([]any{map[string]any{"summarizedActivitiesExport": rows}})
	require.NoError(t, err)
	part := fixtures.ZIP(t, map[string][]byte{"unrelated-upload-number.fit": fixtures.FITWithIdentity(t, id)})
	source, err := objects.WriteArchive(t.Context(), uuid.New(), "garmin.zip", bytes.NewReader(fixtures.ZIP(t, map[string][]byte{
		"DI_CONNECT/DI-Connect-Uploaded-Files/UploadedFiles_0.zip":          part,
		"DI_CONNECT/DI-Connect-Fitness/athlete_1_summarizedActivities.json": metadata,
	})))
	require.NoError(t, err)
	extractor, workspace := fixtures.Prepared(t, objects, source, activity.ProviderGarmin)
	batch, err := extractor.Batch(t.Context(), source, workspace, activity.ArchivePosition{}, garminarchive.Extract)
	require.NoError(t, err)
	require.Len(t, batch.Entries, 1)
	retained := activity.Import(*batch.Entries[0].Source)

	if retained.Metadata == nil {
		return nil
	}

	linked, err := objects.ReadMetadata(t.Context(), retained)
	require.NoError(t, err)
	require.Equal(t, source.SHA256, linked.ArchiveSHA256)
	require.Equal(t, retained.SHA256, linked.OriginalSHA256)
	require.Equal(t, "DI_CONNECT/DI-Connect-Uploaded-Files/UploadedFiles_0.zip/unrelated-upload-number.fit", linked.EntryPath)

	return &linked
}

func TestGarminSummaryUsesNativeDeviceAndFileTime(t *testing.T) {
	t.Parallel()
	linked := archiveSummary(t, summaryIdentity(), summaryRow())
	require.NotNil(t, linked)
	require.Equal(t, "987654321", linked.ActivityID)
	require.Equal(t, "Sunday ride", linked.Title)
	require.Equal(t, activity.ProviderGarmin, linked.Provider)
	require.InDelta(t, 1000.003, *linked.DistanceMeters, 1e-9)
	require.InDelta(t, 100.0005, *linked.ElapsedSeconds, 1e-9)
	require.InDelta(t, 90.00025, *linked.MovingSeconds, 1e-9)
	require.InDelta(t, 12.34, *linked.AscentMeters, 1e-9)
}

func TestGarminSummaryRejectsAmbiguousAndUnverifiedIdentities(t *testing.T) {
	t.Parallel()

	cases := map[string]func(*mesgdef.FileId){
		"different device":   func(id *mesgdef.FileId) { id.SerialNumber++ },
		"different time":     func(id *mesgdef.FileId) { id.TimeCreated = id.TimeCreated.Add(time.Second) },
		"missing serial":     func(id *mesgdef.FileId) { id.SerialNumber = 0 },
		"other manufacturer": func(id *mesgdef.FileId) { id.Manufacturer = typedef.ManufacturerDevelopment },
		"numbered file":      func(id *mesgdef.FileId) { id.Number = 1 },
	}

	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			id := summaryIdentity()
			change(id)
			require.Nil(t, archiveSummary(t, id, summaryRow()))
		})
	}

	t.Run("duplicate key", func(t *testing.T) {
		t.Parallel()

		other := summaryRow()
		other["activityId"] = 987654322
		require.Nil(t, archiveSummary(t, summaryIdentity(), summaryRow(), other))
	})
}
