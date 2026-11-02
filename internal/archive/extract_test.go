package archive_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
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
			_, err = archive.New(objects).Extract(t.Context(), source, activity.ProviderStrava, stravaarchive.Extract)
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
	manifest, err := extractor.Extract(t.Context(), source, activity.ProviderGarmin, garminarchive.Extract)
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

func TestManifestIndexReadsOnlyTheSelectedPageAndSupportsLegacyResults(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)
	owner := uuid.New()
	page, err := objects.WriteArtifact(t.Context(), owner, "extracted.jsonl", func(writer io.Writer) error {
		return json.NewEncoder(writer).Encode(activity.ArchiveEntry{Index: 50, Error: "unsupported"})
	})
	require.NoError(t, err)
	index, err := objects.WriteArtifact(t.Context(), owner, "activities.json", func(writer io.Writer) error {
		return json.NewEncoder(writer).Encode([]activity.ObjectReference{{URI: "missing-first-page"}, page})
	})
	require.NoError(t, err)

	source := activity.Import{UserID: owner}
	manifest := activity.ArchiveManifest{Version: 2, URI: index.URI, SHA256: index.SHA256, Total: 51}
	batch, err := archive.New(objects).Batch(t.Context(), source, manifest, 50)
	require.NoError(t, err, "reading page two must not open page one")
	require.True(t, batch.Done)
	require.Len(t, batch.Entries, 1)
	_, err = archive.New(objects).Batch(t.Context(), source, manifest, 1)
	require.ErrorIs(t, err, archive.ErrInvalidArchive)
	legacy, err := objects.WriteArtifact(t.Context(), owner, "activities.jsonl", func(writer io.Writer) error {
		return json.NewEncoder(writer).Encode(activity.ArchiveEntry{Error: "unsupported"})
	})
	require.NoError(t, err)
	batch, err = archive.New(objects).Batch(t.Context(), source,
		activity.ArchiveManifest{URI: legacy.URI, SHA256: legacy.SHA256, Total: 1}, 0)
	require.NoError(t, err)
	require.True(t, batch.Done)
	require.Len(t, batch.Entries, 1)
}

func TestReportPagesAccumulateInAnExternalArchiveBoundIndex(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)
	extractor := archive.New(objects)
	source := activity.Import{UserID: uuid.New(), SHA256: "archive-one"}
	first, err := extractor.Record(t.Context(), activity.ArchiveReportBatch{
		Version: 1, Source: source,
		Items: []activity.ArchiveItemResult{{Index: 0, Filename: "first.fit"}},
	})
	require.NoError(t, err)

	secondBatch := activity.ArchiveReportBatch{
		Version: 1, Source: source, Previous: &first,
		Items: []activity.ArchiveItemResult{{Index: 1, Filename: "second.fit"}},
	}
	second, err := extractor.Record(t.Context(), secondBatch)
	require.NoError(t, err)
	repeated, err := extractor.Record(t.Context(), secondBatch)
	require.NoError(t, err)
	require.Equal(t, second, repeated)
	data, err := objects.ReadArtifact(t.Context(), source.UserID, second)
	require.NoError(t, err)

	var index struct {
		Pages []activity.ObjectReference `json:"pages"`
	}
	require.NoError(t, json.Unmarshal(data, &index))
	require.Len(t, index.Pages, 2)

	secondBatch.Source.SHA256 = "archive-two"
	_, err = extractor.Record(t.Context(), secondBatch)
	require.ErrorIs(t, err, archive.ErrInvalidArchive)
}
