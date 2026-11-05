package recording

import "github.com/ericbutera/move/internal/activity"

// WindowRouteResult retains exact accepted source sizes even when the display is unavailable.
type WindowRouteResult struct {
	activity.Route

	SourcePartCount, SourcePointCount int
}

// WindowRoute projects only saved accepted GPS edges inside an inclusive source window.
// Count the complete window before allocating a bounded display; singleton fixes form no line.
func WindowRoute(samples []activity.Sample, decisions []SampleDecision, windows ...[2]int) (WindowRouteResult, error) {
	parts, points := 0, 0

	for _, bounds := range windows {
		if err := ValidateWindow(samples, decisions, bounds); err != nil {
			return WindowRouteResult{}, err
		}

		windowParts, windowPoints := windowRouteSize(samples, decisions, bounds)
		parts += windowParts
		points += windowPoints
	}

	result := WindowRouteResult{
		Route: activity.NewRouteDisplay(parts, points), SourcePartCount: parts, SourcePointCount: points,
	}
	if result.Status == "ready" {
		for _, bounds := range windows {
			result.Parts = append(result.Parts, windowRouteParts(samples, decisions, bounds)...)
		}
	}

	return result, nil
}

func windowRouteSize(samples []activity.Sample, decisions []SampleDecision, bounds [2]int) (parts, points int) {
	previous, length := -1, 0

	for index := bounds[0]; index <= bounds[1]; index++ {
		sample, decision := samples[index], decisions[index]
		if !decision.GPSAccepted || !hasPosition(&sample) {
			continue
		}

		if decision.GPSPrevious == nil || *decision.GPSPrevious != previous {
			length = 0
		}

		length++
		if length == 2 {
			parts++
			points += 2
		} else if length > 2 {
			points++
		}

		previous = index
	}

	return parts, points
}

func windowRouteParts(samples []activity.Sample, decisions []SampleDecision, bounds [2]int) []activity.RoutePart {
	parts := []activity.RoutePart{}
	part := activity.RoutePart{Points: []activity.Coordinate{}}
	previous := -1

	for index := bounds[0]; index <= bounds[1]; index++ {
		sample, decision := samples[index], decisions[index]
		if !decision.GPSAccepted || !hasPosition(&sample) {
			continue
		}

		if decision.GPSPrevious == nil || *decision.GPSPrevious != previous {
			if len(part.Points) >= 2 {
				parts = append(parts, part)
			}

			part = activity.RoutePart{Points: []activity.Coordinate{}}
		}

		part.Points = append(part.Points, activity.Coordinate{Latitude: *sample.Latitude, Longitude: *sample.Longitude})
		previous = index
	}

	if len(part.Points) >= 2 {
		parts = append(parts, part)
	}

	return parts
}
