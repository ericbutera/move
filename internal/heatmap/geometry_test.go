package heatmap_test

import (
	"testing"

	"github.com/ericbutera/move/internal/heatmap"
	"github.com/stretchr/testify/require"
)

func TestClippedGeometryKeepsDisconnectedLinesAndIgnoresBoundaryPoints(t *testing.T) {
	t.Parallel()

	raw := []byte(`{"type":"GeometryCollection","geometries":[{"type":"Point","coordinates":[0,0]},{"type":"LineString","coordinates":[[1,2],[3,4]]},{"type":"GeometryCollection","geometries":[{"type":"MultiLineString","coordinates":[[[5,6],[7,8]],[[9,10],[11,12]]]}]}]}`)
	lines, err := heatmap.DecodeLines(raw)
	require.NoError(t, err)
	require.Equal(t, [][][]float64{{{1, 2}, {3, 4}}, {{5, 6}, {7, 8}}, {{9, 10}, {11, 12}}}, lines)
}

func TestClippedGeometryHandlesEmptyAndInvalidInput(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{`{"type":"GeometryCollection","geometries":[]}`, `{"type":"Point","coordinates":[0,0]}`} {
		lines, err := heatmap.DecodeLines([]byte(raw))
		require.NoError(t, err)
		require.Empty(t, lines)
	}

	_, err := heatmap.DecodeLines([]byte(`{"type":"LineString","coordinates":"invalid"}`))
	require.Error(t, err)
}
