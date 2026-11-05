package segment_test

import (
	"os"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/segment"
	"github.com/stretchr/testify/require"
)

func TestDecodedRouteMetrics(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile("testdata/route.gpx")
	require.NoError(t, err)

	for _, test := range []struct {
		name, replacement string
		change, grade     *float64
	}{
		{"climbing", "<ele>203</ele>", new(3.0), new(1.34898)},
		{"descending", "<ele>190</ele>", new(-10.0), new(-4.49661)},
		{"missing endpoint", "", nil, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			content := strings.Replace(string(data), "<ele>201</ele>", test.replacement, 1)
			value, err := segment.Decode(t.Context(), "route.gpx", []byte(content))
			require.NoError(t, err)
			require.Equal(t, test.change, value.ElevationChangeM)

			if test.grade == nil {
				require.Nil(t, value.AverageGradePercent)

				return
			}

			require.InDelta(t, *test.grade, *value.AverageGradePercent, 0.00001)
		})
	}
}
