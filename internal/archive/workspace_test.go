package archive_test

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/archive"
	garminarchive "github.com/ericbutera/move/internal/integrations/garmin/archive"
	fixtures "github.com/ericbutera/move/internal/testutil/archivefixtures"
	"github.com/ericbutera/move/internal/testutil/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestWorkspacePreparationAndCleanupPreservePermanentSources(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)
	directory := t.TempDir()
	extractor := archive.New(objects, directory)
	source, err := objects.WriteArchive(t.Context(), uuid.New(), "UploadedFiles_0.zip",
		bytes.NewReader(fixtures.ZIP(t, map[string][]byte{"ride.gpx": []byte("native original")})))
	require.NoError(t, err)

	first := activity.ArchiveWorkspace{ID: source.SHA256}

	second := activity.ArchiveWorkspace{ID: source.SHA256[:63] + "0"}
	if second.ID == first.ID {
		second.ID = source.SHA256[:63] + "1"
	}

	require.NoError(t, extractor.Prepare(t.Context(), source, first, nil))
	require.NoError(t, extractor.Prepare(t.Context(), source, second, nil))
	// Reusing a published result does not require reopening the source ZIP.
	require.NoError(t, archive.New(nil, directory).Prepare(t.Context(), source, first, nil))
	batch, err := extractor.Batch(t.Context(), source, first, activity.ArchivePosition{}, garminarchive.Extract)
	require.NoError(t, err)
	require.Len(t, batch.Entries, 1)
	retained := activity.Import(*batch.Entries[0].Source)

	require.NoError(t, extractor.Cleanup(t.Context(), source, first))
	require.NoError(t, extractor.Cleanup(t.Context(), source, first), "cleanup must be idempotent")
	_, err = os.Stat(filepath.Join(directory, "v1", source.UserID.String(), source.SHA256, first.ID))
	require.ErrorIs(t, err, os.ErrNotExist)
	other, err := extractor.Batch(t.Context(), source, second, activity.ArchivePosition{}, garminarchive.Extract)
	require.NoError(t, err, "another import's prepared directory must remain intact")
	require.Equal(t, batch, other)
	raw, err := objects.ReadRawActivity(t.Context(), retained)
	require.NoError(t, err)
	require.Equal(t, []byte("native original"), raw)
	original, err := objects.OpenArchive(t.Context(), source, t.TempDir())
	require.NoError(t, err, "cleanup must never remove the retained ZIP")
	require.NoError(t, original.Close())
	require.NoError(t, extractor.Cleanup(t.Context(), source, second))
}

func TestFailedPreparationDoesNotPublishPartialFiles(t *testing.T) {
	t.Parallel()

	for name, header := range map[string]zip.FileHeader{
		"traversal":      {Name: "../outside.gpx"},
		"expanded limit": {Name: "too-big.bin", UncompressedSize64: uint64(archive.MaxExpandedBytes + 1)},
		"symlink":        symlinkHeader(),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			objects := storage.Objects(t)

			var data bytes.Buffer

			writer := zip.NewWriter(&data)
			_, err := writer.CreateRaw(&header)
			require.NoError(t, err)
			require.NoError(t, writer.Close())
			source, err := objects.WriteArchive(t.Context(), uuid.New(), "history.zip", bytes.NewReader(data.Bytes()))
			require.NoError(t, err)
			directory := t.TempDir()
			extractor := archive.New(objects, directory)
			workspace := activity.ArchiveWorkspace{ID: source.SHA256}
			err = extractor.Prepare(t.Context(), source, workspace, nil)
			require.ErrorIs(t, err, archive.ErrInvalidArchive)

			root := filepath.Join(directory, "v1", source.UserID.String(), source.SHA256, workspace.ID)
			entries, err := os.ReadDir(root)
			require.NoError(t, err)
			require.Len(t, entries, 1, "only the workspace lock may remain before CleanupArchive")
			require.Equal(t, ".prepare.lock", entries[0].Name())
			require.NoError(t, extractor.Cleanup(t.Context(), source, workspace))
		})
	}
}

func symlinkHeader() zip.FileHeader {
	header := zip.FileHeader{Name: "outside"}
	header.SetMode(fs.ModeSymlink | 0o777)

	return header
}

func TestWorkspaceRejectsUnsafeIdentityAndCanceledPreparation(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)
	source, err := objects.WriteArchive(t.Context(), uuid.New(), "history.zip",
		bytes.NewReader(fixtures.ZIP(t, map[string][]byte{"ride.gpx": []byte("native")})))
	require.NoError(t, err)
	extractor := archive.New(objects, t.TempDir())
	err = extractor.Cleanup(t.Context(), source, activity.ArchiveWorkspace{ID: "../outside"})
	require.ErrorIs(t, err, activity.ErrInvalidReference)
	canceled, cancel := context.WithCancel(t.Context())
	cancel()

	workspace := activity.ArchiveWorkspace{ID: source.SHA256}
	err = extractor.Prepare(canceled, source, workspace, nil)
	require.ErrorIs(t, err, context.Canceled)
	require.NoError(t, extractor.Cleanup(t.Context(), source, workspace))
}

func TestPreparationDiscardsAnInterruptedAttemptBeforeRebuilding(t *testing.T) {
	t.Parallel()
	objects := storage.Objects(t)
	source, err := objects.WriteArchive(t.Context(), uuid.New(), "history.zip",
		bytes.NewReader(fixtures.ZIP(t, map[string][]byte{"ride.gpx": []byte("native")})))
	require.NoError(t, err)
	directory := t.TempDir()
	workspace := activity.ArchiveWorkspace{ID: source.SHA256}
	root := filepath.Join(directory, "v1", source.UserID.String(), source.SHA256, workspace.ID)
	abandoned := filepath.Join(root, ".building-interrupted")
	require.NoError(t, os.MkdirAll(abandoned, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(abandoned, "partial"), []byte("unfinished"), 0o600))

	extractor := archive.New(objects, directory)
	require.NoError(t, extractor.Prepare(t.Context(), source, workspace, nil))

	_, err = os.Stat(abandoned)
	require.ErrorIs(t, err, os.ErrNotExist)
	tree, err := archive.OpenTree(t.Context(), filepath.Join(root, "ready"))
	require.NoError(t, err)
	require.Len(t, tree.Files, 1)
	require.Equal(t, "ride.gpx", tree.Files[0].Name)
	file, err := tree.Files[0].Open()
	require.NoError(t, err)

	writer, writable := file.(io.Writer)
	require.True(t, writable)

	_, err = writer.Write([]byte("mutation"))
	require.Error(t, err, "processing file handles must be read-only, including when tests run as root")
	require.NoError(t, file.Close())
	require.NoError(t, extractor.Cleanup(t.Context(), source, workspace))
}
