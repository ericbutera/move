package segment_test

import (
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/segment"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func builderSource() segment.BuilderSource {
	return segment.BuilderSource{ActivityID: uuid.MustParse("11111111-1111-4111-8111-111111111111"), RecordingID: uuid.MustParse("22222222-2222-4222-8222-222222222222"), SHA256: strings.Repeat("a", 64), PartNo: 2, FirstSample: 4, LastSample: 9}
}

func builderPoints() []segment.BuilderPoint {
	return []segment.BuilderPoint{{SampleNo: 4, Latitude: 45, Longitude: -85, Elevation: new(0.0)}, {SampleNo: 9, Latitude: 45.001, Longitude: -85.001}}
}

func TestBuilderGPXRetainsStableSourceAndRoundTripsItsSelectedGeometry(t *testing.T) {
	t.Parallel()

	source, points := builderSource(), builderPoints()
	data, err := segment.BuilderGPX("Pine & Oak <north>", source, points)
	require.NoError(t, err)
	again, err := segment.BuilderGPX("Pine & Oak <north>", source, points)
	require.NoError(t, err)
	require.Equal(t, data, again)
	parsed, err := segment.Decode(t.Context(), "crop.gpx", data)
	require.NoError(t, err)
	require.Equal(t, "Pine & Oak <north>", parsed.Title)
	require.Len(t, parsed.Points, 2)
	require.Equal(t, new(0.0), parsed.Points[0].Elevation)
	require.Nil(t, parsed.Points[1].Elevation)
	require.Contains(t, string(data), source.SHA256)
	require.NotContains(t, string(data), "<time>")
}

func TestBuilderGPXRejectsIncompleteWindows(t *testing.T) {
	t.Parallel()

	_, err := segment.BuilderGPX("Hill", builderSource(), builderPoints()[:1])
	require.ErrorIs(t, err, segment.ErrInvalid)

	source := builderSource()
	source.LastSample++
	_, err = segment.BuilderGPX("Hill", source, builderPoints())
	require.ErrorIs(t, err, segment.ErrInvalid)
}
