package bucket_test

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/storage/bucket"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gocloud.dev/blob"
	"gocloud.dev/blob/fileblob"
)

func localBucket(t *testing.T) (*bucket.Bucket, *blob.Bucket) {
	t.Helper()
	directory := t.TempDir()
	storage, err := bucket.OpenLocal(directory)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, storage.Close()) })

	reader, err := fileblob.OpenBucket(directory, nil)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, reader.Close()) })

	return storage, reader
}

func TestStreamPublishReadAndOwnerIsolation(t *testing.T) {
	t.Parallel()
	storage, _ := localBucket(t)
	owner := uuid.New()
	source, err := storage.WriteArchive(t.Context(), owner, "history.ZIP", strings.NewReader("archive"))
	require.NoError(t, err)
	retained, err := storage.ArchiveSource(t.Context(), owner, source.SHA256)
	require.NoError(t, err)
	require.Equal(t, source, retained)
	opened, err := storage.OpenArchive(t.Context(), source, t.TempDir())
	require.NoError(t, err)

	var data [3]byte

	_, err = opened.ReadAt(data[:], 2)
	require.NoError(t, err)
	require.Equal(t, "chi", string(data[:]))
	require.NoError(t, opened.Close())
	_, err = storage.ArchiveSource(t.Context(), uuid.New(), source.SHA256)
	require.ErrorIs(t, err, activity.ErrNotFound)

	source.SHA256 = strings.Repeat("0", 64)
	_, err = storage.OpenArchive(t.Context(), source, t.TempDir())
	require.ErrorIs(t, err, activity.ErrInvalidRecording)
}

func TestStreamFailurePublishesNothing(t *testing.T) {
	t.Parallel()

	for name, produce := range map[string]func(io.Writer) error{
		"too large": func(writer io.Writer) error {
			_, err := writer.Write([]byte("longer"))

			return err
		},
		"partial failure": func(writer io.Writer) error {
			_, err := writer.Write([]byte("ok"))

			return errors.Join(err, io.ErrUnexpectedEOF)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			storage, reader := localBucket(t)
			_, err := bucket.WriteStream(t.Context(), storage, uuid.New(), "failed.zip", 4, produce)
			require.Error(t, err)

			iterator := reader.List(nil)
			_, err = iterator.Next(t.Context())
			require.ErrorIs(t, err, io.EOF, "neither a partial final object nor a pending object may remain")
		})
	}
}
