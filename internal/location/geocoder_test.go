package location_test

import (
	"math"
	"strings"
	"testing"

	"github.com/ericbutera/move/internal/location"
)

func TestOfflineReverse(t *testing.T) {
	t.Parallel()

	geocoder := location.NewGeocoder()

	for _, test := range []struct {
		name     string
		lat, lon float64
		expected string
	}{
		{name: "Portland", lat: 45.523, lon: -122.676, expected: "Portland, Oregon"},
		{name: "Traverse City", lat: 44.7631, lon: -85.6206, expected: "Traverse City, Michigan"},
		{name: "invalid", lat: math.NaN(), lon: 0, expected: ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			name, err := geocoder.Reverse(t.Context(), test.lat, test.lon)
			if err != nil || name != test.expected {
				t.Fatalf("place = %q; expected %q: %v", name, test.expected, err)
			}

			if strings.Contains(name, "122.676") {
				t.Fatal("coordinate substituted for place")
			}
		})
	}
}
