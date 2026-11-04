package fixtures

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// SegmentMatches pins reviewed source sample windows, including explicit negative pairs.
// Original bytes and sample ordering remain pinned by recordings.json.
func SegmentMatches(t *testing.T) map[string]map[string][][2]int {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(directory(t), "segment-matches.json"))
	require.NoError(t, err)

	var matrix map[string]map[string][][2]int
	require.NoError(t, json.Unmarshal(data, &matrix))
	rides, definitions := Files(t, "rides"), Files(t, "segments")
	require.Len(t, matrix, len(rides))

	for _, ride := range rides {
		require.Contains(t, matrix, ride.File)
		require.Len(t, matrix[ride.File], len(definitions))

		for _, definition := range definitions {
			require.Contains(t, matrix[ride.File], definition.File)
		}
	}

	return matrix
}
