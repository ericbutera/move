package segment_test

import (
	"os"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/segment"
	"github.com/stretchr/testify/require"
)

func TestDecodeSegmentRoutes(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		filename, title, format string
		count                   int
	}{
		{"route.gpx", "Connector", "gpx", 3}, {"course.tcx", "Connector course", "tcx", 2},
	} {
		t.Run(test.filename, func(t *testing.T) {
			t.Parallel()

			data, err := os.ReadFile("testdata/" + test.filename)
			require.NoError(t, err)
			value, err := segment.Decode(t.Context(), test.filename, data)
			require.NoError(t, err)
			require.Equal(t, test.title, value.Title)
			require.Equal(t, test.format, value.Format)
			require.Equal(t, "xc", value.Mode)
			require.InDelta(t, 222.39, value.DistanceMeters, 0.1)
			require.Len(t, value.Points, test.count)
			assertPointDistances(t, value)
			require.InDelta(t, 222.39/float64(test.count-1), value.Points[1].DistanceMeters, 0.1)
			require.InDelta(t, 45.0, value.Points[0].Latitude, 0.000001)
		})
	}
}

func TestInvalidSegmentGeometryIsRejected(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile("testdata/route.gpx")
	require.NoError(t, err)

	for _, test := range []struct{ name, filename, content string }{
		{"unsupported", "route.fit", string(data)},
		{"mismatched format", "route.tcx", string(data)},
		{"empty", "route.gpx", ""},
		{"malformed", "route.gpx", "<gpx>"},
		{"missing coordinate", "route.gpx", strings.ReplaceAll(string(data), ` lat="45"`, "")},
		{"out of range", "route.gpx", strings.ReplaceAll(string(data), `lat="45"`, `lat="95"`)},
		{"discontinuous", "route.gpx", strings.ReplaceAll(string(data),
			`<trkpt lat="45.001"`, `</trkseg><trkseg><trkpt lat="45.001"`)},
		{"stationary", "route.gpx", strings.ReplaceAll(strings.ReplaceAll(string(data), "45.001", "45"), "45.002", "45")},
		{"oversize", "route.gpx", strings.Repeat("x", segment.MaxFileBytes+1)},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			_, err := segment.Decode(t.Context(), test.filename, []byte(test.content))
			require.ErrorIs(t, err, segment.ErrInvalid)
		})
	}
}

func TestTCXActivityGeometryAndFilenameFallback(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile("testdata/course.tcx")
	require.NoError(t, err)

	content := strings.ReplaceAll(string(data), "Courses", "Activities")
	content = strings.ReplaceAll(content, "Course", "Activity")
	content = strings.ReplaceAll(content, "<Name>Connector course</Name>", "<Lap>")
	content = strings.ReplaceAll(content, "</Activity>", "</Lap></Activity>")
	value, err := segment.Decode(t.Context(), `C:\routes\connector.TCX`, []byte(content))
	require.NoError(t, err)
	require.Equal(t, "connector", value.Title)
	require.Equal(t, "connector.TCX", value.OriginalFilename)
	require.InDelta(t, 222.39, value.DistanceMeters, 0.1)
}
