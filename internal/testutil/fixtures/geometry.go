package fixtures

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// Geometry pins an independent full-curve distance and coordinate-only fingerprint.
type Geometry struct {
	File              string  `json:"file"`
	DistanceM         float64 `json:"distance_m"`
	EndpointDistanceM float64 `json:"endpoint_distance_m"`
	SHA256            string  `json:"geometry_sha256"`
}

func SegmentGeometry(t *testing.T) map[string]Geometry {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(directory(t), "segment-geometry.json"))
	require.NoError(t, err)

	var rows []Geometry
	require.NoError(t, json.Unmarshal(data, &rows))

	result := make(map[string]Geometry, len(rows))
	for _, row := range rows {
		require.NotContains(t, result, row.File)
		result[row.File] = row
	}

	return result
}
