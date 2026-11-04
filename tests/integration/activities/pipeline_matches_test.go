//go:build integration

package activities_test

import (
	"path/filepath"
	"testing"

	"github.com/ericbutera/move/internal/api/models"
	"github.com/ericbutera/move/internal/segment"
	"github.com/ericbutera/move/internal/storage/segments"
	"github.com/ericbutera/move/internal/testutil/fixtures"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func saveNativeSegmentDefinitions(t *testing.T, repository *segments.Repository, owner uuid.UUID) map[uuid.UUID]string {
	t.Helper()

	result := map[uuid.UUID]string{}
	for _, source := range fixtures.Files(t, "segments") {
		definition, err := segment.Decode(t.Context(), filepath.Base(source.File), fixtures.Read(t, source))
		require.NoError(t, err)
		definition.SHA256, definition.SourceURI = source.SHA256, "file:///segment/"+source.File
		saved, err := repository.Create(t.Context(), owner, definition)
		require.NoError(t, err)
		result[saved.ID] = source.File
	}

	return result
}

func assertNativeSegmentWindows(t *testing.T, definitions map[uuid.UUID]string, analysis models.ActivityAnalysis) {
	t.Helper()

	actual := map[string][][2]int{}
	for _, file := range definitions {
		actual[file] = [][2]int{}
	}

	for _, effort := range analysis.SegmentEfforts {
		require.Contains(t, definitions, effort.SegmentID)
		file := definitions[effort.SegmentID]
		actual[file] = append(actual[file], [2]int{effort.FirstSample, effort.LastSample})
	}

	require.Equal(t, analysis.SegmentEffortCount, len(analysis.SegmentEfforts), "fixture must fit one API page")
	require.Equal(t, fixtures.SegmentMatches(t)["rides/City Climbing 5k.fit"], actual)
}
