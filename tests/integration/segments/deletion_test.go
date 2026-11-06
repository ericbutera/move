//go:build integration

package segments_test

import (
	"os"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/segment"
	"github.com/stretchr/testify/require"
)

func segmentDefinition(t *testing.T) segment.Definition {
	t.Helper()
	data, err := os.ReadFile("../../../internal/segment/testdata/route.gpx")
	require.NoError(t, err)
	definition, err := segment.Decode(t.Context(), "route.gpx", data)
	require.NoError(t, err)
	definition.SHA256, definition.SourceURI = strings.Repeat("a", 64), "file:///original.gpx"
	return definition
}
