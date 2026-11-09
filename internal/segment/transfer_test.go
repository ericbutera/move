package segment_test

import (
	"encoding/json"
	"math"
	"os"
	"testing"

	"github.com/ericbutera/move/internal/segment"
	"github.com/stretchr/testify/require"
)

func transferFixture(t *testing.T) segment.TransferEntry {
	t.Helper()

	data, err := os.ReadFile("testdata/transfer.json")
	require.NoError(t, err)

	var collection segment.Collection
	require.NoError(t, json.Unmarshal(data, &collection))
	require.Equal(t, segment.CollectionFormat, collection.Format)

	return collection.Segments[0]
}

func TestTransferFixtureUsesNativeGPXAndPreservesMode(t *testing.T) {
	t.Parallel()
	entry := transferFixture(t)
	require.NoError(t, entry.Validate())
	data, err := entry.GPX()
	require.NoError(t, err)
	definition, err := segment.Decode(t.Context(), "transferred.gpx", data)
	require.NoError(t, err)
	require.Len(t, definition.Points, 3)
	require.InDelta(t, 175.0, *definition.Points[1].Elevation, 0.0001)
	require.True(t, entry.Matches("dh", definition.Points))
	require.False(t, entry.Matches("xc", definition.Points))
	entry.Points[0].Elevation = nil
	entry.Title = "Renamed"
	require.True(t, entry.Matches("dh", definition.Points))
	entry.Points[0], entry.Points[2] = entry.Points[2], entry.Points[0]
	require.False(t, entry.Matches("dh", definition.Points))
}

func TestTransferRejectsInvalidDefinitions(t *testing.T) {
	t.Parallel()

	changes := []func(*segment.TransferEntry){
		func(entry *segment.TransferEntry) { entry.Title = " " },
		func(entry *segment.TransferEntry) { entry.Mode = "other" },
		func(entry *segment.TransferEntry) { entry.Points = entry.Points[:1] },
		func(entry *segment.TransferEntry) { entry.Points[0].Latitude = 91 },
		func(entry *segment.TransferEntry) { entry.Points[0].Longitude = math.Inf(1) },
		func(entry *segment.TransferEntry) { entry.Points[0].Elevation = new(math.NaN()) },
	}
	for _, change := range changes {
		entry := transferFixture(t)
		change(&entry)
		require.ErrorIs(t, entry.Validate(), segment.ErrInvalid)
	}
}
