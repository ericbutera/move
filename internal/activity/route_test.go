package activity_test

import (
	"testing"

	"github.com/ericbutera/move/internal/activity"
	"github.com/stretchr/testify/require"
)

func TestRouteDisplayBoundsDistinguishMissingAndUnavailableGeometry(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name           string
		parts, points  int
		status, reason string
	}{
		{"no GPS", 0, 0, "empty", ""},
		{"small", 1, 2, "ready", ""},
		{"exact point limit", 1, activity.MaxRouteDisplayPoints, "ready", ""},
		{"too many points", 1, activity.MaxRouteDisplayPoints + 1, "unavailable", "point_limit"},
		{"exact part limit", activity.MaxRouteDisplayParts, 2000, "ready", ""},
		{"too many parts", activity.MaxRouteDisplayParts + 1, 2002, "unavailable", "part_limit"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			result := activity.NewRouteDisplay(test.parts, test.points)
			require.Equal(t, []string{test.status, test.reason}, []string{result.Status, result.UnavailableReason})
			require.Empty(t, result.Parts)
		})
	}
}
