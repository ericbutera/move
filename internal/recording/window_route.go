package recording

import "github.com/ericbutera/move/internal/activity"

// WindowRoute projects only saved accepted GPS edges inside an inclusive source window.
// Full observations remain intact; oversized overlays have an explicit unavailable result.
func WindowRoute(samples []activity.Sample, decisions []SampleDecision, bounds [2]int) (activity.Route, error) {
	if err := ValidateWindow(samples, decisions, bounds); err != nil {
		return activity.Route{}, err
	}

	parts := []activity.RoutePart{}
	part := activity.RoutePart{Points: []activity.Coordinate{}}
	previous, count := -1, 0

	for index := bounds[0]; index <= bounds[1]; index++ {
		sample, decision := samples[index], decisions[index]
		if !decision.GPSAccepted || !hasPosition(&sample) {
			continue
		}

		if decision.GPSPrevious == nil || *decision.GPSPrevious != previous {
			if len(part.Points) < 2 {
				count -= len(part.Points)
			}

			if len(part.Points) >= 2 {
				parts = append(parts, part)
			}

			part = activity.RoutePart{Points: []activity.Coordinate{}}
		}

		part.Points = append(part.Points, activity.Coordinate{Latitude: *sample.Latitude, Longitude: *sample.Longitude})

		previous, count = index, count+1
		if count > activity.MaxRouteDisplayPoints ||
			(len(parts) >= activity.MaxRouteDisplayParts && len(part.Points) >= 2) {
			return activity.NewRouteDisplay(len(parts)+1, count), nil
		}
	}

	if len(part.Points) >= 2 {
		parts = append(parts, part)
	}

	result := activity.NewRouteDisplay(len(parts), count)
	result.Parts = parts

	return result, nil
}
