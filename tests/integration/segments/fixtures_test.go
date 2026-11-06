//go:build integration

package segments_test

import (
	"path/filepath"
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/ericbutera/move/internal/testutil/fixtures"
	teststorage "github.com/ericbutera/move/tests/integration/internal/storage"
	"github.com/stretchr/testify/require"
)

func TestRealOverlappingDefinitionsKeepSeparateFullGeometry(t *testing.T) {
	t.Parallel()

	client := teststorage.Client(t)
	owner := teststorage.User(t, client)
	repository := segments.New(client)
	definitions := map[string]segment.Definition{}

	for _, source := range fixtures.Files(t, "segments") {
		definition, err := segment.Decode(t.Context(), filepath.Base(source.File),
			fixtures.Read(t, source))
		require.NoError(t, err)

		definition.SHA256, definition.SourceURI = source.SHA256, "file:///"+source.File
		saved, err := repository.Create(t.Context(), owner, definition)
		require.NoError(t, err)

		require.Equal(t, definition.ElevationChangeM, saved.ElevationChangeM)
		require.Equal(t, definition.AverageGradePercent, saved.AverageGradePercent)
		definition.SavedSegment = saved
		definitions[saved.Title] = definition
		assertStoredGeometry(t, client, saved.ID, definition.Points)
	}

	rows, err := repository.FindPage(t.Context(), owner, models.SegmentListRequest{Limit: 100})
	require.NoError(t, err)
	require.Len(t, rows, len(definitions))

	short, full := definitions["FMR"], definitions["FMR Full"]
	require.NotEqual(t, short.ID, full.ID)
	require.Less(t, short.DistanceMeters, full.DistanceMeters)
	require.ErrorIs(t, repository.Delete(t.Context(), short.Reference(owner)), segment.ErrImmutable)
	assertStoredGeometry(t, client, full.ID, full.Points)
}
