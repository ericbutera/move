package archive_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/ericbutera/move/internal/archive"
	fixtures "github.com/ericbutera/move/internal/testutil/archivefixtures"
	"github.com/ericbutera/move/internal/testutil/storage"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func cursorArchive(t *testing.T) (*archive.Extractor, activity.Import, activity.ArchiveWorkspace) {
	t.Helper()
	objects := storage.Objects(t)
	source, err := objects.WriteArchive(t.Context(), uuid.New(), "history.zip",
		bytes.NewReader(fixtures.ZIP(t, map[string][]byte{"ride.gpx": []byte("native")})))
	require.NoError(t, err)

	extractor, workspace := fixtures.Prepared(t, objects, source, activity.ProviderGarmin)

	return extractor, source, workspace
}

func TestBatchStopsBeforeItsEncodedByteBudgetAndLeavesTheNextEntryUnread(t *testing.T) {
	t.Parallel()
	extractor, source, workspace := cursorArchive(t)
	read := func(_ context.Context, extraction *archive.Extraction, _ *archive.Tree) error {
		for index := extraction.Position().Index; index < archive.BatchSize; index++ {
			err := extraction.Emit(activity.ArchiveEntry{
				Source: &activity.Source{UserID: source.UserID, RawActivity: strings.Repeat("<", 1000)},
			})
			if err != nil {
				return err
			}

			extraction.Advance(index + 1)
		}

		extraction.Complete()

		return nil
	}
	batch, err := extractor.Batch(t.Context(), source, workspace, activity.ArchivePosition{}, read)
	require.NoError(t, err)
	require.NotEmpty(t, batch.Entries)
	require.Less(t, len(batch.Entries), archive.BatchSize)
	require.Equal(t, len(batch.Entries), batch.Next.Index)
	require.False(t, batch.Done)
	size, err := activity.ArchivePayloadSize(batch)
	require.NoError(t, err)
	require.Less(t, size, activity.MaxArchivePayloadBytes/2)
	resumed, err := extractor.Batch(t.Context(), source, workspace, batch.Next, read)
	require.NoError(t, err)
	require.Equal(t, batch.Next.Index, resumed.Entries[0].Index)
}

func TestArchiveRejectsAnOversizedSingleDescriptorAndInvalidCursor(t *testing.T) {
	t.Parallel()
	extractor, source, workspace := cursorArchive(t)
	_, err := extractor.Batch(t.Context(), source, workspace, activity.ArchivePosition{},
		func(_ context.Context, extraction *archive.Extraction, _ *archive.Tree) error {
			return extraction.Emit(activity.ArchiveEntry{
				Source: &activity.Source{RawActivity: strings.Repeat("x", activity.MaxArchivePayloadBytes)},
			})
		})
	require.ErrorIs(t, err, activity.ErrArchivePayloadTooLarge)

	for _, position := range []activity.ArchivePosition{{Index: -1}, {Part: archive.MaxEntries + 1}, {Members: -1}} {
		require.ErrorIs(t, archive.ValidatePosition(position), archive.ErrInvalidArchive)
	}
}
