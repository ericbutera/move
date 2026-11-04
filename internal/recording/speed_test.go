package recording_test

import (
	"math"
	"testing"

	"github.com/ericbutera/move/internal/recording"
	"github.com/stretchr/testify/require"
)

func TestSpeedFromDistancePreservesMissingAndZero(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name                    string
		distance, seconds, want *float64
	}{
		{"elapsed", new(600.0), new(60.0), new(10.0)},
		{"timer", new(600.0), new(40.0), new(15.0)},
		{"stationary", new(0.0), new(40.0), new(0.0)},
		{"missing distance", nil, new(60.0), nil},
		{"missing duration", new(600.0), nil, nil},
		{"zero duration", new(600.0), new(0.0), nil},
		{"negative distance", new(-1.0), new(60.0), nil},
		{"negative duration", new(600.0), new(-1.0), nil},
		{"nonfinite duration", new(600.0), new(math.Inf(1)), nil},
		{"nonfinite distance", new(math.NaN()), new(60.0), nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			require.Equal(t, test.want, recording.SpeedFromDistance(test.distance, test.seconds))
		})
	}
}
