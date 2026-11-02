package archive_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/archive"
	fixtures "github.com/ericbutera/move/internal/testutil/archivefixtures"
	"github.com/ericbutera/move/internal/testutil/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestLargeCheckpointRemainsExternalAndHeartbeatSizeDoesNotGrow(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)
	extractor := archive.New(objects)
	source := activity.Import{UserID: uuid.New(), SHA256: strings.Repeat("a", 64)}

	checkpoint := archive.Checkpoint{
		Version: 1, Owner: source.UserID, ArchiveSHA256: source.SHA256,
		Provider: activity.ProviderGarmin, Part: 1, Total: archive.MaxActivities,
	}
	for range archive.MaxActivities / archive.BatchSize {
		checkpoint.Pages = append(checkpoint.Pages, activity.ObjectReference{
			URI: "file:///" + strings.Repeat("x", 512), SHA256: strings.Repeat("b", 64),
		})
	}

	reference, err := extractor.SaveCheckpoint(t.Context(), source, activity.ProviderGarmin, checkpoint)
	require.NoError(t, err)
	payload, err := json.Marshal(reference)
	require.NoError(t, err)
	require.Less(t, len(payload), archive.MaxHeartbeatBytes)
	external, err := objects.ReadArtifact(t.Context(), source.UserID, reference.State)
	require.NoError(t, err)
	require.Greater(t, len(external), 100*1024)
	restored, err := extractor.ReadCheckpoint(t.Context(), source, activity.ProviderGarmin, reference)
	require.NoError(t, err)
	require.Equal(t, checkpoint, restored)

	source.UserID = uuid.New()
	_, err = extractor.ReadCheckpoint(t.Context(), source, activity.ProviderGarmin, reference)
	require.ErrorIs(t, err, activity.ErrInvalidReference)
}

func TestCheckpointReferenceRejectsOversizedMissingAndMismatchedState(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)
	extractor := archive.New(objects)
	source, err := objects.WriteArchive(t.Context(), uuid.New(), "UploadedFiles_0.zip",
		bytes.NewReader(fixtures.ZIP(t, map[string][]byte{"ride.gpx": []byte("one")})))
	require.NoError(t, err)

	reference := archive.CheckpointReference{Version: 2, State: activity.ObjectReference{
		URI: source.RawActivity + "-missing.json", SHA256: source.SHA256,
	}}
	_, err = extractor.ReadCheckpoint(t.Context(), source, activity.ProviderGarmin, reference)
	require.ErrorIs(t, err, archive.ErrInvalidArchive)

	reference.State.URI = strings.Repeat("x", archive.MaxHeartbeatBytes)
	_, err = extractor.ReadCheckpoint(t.Context(), source, activity.ProviderGarmin, reference)
	require.ErrorIs(t, err, archive.ErrInvalidArchive)

	checkpoint := archive.Checkpoint{
		Version: 1, Owner: source.UserID, ArchiveSHA256: source.SHA256,
		Provider: activity.ProviderGarmin,
	}
	reference, err = extractor.SaveCheckpoint(t.Context(), source, activity.ProviderGarmin, checkpoint)
	require.NoError(t, err)
	_, err = extractor.ReadCheckpoint(t.Context(), source, activity.ProviderStrava, reference)
	require.ErrorIs(t, err, archive.ErrInvalidArchive)
	invalidJSON, err := objects.WriteArtifact(t.Context(), source.UserID, "checkpoint.json", func(writer io.Writer) error {
		_, writeErr := io.WriteString(writer, "invalid JSON")

		return writeErr
	})
	require.NoError(t, err)
	_, err = extractor.ReadCheckpoint(t.Context(), source, activity.ProviderGarmin,
		archive.CheckpointReference{Version: 2, State: invalidJSON})
	require.ErrorIs(t, err, archive.ErrInvalidArchive)

	reference.State.SHA256 = strings.Repeat("f", 64)
	_, err = extractor.ReadCheckpoint(t.Context(), source, activity.ProviderGarmin, reference)
	require.ErrorIs(t, err, activity.ErrInvalidRecording)
}

func TestSnapshotWriteFailureDoesNotAdvanceTheHeartbeat(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)
	extractor := archive.New(objects)
	source, err := objects.WriteArchive(t.Context(), uuid.New(), "UploadedFiles_0.zip",
		bytes.NewReader(fixtures.ZIP(t, map[string][]byte{"ride.gpx": []byte("one")})))
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	failWrite := true
	format := func(ctx context.Context, extraction *archive.Extraction, _ *zip.Reader) error {
		if err := extraction.Emit(ctx, activity.ArchiveEntry{Filename: "ride.gpx", Error: "invalid original"}); err != nil {
			return err
		}

		if failWrite {
			failWrite = false

			cancel()
		}

		return extraction.Advance(ctx, 1, 0)
	}

	var confirmed archive.CheckpointReference

	_, err = extractor.Resume(ctx, source, activity.ProviderGarmin, format, confirmed,
		func(reference archive.CheckpointReference) { confirmed = reference })
	require.ErrorIs(t, err, context.Canceled)
	restored, err := extractor.ReadCheckpoint(t.Context(), source, activity.ProviderGarmin, confirmed)
	require.NoError(t, err)
	require.Zero(t, restored.Total)
	manifest, err := extractor.Resume(t.Context(), source, activity.ProviderGarmin, format, confirmed, nil)
	require.NoError(t, err)
	require.Equal(t, 1, manifest.Total)
}
