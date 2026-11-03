package archive_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/archive"
	garminarchive "github.com/ericbutera/move/internal/integrations/garmin/archive"
	stravaarchive "github.com/ericbutera/move/internal/integrations/strava/archive"
	fixtures "github.com/ericbutera/move/internal/testutil/archivefixtures"
	"github.com/ericbutera/move/internal/testutil/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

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
			extractor := archive.New(objects, t.TempDir())
			workspace := activity.ArchiveWorkspace{ID: source.SHA256}

			err = extractor.Prepare(t.Context(), source, workspace, nil)
			if err == nil {
				_, err = extractor.Batch(t.Context(), source, workspace, activity.ArchivePosition{}, stravaarchive.Extract)
			}

			require.ErrorIs(t, err, archive.ErrInvalidArchive)
		})
	}
}

func TestArchiveReadsPreparedBatchesWithoutReopeningTheZIP(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)

	files := map[string][]byte{}
	for index := range 51 {
		files[fmt.Sprintf("%d.gpx", index)] = fmt.Appendf(nil, "source %d", index)
	}

	source, err := objects.WriteArchive(t.Context(), uuid.New(), "UploadedFiles_0.zip",
		bytes.NewReader(fixtures.ZIP(t, files)))
	require.NoError(t, err)

	extractor, workspace := fixtures.Prepared(t, objects, source, activity.ProviderGarmin)
	source.RawActivity = "file:///not-opened-by-batch-readers.zip"
	first, err := extractor.Batch(t.Context(), source, workspace, activity.ArchivePosition{}, garminarchive.Extract)
	require.NoError(t, err)
	require.Len(t, first.Entries, 50)
	require.Equal(t, 50, first.Next.Index)
	require.False(t, first.Done)
	repeated, err := extractor.Batch(t.Context(), source, workspace, activity.ArchivePosition{}, garminarchive.Extract)
	require.NoError(t, err)
	require.Equal(t, first, repeated, "lost Activity completion must be safe to repeat from the same input")

	// Readers recover from the shared immutable directory and a compact cursor.
	last, err := extractor.Batch(t.Context(), source, workspace, first.Next, garminarchive.Extract)
	require.NoError(t, err)
	require.Len(t, last.Entries, 1)
	require.True(t, last.Done)
	require.Equal(t, 50, last.Entries[0].Index)
	require.Equal(t, 51, last.Next.Index)

	canceled, cancel := context.WithCancel(t.Context())
	cancel()

	_, err = extractor.Batch(canceled, source, workspace, first.Next, garminarchive.Extract)
	require.ErrorIs(t, err, context.Canceled)
	resumed, err := extractor.Batch(t.Context(), source, workspace, first.Next, garminarchive.Extract)
	require.NoError(t, err)
	require.Equal(t, last, resumed)
}

func TestPermanentReportsLinkCompletedBatchesWithoutRewritingAnIndex(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)
	extractor := archive.New(objects, "")
	source := activity.Import{UserID: uuid.New(), SHA256: "archive-one"}
	first, err := extractor.Record(t.Context(), activity.ArchiveReportBatch{
		Source: source, Items: []activity.ArchiveItemResult{{Index: 0, Filename: "first.fit"}},
	})
	require.NoError(t, err)

	batch := activity.ArchiveReportBatch{
		Source: source, Previous: &first,
		Items: []activity.ArchiveItemResult{{Index: 1, Filename: "second.fit"}},
	}
	second, err := extractor.Record(t.Context(), batch)
	require.NoError(t, err)
	repeated, err := extractor.Record(t.Context(), batch)
	require.NoError(t, err)
	require.Equal(t, second, repeated)
	data, err := objects.ReadArtifact(t.Context(), source.UserID, second)
	require.NoError(t, err)

	var report archive.Report
	require.NoError(t, json.Unmarshal(data, &report))
	require.Equal(t, &first, report.Previous)
	require.Equal(t, batch.Items, report.Items)
	data, err = objects.ReadArtifact(t.Context(), source.UserID, first)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, new(archive.Report)))

	batch.Source.SHA256 = "archive-two"
	_, err = extractor.Record(t.Context(), batch)
	require.ErrorIs(t, err, archive.ErrInvalidArchive)

	batch.Source.UserID = uuid.New()
	_, err = extractor.Record(t.Context(), batch)
	require.ErrorIs(t, err, activity.ErrInvalidReference)
}
