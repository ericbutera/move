package recording

import "github.com/ericbutera/move/internal/activity"

// Distance measures a spherical edge between two validated coordinate pairs.
// Consumers share the recording normalizer's Earth radius and distance rule.
func Distance(first, second activity.Sample) float64 { return haversine(first, second) }

// RouteGeometry is a full static route, independent of activity counters and clocks.
type RouteGeometry struct {
	Samples         []activity.Sample
	DistancesMeters []float64
	DistanceMeters  float64
}

// NormalizeRoute validates one continuous geometry and preserves source order,
// repeated coordinates and nullable elevation. Time/progress classification is an
// activity-normalization concern; a static route does not infer activity timing.
func NormalizeRoute(samples []activity.Sample) (RouteGeometry, error) {
	result := RouteGeometry{Samples: make([]activity.Sample, 0, len(samples))}
	if len(samples) < 2 {
		return result, Invalid("route requires two points")
	}

	for index, sample := range samples {
		lat, lon := Coordinate(sample.Latitude, sample.Longitude)
		if lat == nil || lon == nil || (index > 0 && sample.Break) {
			return RouteGeometry{}, Invalid("route must have continuous valid coordinates")
		}

		point := activity.Sample{Latitude: lat, Longitude: lon, Elevation: Number(sample.Elevation), Break: index == 0}

		result.Samples = append(result.Samples, point)
		if index > 0 {
			result.DistanceMeters += Distance(result.Samples[index-1], point)
		}

		result.DistancesMeters = append(result.DistancesMeters, result.DistanceMeters)
	}

	if result.DistanceMeters <= 0 {
		return RouteGeometry{}, Invalid("route requires distinct coordinates")
	}

	return result, nil
}
